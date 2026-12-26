package quest

import (
	"context"

	"mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
)

func (s *Service) applyLoopMilestoneBonus(ctx context.Context, charID int64, loopID, round int, rewards map[string]interface{}) {
	var ledger *item.Ledger
	if s.itemService != nil {
		ledger = s.itemService.OpenLedger(charID)
	}
	_ = s.applyLoopMilestoneBonusWithLedger(ctx, ledger, charID, loopID, round, rewards)
}

func (s *Service) applyLoopMilestoneBonusWithLedger(ctx context.Context, ledger *item.Ledger, charID int64, loopID, round int, rewards map[string]interface{}) error {
	if rewards == nil || round <= 0 {
		return nil
	}
	if expVal, ok := rewards["exp"].(int64); ok && expVal > 0 {
		bonusExp := (expVal * int64((round-1)%10)) / 10
		if bonusExp > 0 {
			rewards["exp"] = expVal + bonusExp
			if s.charRepo != nil {
				ch, err := s.charRepo.FindByID(ctx, charID)
				if err != nil {
					return err
				}
				if ch != nil {
					leveled := ch.GainExperience(bonusExp)
					if err := s.charRepo.Update(ctx, ch); err != nil {
						return err
					}
					if leveled {
						rewards["levelUp"] = true
					}
					rewards["newLevel"] = ch.Level
					rewards["char"] = ch
				}
			}
		}
	}

	milestoneItemID, milestoneQty := lookupLoopMilestoneItem(loopID, round)
	if milestoneItemID <= 0 || milestoneQty <= 0 || s.itemService == nil || ledger == nil {
		return nil
	}
	added, err := ledger.Give(ctx, item.BagGrant{
		TemplateID: milestoneItemID,
		ItemType:   domainitem.ItemTypeMaterial,
		Count:      milestoneQty,
		IsBound:    true,
	})
	if err != nil {
		return err
	}
	if added == nil {
		return nil
	}
	itemsSlice, _ := rewards["items"].([]map[string]interface{})
	itemsSlice = append(itemsSlice, s.itemService.BuildClientItemDTO(added))
	rewards["items"] = itemsSlice

	itemName := "Bảo Rương Thần Bí"
	itemKind := 0
	if s.gameDataManager != nil {
		if tpl := s.gameDataManager.GetItem(milestoneItemID); tpl != nil {
			itemName = tpl.Name
			itemKind = int(tpl.Kind)
		}
	}
	notified, _ := rewards["notifiedItems"].([]map[string]interface{})
	notified = append(notified, map[string]interface{}{
		"i":  milestoneItemID,
		"q":  milestoneQty,
		"s":  "",
		"c":  domainitem.PopupNoticeColor(domainitem.ItemTypeMaterial, added.ColorCode),
		"t":  29,
		"n":  itemName,
		"tt": itemKind,
	})
	rewards["notifiedItems"] = notified
	return nil
}

func lookupLoopMilestoneItem(loopID, round int) (int, int) {
	switch loopID {
	case 2:
		if round == 5 || round == 10 || round == 15 {
			return 4837, 1
		}
	case 4:
		if round == 5 || round == 10 {
			return 4837, 1
		}
	case 5:
		if round == 10 || round == 20 {
			return 4837, 1
		}
	case 6:
		if round == 10 || round == 20 {
			return 4837, 1
		}
	case 7:
		if round == 10 {
			return 4837, 2
		}
	case 9:
		if round == 50 || round == 100 || round == 150 || round == 200 {
			return 4837, round / 50
		}
	case 16:
		if round == 5 || round == 10 {
			return 4837, 1
		}
	}
	return 0, 0
}
