// FIX_77 Part A4: grants pre-rolled loop milestone bag items and Indomitable Medal awards
// inside the loop completion ledger transaction.
package quest

import (
	"context"

	"mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
)

type GrantedMedalEntry struct {
	Slot       int
	TemplateID int
	Count      int
}

func (s *Service) applyLoopMilestoneBonusWithLedger(
	ctx context.Context,
	ledger *item.Ledger,
	charID int64,
	grants []item.BagGrant,
	medalID int,
	rewards map[string]interface{},
) (*GrantedMedalEntry, error) {
	if rewards == nil {
		return nil, nil
	}
	if s.itemService != nil && ledger != nil && len(grants) > 0 {
		itemsSlice, _ := rewards["items"].([]map[string]interface{})
		notified, _ := rewards["notifiedItems"].([]map[string]interface{})
		for _, g := range grants {
			added, err := ledger.Give(ctx, g)
			if err != nil {
				return nil, err
			}
			if added == nil {
				continue
			}
			itemsSlice = append(itemsSlice, s.itemService.BuildClientItemDTO(added))
			itemName := "Phần thưởng vòng"
			itemKind := 0
			if s.gameDataManager != nil {
				if tpl := s.gameDataManager.GetItem(g.TemplateID); tpl != nil {
					itemName = tpl.Name
					itemKind = int(tpl.Kind)
				}
			}
			notified = append(notified, map[string]interface{}{
				"i":  g.TemplateID,
				"q":  g.Count,
				"s":  "",
				"c":  domainitem.PopupNoticeColor(g.ItemType, added.ColorCode),
				"t":  29,
				"n":  itemName,
				"tt": itemKind,
			})
		}
		rewards["items"] = itemsSlice
		rewards["notifiedItems"] = notified
	}

	if medalID > 0 && s.medalGranter != nil {
		slot, total, err := s.medalGranter.AddMedalToBag(ctx, charID, medalID, 1)
		if err != nil {
			return nil, err
		}
		entry := &GrantedMedalEntry{Slot: slot, TemplateID: medalID, Count: total}
		medals, _ := rewards["grantedMedals"].([]GrantedMedalEntry)
		rewards["grantedMedals"] = append(medals, *entry)
		return entry, nil
	}
	return nil, nil
}
