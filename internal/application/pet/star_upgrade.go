// Pet star enhancement (petStar) and star reset (petStarClear).
// Pills are item type 507 / propType 3 with growth proplNum/100, propType 6 protects stars on failure,
// propType 5 resets stars. Failing at 8 stars or more without protection drops the pet to 0 stars.
package pet

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	petFuncItemType          = 507
	petFuncPropStar          = 3
	petFuncPropStarClear     = 5
	petFuncPropStarSafe      = 6
	petStarBuffID            = 3262
	petStarResetOnFailLevel  = 8
	petStarInvalidPillReason = "Nội đơn không hợp lệ!"
)

var (
	petStarSuccessRates     = [domainpet.MaxPetStars + 1]int{100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30, 30, 20}
	petStarSuccessRatesBuff = [domainpet.MaxPetStars + 1]int{100, 100, 100, 100, 100, 100, 90, 75, 50, 50, 50, 50, 35}
)

type PetStarResult struct {
	Pet      *domainpet.Pet
	Success  bool
	Reset    bool
	StarItem PetMaterialUse
	SafeItem *PetMaterialUse
}

func (s *Service) UpgradeStar(ctx context.Context, charID, petID, starItemID, safeItemID int64) (*PetStarResult, error) {
	if s.petRepo == nil || s.itemRepo == nil || s.gameDataManager == nil {
		return nil, pkgerrors.ErrSystemError
	}
	defer s.lockPetUpgrade(charID)()

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	if p.UpgradeNum >= domainpet.MaxPetStars {
		return nil, newPetOperationError("Pet đã đạt số sao tối đa!", pkgerrors.ErrInvalidInput)
	}
	starItem, starTpl, err := s.findPetFuncItem(ctx, charID, starItemID, petFuncPropStar)
	if err != nil {
		return nil, err
	}
	gain := starTpl.ProplNum / 100
	if gain <= 0 {
		return nil, newPetOperationError(petStarInvalidPillReason, pkgerrors.ErrInvalidInput)
	}
	var safeItem *domainitem.Item
	if safeItemID > 0 {
		if safeItem, _, err = s.findPetFuncItem(ctx, charID, safeItemID, petFuncPropStarSafe); err != nil {
			return nil, err
		}
	}

	original := p.Clone()
	result := &PetStarResult{Pet: p, Success: s.rollFusionChance(s.petStarRate(ctx, charID, p.UpgradeNum))}
	switch {
	case result.Success:
		p.AddStarGrowth(gain)
	case safeItem == nil && p.UpgradeNum >= petStarResetOnFailLevel:
		p.ClearStars()
		result.Reset = true
	}
	s.enrichPetPreservingVitals(ctx, p)
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}
	if result.StarItem, err = s.consumeBagStack(ctx, starItem, 1); err != nil {
		s.restorePet(ctx, original)
		return nil, err
	}
	if safeItem != nil {
		use, err := s.consumeBagStack(ctx, safeItem, 1)
		if err != nil {
			s.restorePet(ctx, original)
			return nil, err
		}
		result.SafeItem = &use
	}

	s.logger.Info("Pet star enhanced",
		zap.Int64("character_id", charID),
		zap.Int64("pet_id", petID),
		zap.Int("item_tid", int(starTpl.ID)),
		zap.Bool("success", result.Success),
		zap.Bool("reset", result.Reset),
		zap.Int("stars", p.UpgradeNum),
		zap.Float64("grow_rate_add", p.GrowRateAdd))
	return result, nil
}

func (s *Service) ClearStars(ctx context.Context, charID, petID, clearItemID int64) (*PetStarResult, error) {
	if s.petRepo == nil || s.itemRepo == nil || s.gameDataManager == nil {
		return nil, pkgerrors.ErrSystemError
	}
	defer s.lockPetUpgrade(charID)()

	p, err := s.getPetAndValidate(ctx, charID, petID)
	if err != nil {
		return nil, err
	}
	if p.UpgradeNum <= 0 {
		return nil, newPetOperationError("Pet chưa có sao để giảm!", pkgerrors.ErrInvalidInput)
	}
	clearItem, _, err := s.findPetFuncItem(ctx, charID, clearItemID, petFuncPropStarClear)
	if err != nil {
		return nil, err
	}

	original := p.Clone()
	p.ClearStars()
	s.enrichPetPreservingVitals(ctx, p)
	if err := s.petRepo.Save(ctx, p); err != nil {
		return nil, err
	}
	use, err := s.consumeBagStack(ctx, clearItem, 1)
	if err != nil {
		s.restorePet(ctx, original)
		return nil, err
	}
	s.logger.Info("Pet stars cleared", zap.Int64("character_id", charID), zap.Int64("pet_id", petID))
	return &PetStarResult{Pet: p, Success: true, Reset: true, StarItem: use}, nil
}

func (s *Service) petStarRate(ctx context.Context, charID int64, currentStars int) int {
	next := min(max(currentStars+1, 0), domainpet.MaxPetStars)
	if s.buffChecker != nil && s.buffChecker.HasActiveBuff(ctx, charID, petStarBuffID) {
		return petStarSuccessRatesBuff[next]
	}
	return petStarSuccessRates[next]
}

func (s *Service) findPetFuncItem(ctx context.Context, charID, itemID int64, propType int) (*domainitem.Item, *models.ItemTemplateTemplate, error) {
	it, err := s.findOwnedBagItem(ctx, charID, itemID)
	if err != nil {
		return nil, nil, newPetOperationError("Không tìm thấy vật phẩm trong túi!", err)
	}
	tpl := s.gameDataManager.GetItem(it.TemplateID)
	if tpl == nil || int(tpl.Type) != petFuncItemType || int(tpl.PropType) != propType {
		return nil, nil, newPetOperationError(petStarInvalidPillReason, pkgerrors.ErrInvalidInput)
	}
	return it, tpl, nil
}

func (s *Service) restorePet(ctx context.Context, original *domainpet.Pet) {
	if err := s.petRepo.Save(ctx, original); err != nil {
		s.logger.Error("Failed to restore pet after material error",
			zap.Int64("character_id", original.CharacterID),
			zap.Int64("pet_id", original.ID),
			zap.Error(err))
	}
}
