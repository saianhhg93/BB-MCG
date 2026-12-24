// SpeedUp reduces an in-progress star upgrade timer by 5 minutes per validated star-specific item, clamping at now+2s.
package star

import (
	"context"
	"errors"
	"fmt"

	pkgerrors "mcgame-server/pkg/errors"
)

const (
	starSpeedUpUnitMs         = int64(5 * 60 * 1000)
	starSpeedUpMinRemainingMs = int64(2000)
)

func (s *Service) SpeedUp(ctx context.Context, charID int64, starType int, useItem bool, num int, itemID int64) (StarsState, int, error) {
	if !validStarType(starType) {
		return nil, 0, ErrInvalidStarType
	}
	if s.itemService == nil {
		return nil, 0, fmt.Errorf("star speedup: item service not configured")
	}

	state, err := s.Load(ctx, charID)
	if err != nil {
		return nil, 0, err
	}
	slot := state[starType]
	if slot == nil || slot.FinishDate <= 0 {
		return nil, 0, ErrNoUpgradeInProgress
	}

	itemTemplateID, ok := starSpeedUpItemIDs[starType]
	if !ok {
		return nil, 0, ErrNoUpgradeItemForStar
	}

	want := num
	if itemID > 0 {
		it, err := s.itemService.GetItemByID(ctx, charID, itemID)
		if err != nil || it == nil || it.CharacterID != charID || it.TemplateID != itemTemplateID {
			return nil, 0, ErrInsufficientSpeedItems
		}
		if useItem {
			want = it.StackCount
		}
	} else if useItem {
		items, err := s.itemService.GetAllItems(ctx, charID)
		if err != nil {
			return nil, 0, fmt.Errorf("star speedup: load items: %w", err)
		}
		total := 0
		for _, it := range items {
			if it != nil && it.TemplateID == itemTemplateID && it.SlotType == 0 {
				total += it.StackCount
			}
		}
		want = total
	}

	nowMs := s.now().UnixMilli()
	remaining := slot.FinishDate - nowMs
	if remaining <= starSpeedUpMinRemainingMs {
		slot.FinishDate = nowMs + starSpeedUpMinRemainingMs
		if err := s.save(ctx, charID, state); err != nil {
			return nil, 0, err
		}
		return state, 0, nil
	}

	if want <= 0 {
		return nil, 0, ErrInsufficientSpeedItems
	}

	maxNeeded := int((remaining + starSpeedUpUnitMs - 1) / starSpeedUpUnitMs)
	toConsume := want
	if toConsume > maxNeeded {
		toConsume = maxNeeded
	}

	if itemID > 0 {
		_, _, err = s.itemService.ConsumeItemStackByID(ctx, charID, itemID, toConsume)
		if err != nil {
			if errors.Is(err, pkgerrors.ErrNotFound) || errors.Is(err, pkgerrors.ErrInsufficientFunds) || errors.Is(err, pkgerrors.ErrItemNotOwned) {
				return nil, 0, ErrInsufficientSpeedItems
			}
			return nil, 0, fmt.Errorf("star speedup: consume item: %w", err)
		}
	} else {
		_, err = s.itemService.ConsumeCarriedItemsByTemplateID(ctx, charID, itemTemplateID, toConsume)
		if err != nil {
			if errors.Is(err, pkgerrors.ErrInsufficientFunds) {
				return nil, 0, ErrInsufficientSpeedItems
			}
			return nil, 0, fmt.Errorf("star speedup: consume by template: %w", err)
		}
	}

	newFinish := slot.FinishDate - int64(toConsume)*starSpeedUpUnitMs
	if newFinish < nowMs+starSpeedUpMinRemainingMs {
		newFinish = nowMs + starSpeedUpMinRemainingMs
	}
	slot.FinishDate = newFinish

	if err := s.save(ctx, charID, state); err != nil {
		return nil, 0, err
	}
	return state, toConsume, nil
}
