// Pet fusion logic matching Flash PetFuncPanel/PetAdvancedPanel and H5 client wire contracts.
package pet

import (
	"context"
	"fmt"
	"math"
	"math/rand"

	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	normalFusionSubCount = 4
	maxPetColorTier      = 4
	seniorFusionItemID   = 3014
)

var petJoinSuccessRates = [4]int{100, 80, 50, 30}

var seniorJoinProbability = map[int]map[int]int{
	2: {4: 50, 5: 53, 6: 58, 7: 65, 8: 74, 9: 85, 10: 100},
	3: {4: 30, 5: 33, 6: 36, 7: 40, 8: 44, 9: 49, 10: 54, 11: 60, 12: 66, 13: 73, 14: 81, 15: 90, 16: 100},
}

type PetFusionResult struct {
	Success          bool
	MainPet          *domainpet.Pet
	DeletedSubPetIDs []int64
	Rate             int
	OldColor         int
	NewColor         int
	BindChanged      bool
	Reason           string
}

func (s *Service) SetFusionRollFunc(fn func(int) int) {
	s.fusionRollFn = fn
}

func (s *Service) rollFusionChance(rate int) bool {
	if rate >= 100 {
		return true
	}
	if rate <= 0 {
		return false
	}
	roll := 0
	if s.fusionRollFn != nil {
		roll = s.fusionRollFn(100)
	} else {
		roll = rand.Intn(100)
	}
	return roll < rate
}

func (s *Service) FusePetsBatch(ctx context.Context, charID int64, mainPetID int64, subPetIDs []int64, senior bool) (*PetFusionResult, error) {
	unlock := s.lockPetUpgrade(charID)
	defer unlock()

	if mainPetID <= 0 || len(subPetIDs) == 0 {
		return nil, pkgerrors.ErrInvalidInput
	}

	seen := map[int64]bool{mainPetID: true}
	for _, subID := range subPetIDs {
		if subID <= 0 || seen[subID] {
			return nil, pkgerrors.ErrInvalidInput
		}
		seen[subID] = true
	}

	mainPet, err := s.getPetAndValidate(ctx, charID, mainPetID)
	if err != nil {
		return nil, err
	}

	mainColor := domainpet.ColorByGrowRate(mainPet.GrowRate)
	if mainColor >= maxPetColorTier {
		return nil, newPetOperationError("pet đã đạt phẩm chất cao nhất", pkgerrors.ErrInvalidInput)
	}

	if senior {
		colorTable, ok := seniorJoinProbability[mainColor]
		if !ok {
			return nil, newPetOperationError("dung hợp cao cấp chỉ áp dụng cho pet lam hoặc tím", pkgerrors.ErrInvalidInput)
		}
		if _, ok := colorTable[len(subPetIDs)]; !ok {
			return nil, newPetOperationError("số lượng pet phụ không hợp lệ", pkgerrors.ErrInvalidInput)
		}
	} else if len(subPetIDs) != normalFusionSubCount {
		return nil, newPetOperationError("dung hợp cần đúng 1 pet chính và 4 pet phụ", pkgerrors.ErrInvalidInput)
	}

	subPets := make([]*domainpet.Pet, 0, len(subPetIDs))
	anySubBound := false
	for _, subID := range subPetIDs {
		subPet, findErr := s.petRepo.FindByID(ctx, subID)
		if findErr != nil || subPet == nil {
			return nil, pkgerrors.ErrNotFound
		}
		if subPet.CharacterID != charID {
			return nil, pkgerrors.ErrNotFound
		}
		if subPet.TemplateID != mainPet.TemplateID {
			return nil, newPetOperationError("các pet dung hợp phải cùng loại", pkgerrors.ErrInvalidInput)
		}
		if domainpet.ColorByGrowRate(subPet.GrowRate) != mainColor {
			return nil, newPetOperationError("các pet dung hợp phải cùng phẩm chất", pkgerrors.ErrInvalidInput)
		}
		if err := s.validateMaterialPet(ctx, subPet); err != nil {
			return nil, err
		}
		if isPetBound(subPet) {
			anySubBound = true
		}
		subPets = append(subPets, subPet)
	}

	rate := petJoinSuccessRates[mainColor]
	if senior {
		rate = seniorJoinProbability[mainColor][len(subPetIDs)]
		needItem := 1
		if mainColor == 3 {
			needItem = 2 * len(subPetIDs)
		}
		if s.itemService != nil {
			if err := s.consumeFusionMaterial(ctx, charID, seniorFusionItemID, needItem); err != nil {
				return nil, err
			}
		}
	}

	succeeded := s.rollFusionChance(rate)

	deleted := make([]int64, 0, len(subPets))
	for _, subPet := range subPets {
		if delErr := s.petRepo.Delete(ctx, subPet.ID); delErr != nil {
			s.logger.Error("Failed to delete fusion material pet",
				zap.Int64("character_id", charID),
				zap.Int64("main_pet_id", mainPetID),
				zap.Int64("sub_pet_id", subPet.ID),
				zap.Error(delErr))
			return nil, delErr
		}
		deleted = append(deleted, subPet.ID)
	}

	result := &PetFusionResult{
		Success:          succeeded,
		MainPet:          mainPet,
		DeletedSubPetIDs: deleted,
		Rate:             rate,
		OldColor:         mainColor,
		NewColor:         mainColor,
	}

	if succeeded {
		newColor := mainColor + 1
		newGrow := nextTierGrowRate(mainColor, s.fusionRollFn)
		if newGrow > mainPet.GrowRate {
			mainPet.GrowRate = newGrow
		}
		result.NewColor = domainpet.ColorByGrowRate(mainPet.GrowRate)
		if result.NewColor < newColor {
			mainPet.GrowRate = domainpet.PetGrowRateBands[mainColor] + 0.05
			result.NewColor = domainpet.ColorByGrowRate(mainPet.GrowRate)
		}
		if anySubBound && !isPetBound(mainPet) {
			if mainPet.Property == nil {
				mainPet.Property = make(map[string]interface{})
			}
			mainPet.Property["binded"] = 1
			result.BindChanged = true
		}
		s.enrichPetPreservingVitals(ctx, mainPet)
		if saveErr := s.petRepo.Save(ctx, mainPet); saveErr != nil {
			return nil, saveErr
		}
	}

	s.logger.Info("Pet fusion completed",
		zap.Int64("character_id", charID),
		zap.Int64("main_pet_id", mainPetID),
		zap.Int("sub_count", len(deleted)),
		zap.Int("rate", rate),
		zap.Bool("success", succeeded),
		zap.Float64("grow_rate", mainPet.GrowRate))

	return result, nil
}

func (s *Service) consumeFusionMaterial(ctx context.Context, charID int64, templateID int, need int) error {
	items, err := s.itemService.GetInventory(ctx, charID)
	if err != nil {
		return err
	}
	var total int
	for _, it := range items {
		if it != nil && it.TemplateID == templateID && it.StackCount > 0 {
			total += it.StackCount
		}
	}
	if total < need {
		return newPetOperationError("không đủ vật phẩm dung hợp cao cấp", pkgerrors.ErrInvalidInput)
	}
	remaining := need
	for _, it := range items {
		if remaining <= 0 {
			break
		}
		if it == nil || it.TemplateID != templateID || it.StackCount <= 0 {
			continue
		}
		take := it.StackCount
		if take > remaining {
			take = remaining
		}
		if _, _, err := s.itemService.ConsumeItemStackByID(ctx, charID, it.ID, take); err != nil {
			return err
		}
		remaining -= take
	}
	return nil
}

func nextTierGrowRate(currentColor int, rollFn func(int) int) float64 {
	low := domainpet.PetGrowRateBands[currentColor]
	high := domainpet.PetGrowRateBands[currentColor+1]
	minVal := math.Round((low+0.01)*100) / 100
	steps := int(math.Round((high - minVal) * 100))
	if steps <= 0 {
		return minVal
	}
	offset := 0
	if rollFn != nil {
		offset = rollFn(steps + 1)
		if offset < 0 {
			offset = 0
		}
		if offset > steps {
			offset = steps
		}
	} else {
		offset = rand.Intn(steps + 1)
	}
	return math.Round((minVal+float64(offset)*0.01)*100) / 100
}

func petHasEquippedGear(p *domainpet.Pet) bool {
	if p == nil || p.Property == nil {
		return false
	}
	for i := 1; i <= 8; i++ {
		key := fmt.Sprintf("equ%d", i)
		v, ok := p.Property[key]
		if !ok || v == nil {
			continue
		}
		switch typed := v.(type) {
		case float64:
			if typed > 0 {
				return true
			}
		case int:
			if typed > 0 {
				return true
			}
		case int64:
			if typed > 0 {
				return true
			}
		case string:
			if typed != "" && typed != "0" {
				return true
			}
		}
	}
	return false
}

func isPetBound(p *domainpet.Pet) bool {
	if p == nil || p.Property == nil {
		return false
	}
	v, ok := p.Property["binded"]
	if !ok || v == nil {
		return false
	}
	switch typed := v.(type) {
	case bool:
		return typed
	case float64:
		return typed != 0
	case int:
		return typed != 0
	case int64:
		return typed != 0
	case string:
		return typed != "" && typed != "0" && typed != "false"
	}
	return false
}
