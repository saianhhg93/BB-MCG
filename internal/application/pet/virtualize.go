// Pet virtualization (petEat / ensurePetEat): a purple or orange material pet is always destroyed and, on success, grants
// 10-15% or 25-30% of one of its base aptitudes to the main pet. When that aptitude already has a virtual value the roll
// is kept pending until the player confirms the replacement.
package pet

import (
	"context"
	"math"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	petFuncPropLuck    = 7
	petEatMinColor     = 3
	petEatLuckPercent  = 20
	petEatPendingKey   = "eatPending"
	petEatPurpleLuckID = 2325
)

var petEatSingleRates = map[int]float64{301: 15, 302: 10, 401: 30, 402: 15}

type PetEatResult struct {
	Pet        *domainpet.Pet
	Success    bool
	NeedChoice bool
	AptType    int
	Key        string
	Value      int
	CostPetID  int64
	LuckItem   *PetMaterialUse
	LuckUsed   int
}

func petEatRate(mainPet, costPet *domainpet.Pet, stones int) (float64, int) {
	single := func(p *domainpet.Pet) float64 {
		class := 2
		if petCreatureInt(p, "classIds") == petDivineClassIDs {
			class = 1
		}
		return petEatSingleRates[domainpet.ColorByGrowRate(p.GrowRate)*100+class]
	}
	base := single(mainPet) + single(costPet)
	if petCreatureInt(mainPet, "classId") == petCreatureInt(costPet, "classId") {
		base += 20
	} else {
		base /= 2
	}
	total := base + float64(max(stones, 0)*petEatLuckPercent)
	for stones > 0 && total >= 100+petEatLuckPercent {
		stones--
		total -= petEatLuckPercent
	}
	return math.Min(total, 100), max(stones, 0)
}

func (s *Service) VirtualizePet(ctx context.Context, charID, mainPetID, costPetID, luckItemID int64, luckNum, aptType int) (*PetEatResult, error) {
	kind, ok := domainpet.AptitudeKindOf(domainpet.AptitudeType(aptType))
	if !ok || mainPetID == costPetID || s.petRepo == nil {
		return nil, newPetOperationError("Vui lòng chọn pet và tư chất ảo hóa chính xác!", pkgerrors.ErrInvalidInput)
	}
	defer s.lockPetUpgrade(charID)()

	mainPet, err := s.getPetAndValidate(ctx, charID, mainPetID)
	if err != nil {
		return nil, err
	}
	costPet, err := s.getPetAndValidate(ctx, charID, costPetID)
	if err != nil {
		return nil, err
	}
	costColor := domainpet.ColorByGrowRate(costPet.GrowRate)
	switch {
	case !mainPet.IsBound():
		return nil, newPetOperationError(petMustBeBoundReason, pkgerrors.ErrInvalidInput)
	case domainpet.ColorByGrowRate(mainPet.GrowRate) < petEatMinColor || costColor < petEatMinColor:
		return nil, newPetOperationError("Pet chính và pet phụ phải từ phẩm chất tím trở lên!", pkgerrors.ErrInvalidInput)
	}
	if err := s.validateMaterialPet(ctx, costPet); err != nil {
		return nil, err
	}

	var luckItem *domainitem.Item
	if luckItemID > 0 && luckNum > 0 {
		if luckItem, _, err = s.findPetFuncItem(ctx, charID, luckItemID, petFuncPropLuck); err != nil {
			return nil, newPetOperationError("Đá May Mắn không hợp lệ!", err)
		}
		if luckItem.TemplateID == petEatPurpleLuckID && costColor > petEatMinColor {
			return nil, newPetOperationError("Đá May Mắn Tím chỉ dùng khi pet phụ là pet tím!", pkgerrors.ErrInvalidInput)
		}
		luckNum = min(luckNum, luckItem.StackCount)
	} else {
		luckNum = 0
	}
	rate, stones := petEatRate(mainPet, costPet, luckNum)

	result := &PetEatResult{Pet: mainPet, AptType: aptType, Key: kind.Key + "Ex", CostPetID: costPetID}
	if float64(s.rollPetValue(1000)) < rate*10 {
		percent := 10 + s.rollPetValue(6)
		if costColor > petEatMinColor {
			percent += 15
		}
		source := costPet.BaseAptitude(kind) + costPet.EvolutionAptitude(kind)
		result.Value = max(1, int(math.Round(float64(source*percent)/100)))
		if mainPet.VirtualAptitude(kind) > 0 {
			result.NeedChoice = true
			if mainPet.Property == nil {
				mainPet.Property = make(map[string]interface{})
			}
			mainPet.Property[petEatPendingKey] = map[string]interface{}{"type": aptType, "value": result.Value}
		} else {
			result.Success = true
			mainPet.SetVirtualAptitude(kind, result.Value)
		}
	}

	if err := s.petRepo.Delete(ctx, costPetID); err != nil {
		return nil, err
	}
	if luckItem != nil && stones > 0 {
		use, err := s.consumeBagStack(ctx, luckItem, stones)
		if err != nil {
			s.logger.Error("Failed to consume luck stones", zap.Int64("character_id", charID), zap.Error(err))
		} else {
			result.LuckItem, result.LuckUsed = &use, stones
		}
	}
	if result.Success || result.NeedChoice {
		s.enrichPetPreservingVitals(ctx, mainPet)
		if err := s.petRepo.Save(ctx, mainPet); err != nil {
			return nil, err
		}
	}
	s.logger.Info("Pet virtualized",
		zap.Int64("character_id", charID),
		zap.Int64("main_pet_id", mainPetID),
		zap.Int64("cost_pet_id", costPetID),
		zap.Float64("rate", rate),
		zap.Bool("success", result.Success || result.NeedChoice),
		zap.String("key", result.Key),
		zap.Int("value", result.Value))
	return result, nil
}

func (s *Service) ConfirmVirtualizePet(ctx context.Context, charID, petID int64) (*PetEatResult, error) {
	defer s.lockPetUpgrade(charID)()

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	pending := readEnvoMap(p.Property[petEatPendingKey])
	kind, ok := domainpet.AptitudeKindOf(domainpet.AptitudeType(contractInt(pending["type"])))
	value := contractInt(pending["value"])
	if !ok || value <= 0 {
		return nil, newPetOperationError("Không có kết quả ảo hóa chờ xác nhận!", pkgerrors.ErrInvalidInput)
	}
	delete(p.Property, petEatPendingKey)
	p.SetVirtualAptitude(kind, value)
	s.enrichPetPreservingVitals(ctx, p)
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}
	return &PetEatResult{Pet: p, Success: true, AptType: int(kind.Type), Key: kind.Key + "Ex", Value: value}, nil
}

func (s *Service) validateMaterialPet(ctx context.Context, p *domainpet.Pet) error {
	if petHasEquippedGear(p) {
		return newPetOperationError("Vui lòng tháo trang bị trên pet phụ trước!", pkgerrors.ErrInvalidInput)
	}
	if s.soulProvider != nil {
		if souls, ok := s.soulProvider.PetSoulInfo(ctx, p.ID)["data"].(map[string]interface{}); ok {
			for _, soul := range souls {
				if soul != nil {
					return newPetOperationError("Vui lòng tháo chân hồn trên pet phụ trước!", pkgerrors.ErrInvalidInput)
				}
			}
		}
	}
	return nil
}
