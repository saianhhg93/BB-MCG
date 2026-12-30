// Casting: the checks before a cast, what is caught when it ends, the magic chest, and which bait or lamp may be used.
package fishing

import (
	"context"
	"fmt"
	"time"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/fishing"
	domainitem "mcgame-server/internal/domain/item"

	"go.uber.org/zap"
)

type Cast struct {
	Level  int
	Golden bool
	Lamp   bool
	Time   time.Duration
}

type ownedItem struct {
	*domainitem.Item
	expired  bool
	equipped bool
}

var catchAchievements = map[int]int64{domain.LampID: 6054, domain.MermaidID: 6055, domain.PiranhaID: 6056, domain.SharkID: 6057}

func (s *Service) contestItems(ctx context.Context, charID int64) ([]ownedItem, error) {
	all, err := s.Items.GetAllItems(ctx, charID)
	if err != nil {
		return nil, err
	}
	var out []ownedItem
	for _, it := range all {
		if it == nil || !domain.IsContestItem(it.TemplateID, it.IsEquipment()) {
			continue
		}
		if it.SlotType != domainitem.SlotTypeBag && it.SlotType != domainitem.SlotTypeEquipped {
			continue
		}
		out = append(out, ownedItem{Item: it, expired: s.expired(it), equipped: it.SlotType == domainitem.SlotTypeEquipped})
	}
	return out, nil
}

func (s *Service) expired(it *domainitem.Item) bool {
	expires := int64(0)
	if ms, ok := appitem.ParseInstanceExpiryMs(it.Properties); ok {
		expires = ms
	} else if !it.IsEquipment() {
		expires = appitem.ResolveItemExpiryMs(it, s.Data.GetItem(it.TemplateID))
	} else if !it.CreatedAt.IsZero() {
		expires = it.CreatedAt.Add(time.Hour).UnixMilli()
	}
	return expires > 0 && expires <= s.Now().UnixMilli()
}

func (s *Service) PlanCast(ctx context.Context, charID int64, npcID int) (Cast, error) {
	cast := Cast{Level: domain.PoolLevel(npcID), Golden: npcID == domain.GoldenNPC}
	if cast.Level == 0 {
		return cast, appitem.Refusal(activitytime.Text(activitytime.Fishing, NoteClosed))
	}
	_, standing, err := s.entrant(ctx, charID)
	if err != nil {
		return cast, err
	}
	if err := s.rodReady(ctx, charID); err != nil {
		return cast, err
	}
	if cast.Golden {
		cast.Time = goldenCastTime
		if standing.Score <= goldenMinScore {
			return cast, appitem.Refusal(fmt.Sprintf("Cần có tổng điểm thi trên %d mới có thể câu Đàn Cá Hoàng Kim.", goldenMinScore))
		}
		if refusal := s.extras.goldenRefusal(charID, s.Now(), s.Roll); refusal != "" {
			return cast, appitem.Refusal(refusal)
		}
		return cast, nil
	}
	cast.Time = castTime(cast.Level)
	active, err := s.Buffs.ListActive(ctx, charID)
	if err != nil {
		return cast, s.fail("read buffs", charID, err)
	}
	for _, b := range active {
		if b == nil {
			continue
		}
		if b.BuffID == domain.LampBuff {
			cast.Lamp = true
			return cast, nil
		}
		if b.BuffID == domain.FirstBaitBuff+cast.Level-1 {
			return cast, nil
		}
	}
	return cast, appitem.Refusal(fmt.Sprintf("Đàn cá cấp %d cần dùng Mồi Cá Thi Đấu Cấp %d.", cast.Level, cast.Level))
}

func (s *Service) rodReady(ctx context.Context, charID int64) error {
	items, err := s.contestItems(ctx, charID)
	if err != nil {
		return s.fail("read rod", charID, err)
	}
	for _, it := range items {
		if it.TemplateID == domain.RodID && it.equipped && !it.expired {
			return nil
		}
	}
	return appitem.Refusal("Hãy trang bị Cần Câu Thi Câu Cá còn hạn trước khi câu.")
}

func (s *Service) FinishCast(ctx context.Context, charID int64, cast Cast) (*Outcome, error) {
	defer s.Items.LockCharacter(charID)()
	if _, _, err := s.entrant(ctx, charID); err != nil {
		return nil, err
	}
	putBack := func() {}
	if cast.Golden {
		undo, refusal := s.extras.takeGolden(charID, s.Now(), s.Roll)
		if refusal != "" {
			return nil, appitem.Refusal(refusal)
		}
		putBack = undo
	}
	templateID := drawCatch(cast, s.Roll)
	if templateID == nothing {
		return &Outcome{}, nil
	}
	ledger, err := s.give(ctx, charID, templateID, 1)
	if err != nil {
		putBack()
		return &Outcome{Ledger: ledger}, err
	}
	if aid := catchAchievements[templateID]; aid != 0 && s.Achievements != nil {
		if err := s.Achievements.AdvanceOne(ctx, charID, aid, 1); err != nil {
			s.Logger.Warn("fishing achievement not advanced", zap.Int64("char_id", charID), zap.Error(err))
		}
	}
	return &Outcome{Ledger: ledger, TemplateID: templateID}, nil
}

func grantOf(templateID, count int) appitem.BagGrant {
	itemType := domainitem.ItemTypeConsumable
	if domain.FishPoints(templateID) > 0 {
		itemType = domainitem.ItemTypeMaterial
	}
	if templateID == domain.RodID {
		itemType = domainitem.ItemTypeEquipment
	}
	return appitem.BagGrant{TemplateID: templateID, ItemType: itemType, Count: count, IsBound: true}
}

func (s *Service) give(ctx context.Context, charID int64, templateID, count int) (*appitem.Ledger, error) {
	ledger, grant := s.Items.OpenLedger(charID), grantOf(templateID, count)
	if err := ledger.Room(ctx, grant); err != nil {
		return ledger, appitem.Refusal(noteBagFull)
	}
	if _, err := ledger.Give(ctx, grant); err != nil {
		return s.undone(ctx, charID, ledger), s.fail("give item", charID, err)
	}
	return ledger, nil
}

func (s *Service) OpenChest(ctx context.Context, charID int64, chestID int) (*Outcome, error) {
	defer s.Items.LockCharacter(charID)()
	if _, _, err := s.entrant(ctx, charID); err != nil {
		return nil, err
	}
	putBack, ok := s.extras.takeChest(chestID, s.Now(), s.Roll)
	if !ok {
		return nil, appitem.Refusal(noteChestGone)
	}
	templateID := draw(chestOdds, s.Roll)
	ledger, err := s.give(ctx, charID, templateID, 1)
	if err != nil {
		putBack()
		return &Outcome{Ledger: ledger}, err
	}
	char, err := s.pay(ctx, charID, -chestPrice)
	if err != nil {
		putBack()
		return &Outcome{Ledger: s.undone(ctx, charID, ledger)}, err
	}
	return &Outcome{Char: char, Ledger: ledger, TemplateID: templateID, Points: -chestPrice}, nil
}

func (s *Service) CanUse(ctx context.Context, charID int64, it *domainitem.Item) error {
	if it == nil || s.expired(it) {
		return appitem.Refusal("Vật phẩm thi câu cá đã hết hạn.")
	}
	_, _, err := s.entrant(ctx, charID)
	return err
}
