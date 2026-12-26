// Senior fusion rules, equal in Flash (GamePredef ADVANCED_JOIN_PROBABILITY, MAX_ADVANCED_JOIN, NUMBER_ITEM_ADVANCED_JOIN)
// and in the H5 module petAdvanced: blue takes 4-10 material pets and 1 pill in total, purple takes 4-16 material pets and
// 2 pills for each of them. The pills go through the item bench, so a failed step gives them back and the handler knows
// which bag stacks changed. The clients never send the pill, so stacks are used in bag order.
package pet

import (
	"context"
	"fmt"

	appitem "mcgame-server/internal/application/item"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	seniorFusionItemID   = 3014
	seniorFusionMinSubs  = 4
	seniorFusionTopColor = 3
)

var seniorJoinProbability = map[int]map[int]int{
	2: {4: 50, 5: 53, 6: 58, 7: 65, 8: 74, 9: 85, 10: 100},
	3: {4: 30, 5: 33, 6: 36, 7: 40, 8: 44, 9: 49, 10: 54, 11: 60, 12: 66, 13: 73, 14: 81, 15: 90, 16: 100},
}

func seniorFusionRate(color, subs int) (int, error) {
	rates, ok := seniorJoinProbability[color]
	if !ok {
		return 0, newPetOperationError("Dung hợp cao cấp chỉ áp dụng cho pet xanh lam hoặc tím!", pkgerrors.ErrInvalidInput)
	}
	if rate, ok := rates[subs]; ok {
		return rate, nil
	}
	if subs < seniorFusionMinSubs {
		return 0, newPetOperationError(fmt.Sprintf("Ít nhất %d pet phụ!", seniorFusionMinSubs), pkgerrors.ErrInvalidInput)
	}
	return 0, newPetOperationError("Vượt quá số lượng dung hợp tối đa, vui lòng bớt pet phụ!", pkgerrors.ErrInvalidInput)
}

func seniorFusionPills(color, subs int) int {
	if color == seniorFusionTopColor {
		return 2 * subs
	}
	return 1
}

func (s *Service) openSeniorFusion(ctx context.Context, charID int64, color int, subPets []*domainpet.Pet) (*appitem.Bench, error) {
	if s.itemService == nil {
		return nil, pkgerrors.ErrSystemError
	}
	bench, err := s.itemService.OpenBench(ctx, charID)
	if err != nil {
		return nil, err
	}
	guard := normalizePetGuardState(bench.Char.PetGuardData)
	for _, subPet := range subPets {
		if reason := busyMaterialReason(subPet, guard); reason != "" {
			bench.Close()
			return nil, newPetOperationError(reason, pkgerrors.ErrInvalidInput)
		}
	}
	need := seniorFusionPills(color, len(subPets))
	total, stacks, err := bench.Stock(ctx, seniorFusionItemID, 0)
	if err != nil {
		bench.Close()
		return nil, err
	}
	if total < need {
		bench.Close()
		return nil, newPetOperationError(fmt.Sprintf("Cần %d viên Nội Đơn Tinh Linh!", need), pkgerrors.ErrInsufficientItems)
	}
	if err := bench.TakeStacks(ctx, stacks, need); err != nil {
		return bench, bench.Cancel(ctx, err)
	}
	return bench, nil
}

func busyMaterialReason(p *domainpet.Pet, guard petGuardState) string {
	state := domainpet.PetState(p.ClientState())
	switch {
	case p.IsFollowing || p.IsMounting || state == domainpet.PetStateBattle || state == domainpet.PetStateFollowing || state == domainpet.PetStateMounting:
		return fmt.Sprintf("Pet phụ [%s] đang xuất chiến hoặc đi theo, vui lòng cho nghỉ trước!", p.Name)
	case guard.hasPet(p.ID):
		return fmt.Sprintf("Pet phụ [%s] đang hộ vệ, vui lòng gỡ khỏi ô hộ vệ trước!", p.Name)
	}
	return ""
}
