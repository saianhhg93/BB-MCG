// Pet fusion logic matching Flash PetFuncPanel/PetAdvancedPanel and H5 client wire contracts. Everything is validated first;
// the main pet is written before any material pet is deleted, so a storage error leaves nothing half done.
package pet

import (
	"context"
	"fmt"
	"math"
	"math/rand"

	appitem "mcgame-server/internal/application/item"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	normalFusionSubCount = 4
	maxPetColorTier      = 4
)

var petJoinSuccessRates = [4]int{100, 80, 50, 30}

type PetFusionResult struct {
	Success          bool
	MainPet          *domainpet.Pet
	DeletedSubPetIDs []int64
	Rate             int
	OldColor         int
	NewColor         int
	BindChanged      bool
	Ledger           *appitem.Ledger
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

	rate := petJoinSuccessRates[mainColor]
	if senior {
		if rate, err = seniorFusionRate(mainColor, len(subPetIDs)); err != nil {
			return nil, err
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

	result := &PetFusionResult{MainPet: mainPet, Rate: rate, OldColor: mainColor, NewColor: mainColor}
	var bench *appitem.Bench
	if senior {
		bench, err = s.openSeniorFusion(ctx, charID, mainColor, subPets)
		if bench != nil {
			defer bench.Close()
			result.Ledger = bench.Ledger
		}
		if err != nil {
			return result, err
		}
	}
	abort := func(cause error) (*PetFusionResult, error) {
		if bench != nil {
			cause = bench.Cancel(ctx, cause)
		}
		return result, cause
	}

	succeeded := s.rollFusionChance(rate)
	original := mainPet.Clone()
	if succeeded {
		s.promoteFusedPet(ctx, mainPet, mainColor, anySubBound, result)
		if saveErr := s.petRepo.Save(ctx, mainPet); saveErr != nil {
			return abort(saveErr)
		}
	}
	for _, subPet := range subPets {
		if delErr := s.petRepo.Delete(ctx, subPet.ID); delErr != nil {
			s.logger.Error("Failed to delete fusion material pet",
				zap.Int64("character_id", charID),
				zap.Int64("main_pet_id", mainPetID),
				zap.Int64("sub_pet_id", subPet.ID),
				zap.Error(delErr))
			if len(result.DeletedSubPetIDs) > 0 {
				continue
			}
			if succeeded {
				s.restorePet(ctx, original)
			}
			return abort(delErr)
		}
		result.DeletedSubPetIDs = append(result.DeletedSubPetIDs, subPet.ID)
	}
	result.Success = succeeded

	s.logger.Info("Pet fusion completed",
		zap.Int64("character_id", charID),
		zap.Int64("main_pet_id", mainPetID),
		zap.Int("sub_count", len(result.DeletedSubPetIDs)),
		zap.Int("rate", rate),
		zap.Bool("success", succeeded),
		zap.Float64("grow_rate", mainPet.GrowRate))

	return result, nil
}

func (s *Service) promoteFusedPet(ctx context.Context, mainPet *domainpet.Pet, mainColor int, subBound bool, result *PetFusionResult) {
	mainPet.GrowRate = math.Max(mainPet.GrowRate, nextTierGrowRate(mainColor, s.fusionRollFn))
	if domainpet.ColorByGrowRate(mainPet.GrowRate) <= mainColor {
		mainPet.GrowRate = domainpet.PetGrowRateBands[mainColor] + 0.05
	}
	result.NewColor = domainpet.ColorByGrowRate(mainPet.GrowRate)
	if subBound && !isPetBound(mainPet) {
		if mainPet.Property == nil {
			mainPet.Property = make(map[string]interface{})
		}
		mainPet.Property["binded"] = 1
		result.BindChanged = true
	}
	s.enrichPetPreservingVitals(ctx, mainPet)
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
