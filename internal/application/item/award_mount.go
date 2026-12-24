// Mount award rows (type 97, the TBL_MOUNT_DRESS table index) and coloured equipment award rows (FIX_46).
//
// A mount row unlocks a mount skin in the Mount panel; it never puts an item in the bag. payload.expire_minutes is
// the time added by one box. Boxes of the same mount add their time together, as the original item text states.
//
// payload.display_color is the 0-based client colour of an equipment row (4 = orange). It changes neither the
// quality nor the stats, so it suits flight items, whose values are fixed by the template.
package item

import (
	"context"
	"errors"

	domainitem "mcgame-server/internal/domain/item"
)

const (
	awardTypeMount           = 97
	awardPayloadDisplayColor = "display_color"
)

var ErrMountPermanent = errors.New("mount already owned permanently")

type MountGranter interface {
	AddDressTime(ctx context.Context, charID int64, dressID, minutes int) (expiryMs int64, err error)
}

type GrantedMountResult struct {
	DressID  int
	ExpiryMs int64
}

func (s *Service) SetMountGranter(g MountGranter) {
	s.mountGranter = g
}

func (h *awardEffectHandler) grantMountAward(ctx context.Context, charID int64, award resolvedItemAward) (GrantedMountResult, error) {
	minutes := awardExpireMinutes(award.Payload) * max(award.Count, 1)
	expiry, err := h.itemService.mountGranter.AddDressTime(ctx, charID, award.AwardID, minutes)
	return GrantedMountResult{DressID: award.AwardID, ExpiryMs: expiry}, err
}

func awardColorCode(award resolvedItemAward) int {
	if color, ok := awardPayloadInt(award.Payload, awardPayloadDisplayColor); ok && color > 0 {
		return domainitem.EquipmentColorCodeFromDisplayColor(color)
	}
	if award.ItemQuality > 0 {
		return domainitem.EquipmentColorCodeFromQuality(award.ItemQuality)
	}
	return 0
}

func hasDisplayColor(award resolvedItemAward) bool {
	color, ok := awardPayloadInt(award.Payload, awardPayloadDisplayColor)
	return ok && color > 0
}

func (h *awardEffectHandler) grantColoredEquipment(ctx context.Context, charID int64, award resolvedItemAward) ([]*GrantedItemResult, error) {
	if h.itemService == nil {
		return nil, nil
	}
	results := make([]*GrantedItemResult, 0, award.Count)
	for range award.Count {
		piece, err := h.itemService.AddItemWithColor(ctx, charID, award.AwardID, domainitem.ItemTypeEquipment, 1, awardColorCode(award))
		if err != nil {
			return nil, err
		}
		piece, err = h.itemService.overrideEquipmentExpiry(ctx, piece, awardExpireMinutes(award.Payload))
		if err != nil {
			return nil, err
		}
		results = append(results, &GrantedItemResult{TemplateID: award.AwardID, Count: 1, Item: piece})
	}
	return results, nil
}
