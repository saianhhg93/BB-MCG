// Pet refining tabs that consume one item (type 507): petXsd rerolls a base aptitude (propType 2), petPzXsd rerolls the
// growth rate inside the current colour band (propType 4) and petXd refunds spent points of a divine beast (propType 1).
// A roll that is not better than the current value keeps the current value, as the clients announce it.
package pet

import (
	"context"
	"math"
	"math/rand"

	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	petFuncPropResetPoints   = 1
	petFuncPropAptitude      = 2
	petFuncPropGrowth        = 4
	petAdvancedWashColor     = 4
	petDivineClassIDs        = 10
	petWashMinPercent        = 80
	petWashMaxPercent        = 120
	petMustBeBoundReason     = "Pet phải được khóa trước!"
	petRefineItemReason      = "Vật phẩm không hợp lệ!"
	petRefineAtMaximumReason = "Chỉ số này của pet đã đạt mức tối đa!"
)

type PetRefineResult struct {
	Pet    *domainpet.Pet
	Key    string
	Before float64
	Rolled float64
	Value  float64
	Higher bool
	Item   PetMaterialUse
}

func (s *Service) WashAptitude(ctx context.Context, charID, petID, itemID int64) (*PetRefineResult, error) {
	return s.refinePet(ctx, charID, petID, itemID, petFuncPropAptitude, func(p *domainpet.Pet, item petFuncTemplate) (*PetRefineResult, error) {
		kind, ok := domainpet.AptitudeKindOf(domainpet.AptitudeType(item.value))
		if !ok {
			return nil, newPetOperationError(petRefineItemReason, pkgerrors.ErrInvalidInput)
		}
		current := p.BaseAptitude(kind)
		template := p.TemplateAptitude(kind)
		low := int(math.Round(float64(template) * petWashMinPercent / 100))
		high := int(math.Round(float64(template) * petWashMaxPercent / 100))
		if template <= 0 || current >= high {
			return nil, newPetOperationError(petRefineAtMaximumReason, pkgerrors.ErrInvalidInput)
		}
		higher := item.color >= petAdvancedWashColor
		if higher {
			low = max(low, current+1)
		}
		rolled := low + s.rollPetValue(high-low+1)
		value := max(current, rolled)
		p.SetBaseAptitude(kind, value)
		return &PetRefineResult{Key: kind.Key, Before: float64(current), Rolled: float64(rolled), Value: float64(value), Higher: higher}, nil
	})
}

func (s *Service) RerollGrowth(ctx context.Context, charID, petID, itemID int64) (*PetRefineResult, error) {
	return s.refinePet(ctx, charID, petID, itemID, petFuncPropGrowth, func(p *domainpet.Pet, _ petFuncTemplate) (*PetRefineResult, error) {
		color := domainpet.ColorByGrowRate(p.GrowRate)
		if color < 1 {
			return nil, newPetOperationError("Chỉ pet màu xanh lục trở lên mới có thể phục sinh!", pkgerrors.ErrInvalidInput)
		}
		current := int(math.Round(p.GrowRate * 100))
		low := int(math.Round(domainpet.PetGrowRateBands[color-1]*100)) + 1
		high := int(math.Round(domainpet.PetGrowRateBands[color] * 100))
		if current >= high {
			return nil, newPetOperationError(petRefineAtMaximumReason, pkgerrors.ErrInvalidInput)
		}
		before := p.GrowRate
		rolled := float64(low+s.rollPetValue(high-low+1)) / 100
		p.GrowRate = math.Max(before, rolled)
		return &PetRefineResult{Key: "growRate", Before: before, Rolled: rolled, Value: p.GrowRate}, nil
	})
}

func (s *Service) ResetPetPoints(ctx context.Context, charID, petID, itemID int64) (*PetRefineResult, error) {
	return s.refinePet(ctx, charID, petID, itemID, petFuncPropResetPoints, func(p *domainpet.Pet, _ petFuncTemplate) (*PetRefineResult, error) {
		if petCreatureInt(p, "classIds") != petDivineClassIDs {
			return nil, newPetOperationError("Pet tẩy điểm phải là thần thú!", pkgerrors.ErrInvalidInput)
		}
		if p.ResetAttributePoints() <= 0 {
			return nil, newPetOperationError("Pet chưa cộng điểm thuộc tính nào!", pkgerrors.ErrInvalidInput)
		}
		return &PetRefineResult{Key: "attLastPoint", Value: float64(p.AttrPoints)}, nil
	})
}

type petFuncTemplate struct {
	value int
	color int
}

func (s *Service) refinePet(ctx context.Context, charID, petID, itemID int64, propType int, apply func(*domainpet.Pet, petFuncTemplate) (*PetRefineResult, error)) (*PetRefineResult, error) {
	if s.petRepo == nil || s.itemRepo == nil || s.gameDataManager == nil {
		return nil, pkgerrors.ErrSystemError
	}
	defer s.lockPetUpgrade(charID)()

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	item, template, err := s.findPetFuncItem(ctx, charID, itemID, propType)
	if err != nil {
		return nil, newPetOperationError(petRefineItemReason, err)
	}
	if !p.IsBound() {
		return nil, newPetOperationError(petMustBeBoundReason, pkgerrors.ErrInvalidInput)
	}
	original := p.Clone()
	result, err := apply(p, petFuncTemplate{value: int(template.ProplNum), color: int(template.Color)})
	if err != nil {
		return nil, err
	}
	s.enrichPetPreservingVitals(ctx, p)
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}
	if result.Item, err = s.consumeBagStack(ctx, item, 1); err != nil {
		s.restorePet(ctx, original)
		return nil, err
	}
	result.Pet = p
	s.logger.Info("Pet refined",
		zap.Int64("character_id", charID),
		zap.Int64("pet_id", petID),
		zap.Int("item_tid", int(template.ID)),
		zap.String("key", result.Key),
		zap.Float64("before", result.Before),
		zap.Float64("rolled", result.Rolled),
		zap.Float64("value", result.Value))
	return result, nil
}

func (s *Service) rollPetValue(n int) int {
	if n <= 1 {
		return 0
	}
	if s.fusionRollFn != nil {
		return min(max(s.fusionRollFn(n), 0), n-1)
	}
	return rand.Intn(n)
}

func petCreatureInt(p *domainpet.Pet, key string) int {
	if p == nil || p.CreatureData == nil {
		return 0
	}
	value, _ := parsePetSkillSlotNumber(p.CreatureData[key])
	return value
}
