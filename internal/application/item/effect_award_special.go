// Grants the award rows that never enter the bag: titles, skills, buffs, currency and medals. A buff weaker than the
// active one of its group leaves the active one in place.
package item

import (
	"context"
	"errors"
	"fmt"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	domainbuff "mcgame-server/internal/domain/buff"
	"mcgame-server/internal/domain/character"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *awardEffectHandler) grantTitleAward(ctx context.Context, charID int64, titleID int) (*GrantedTitleResult, error) {
	if h.itemService == nil || h.itemService.titleService == nil {
		return nil, fmt.Errorf("title service not available")
	}

	result, err := h.itemService.titleService.GrantTitle(ctx, charID, titleID)
	if err != nil {
		return nil, err
	}

	return &GrantedTitleResult{
		TitleID:       result.TitleID,
		Titles:        result.Titles,
		SpecialTitles: result.SpecialTitles,
		IsSpecial:     result.IsSpecial,
		Added:         result.Added,
	}, nil
}

func (h *awardEffectHandler) grantSkillAward(ctx context.Context, charID int64, skillID int) (int, bool, error) {
	if h.itemService == nil || h.itemService.skillService == nil {
		return 0, false, fmt.Errorf("skill service not available")
	}

	hasSkill, err := h.itemService.skillService.HasSkill(ctx, charID, skillID)
	if err != nil {
		return 0, false, err
	}

	learned, err := h.itemService.skillService.LearnSkill(ctx, charID, skillID)
	if err != nil {
		if pkgerrors.Is(err, pkgerrors.ErrAlreadyExists) {
			return skillID, false, nil
		}
		return 0, false, err
	}
	if learned == nil {
		return 0, false, nil
	}

	return learned.SkillID, !hasSkill, nil
}

func (h *awardEffectHandler) grantBuffAward(ctx context.Context, charID int64, buffID int, count int, payload map[string]interface{}) (*domainbuff.Buff, error) {
	if h.itemService == nil || h.itemService.buffService == nil {
		return nil, fmt.Errorf("buff service not available")
	}

	durationSeconds := count
	if override, ok := awardPayloadInt(payload, "durationSeconds"); ok {
		durationSeconds = override
	}
	if durationSeconds < 0 {
		durationSeconds = 0
	}

	buffType := domainbuff.TypeTimed
	if durationSeconds <= 0 {
		buffType = domainbuff.TypePermanent
	}
	if override, ok := awardPayloadInt(payload, "buffType"); ok && override > 0 {
		buffType = override
	}

	stackCount := 1
	if override, ok := awardPayloadInt(payload, "stackCount"); ok && override > 0 {
		stackCount = override
	}

	request := appbuff.AddRequest{
		BuffID:      buffID,
		BuffType:    buffType,
		Source:      awardPayloadString(payload, "source", "item_award"),
		StackCount:  stackCount,
		BattlesLeft: awardPayloadOptionalInt(payload, "battlesLeft"),
		RoundsLeft:  awardPayloadOptionalInt(payload, "roundsLeft"),
	}
	if durationSeconds > 0 {
		request.Duration = time.Duration(durationSeconds) * time.Second
	}

	stored, err := h.itemService.buffService.AddOrRefresh(ctx, charID, request)
	var weaker *appbuff.WeakerBuffError
	if errors.As(err, &weaker) {
		return weaker.Current, nil
	}
	return stored, err
}

func (h *awardEffectHandler) grantGameCurrencyAward(char *character.Character, currencyType int, amount int) error {
	if char == nil {
		return fmt.Errorf("character not available")
	}
	if err := char.AddCurrency(currencyType, amount); err != nil {
		return err
	}
	if h.itemService != nil && h.itemService.contribSync != nil && amount != 0 {
		switch currencyType {
		case character.CurrencyNormalContrib:
			if syncErr := h.itemService.contribSync.SyncMemberContributionDelta(context.Background(), char.ID, int64(amount), 0, amount > 0); syncErr != nil && h.itemService.logger != nil {
				h.itemService.logger.Warn("Failed to sync award normal contribution delta",
					zap.Int64("character_id", char.ID),
					zap.Int("amount", amount),
					zap.Error(syncErr))
			}
		case character.CurrencyDonateContrib:
			if syncErr := h.itemService.contribSync.SyncMemberContributionDelta(context.Background(), char.ID, 0, int64(amount), amount > 0); syncErr != nil && h.itemService.logger != nil {
				h.itemService.logger.Warn("Failed to sync award donate contribution delta",
					zap.Int64("character_id", char.ID),
					zap.Int("amount", amount),
					zap.Error(syncErr))
			}
		}
	}
	return nil
}

func (h *awardEffectHandler) grantMedalAward(ctx context.Context, charID int64, tid, count int) (bool, int, int, error) {
	if h.itemService == nil || h.itemService.medalGranter == nil {
		return false, 0, 0, nil
	}
	if h.gameData == nil || h.gameData.GetMedal(tid) == nil {
		return false, 0, 0, nil
	}
	slot, total, err := h.itemService.medalGranter.AddMedalToBag(ctx, charID, tid, count)
	if err != nil {
		return false, 0, 0, err
	}
	return true, slot, total, nil
}
