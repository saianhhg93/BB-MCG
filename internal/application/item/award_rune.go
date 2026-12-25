// Award type 119: a rune (TBL_DECO_RUNE) that goes to the rune bag instead of the item bag. The number is the client's own
// table id, so the choose-one panel and the reward toast draw the rune without a translation.
package item

import (
	"context"

	pkgerrors "mcgame-server/pkg/errors"
)

const awardTypeRune = 119

type RuneGranter interface {
	CheckRuneRoom(ctx context.Context, charID int64, runeID int) error
	GrantRune(ctx context.Context, charID int64, runeID, count int) (map[string]interface{}, error)
}

type GrantedRunesResult struct {
	RuneIDs []int
	Bag     map[string]interface{}
}

func (s *Service) SetRuneGranter(g RuneGranter) {
	s.runeGranter = g
}

func (h *awardEffectHandler) checkRuneRoom(ctx context.Context, charID int64, awards []resolvedItemAward) error {
	for _, award := range awards {
		if award.AwardType != awardTypeRune {
			continue
		}
		if h.itemService == nil || h.itemService.runeGranter == nil {
			return pkgerrors.ErrSystemError
		}
		if err := h.itemService.runeGranter.CheckRuneRoom(ctx, charID, award.AwardID); err != nil {
			return pkgerrors.ErrInventoryFull
		}
	}
	return nil
}

func (h *awardEffectHandler) grantRuneAward(ctx context.Context, charID int64, award resolvedItemAward, result *ItemEffectResult) error {
	if h.itemService == nil || h.itemService.runeGranter == nil {
		return pkgerrors.ErrSystemError
	}
	bag, err := h.itemService.runeGranter.GrantRune(ctx, charID, award.AwardID, max(award.Count, 1))
	if err != nil {
		return err
	}
	if result.GrantedRunes == nil {
		result.GrantedRunes = &GrantedRunesResult{}
	}
	result.GrantedRunes.RuneIDs = append(result.GrantedRunes.RuneIDs, award.AwardID)
	result.GrantedRunes.Bag = bag
	return nil
}
