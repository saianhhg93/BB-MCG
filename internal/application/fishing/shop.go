// Contest shop 90: the rod and bait 1 are free, baits 2-5 cost fishing points. Free goods are limited to what one person can
// use: one valid rod, and bait 1 only while fewer than five are in the bag.
package fishing

import (
	"context"
	"fmt"

	appitem "mcgame-server/internal/application/item"
	appshop "mcgame-server/internal/application/shop"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/fishing"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	freeBaitCap = 5
	maxPerOrder = 99
)

func (s *Service) BuyContestItem(ctx context.Context, charID int64, slot *models.ShopSlotTemplate, amount int) (*appshop.BuyResult, error) {
	templateID, equipment := int(slot.ItemID), int(slot.Type) == 19
	if int(slot.Sid) != domain.ShopID || int(slot.PType1) != domainchar.CurrencyFishingPoint || amount <= 0 || amount > maxPerOrder {
		return nil, appitem.Refusal("vật phẩm này chỉ có trong cuộc thi câu cá")
	}
	defer s.Items.LockCharacter(charID)()
	if _, _, err := s.entrant(ctx, charID); err != nil {
		return nil, err
	}
	price := int(slot.PNum1)
	if price <= 0 {
		if err := s.checkFree(ctx, charID, templateID, amount); err != nil {
			return nil, err
		}
	}
	ledger, err := s.give(ctx, charID, templateID, amount)
	if err != nil {
		return nil, err
	}
	char, err := s.pay(ctx, charID, -price*amount)
	if err != nil {
		s.undone(ctx, charID, ledger)
		return nil, err
	}
	res := &appshop.BuyResult{NewMoney: int64(char.FishingPoint), Cost: int64(price * amount), CurrencyType: domainchar.CurrencyFishingPoint}
	changes := ledger.Drain()
	for _, it := range changes.Added {
		res.AddedItemDTOs = append(res.AddedItemDTOs, s.Items.BuildClientItemDTO(it))
	}
	for _, change := range changes.Stacks {
		res.AddedItemDTOs = append(res.AddedItemDTOs, s.Items.BuildClientItemDTO(change.Item))
	}
	res.ItemData = s.notice(templateID, equipment, amount)
	return res, nil
}

func (s *Service) checkFree(ctx context.Context, charID int64, templateID, amount int) error {
	items, err := s.contestItems(ctx, charID)
	if err != nil {
		return s.fail("read bag", charID, err)
	}
	have := 0
	for _, it := range items {
		if it.TemplateID == templateID && !it.expired {
			have += it.StackCount
		}
	}
	if templateID == domain.RodID && have+amount > 1 {
		return appitem.Refusal("mỗi người chỉ được nhận 1 Cần Câu Thi Câu Cá còn hạn")
	}
	if have+amount > freeBaitCap {
		return appitem.Refusal(fmt.Sprintf("chỉ được giữ tối đa %d mồi miễn phí", freeBaitCap))
	}
	return nil
}

func (s *Service) notice(templateID int, equipment bool, amount int) map[string]interface{} {
	tableType := domainitem.TableItemTemplate
	name := ""
	kind := 0
	if equipment {
		tableType = domainitem.TableEquiptTemplate
		if tpl := s.Data.GetEquipment(templateID); tpl != nil {
			name, kind = tpl.Name, int(tpl.Kind)
		}
	} else if tpl := s.Data.GetItem(templateID); tpl != nil {
		name, kind = tpl.Name, int(tpl.Kind)
	}
	return domainitem.BuildAddItemNotice(templateID, amount, amount, 0, tableType, name, kind)
}
