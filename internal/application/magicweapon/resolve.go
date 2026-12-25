// Open-sourced by BaoLT
// "Phân giải": a main artifact gives back 40% of its spirit points and one Thâm Lam Tinh or Thâm Hồng Tinh, a sub artifact
// one Thâm Lam Tinh; a whole stack of sub artifact packs gives one Thâm Lam Tinh per pack.
package magicweapon

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"

	"go.uber.org/zap"
)

type ResolveResult struct {
	*Outcome
	TemplateID int
	Count      int
}

func (s *Service) Resolve(ctx context.Context, charID, itemID int64, pack bool) (*ResolveResult, error) {
	res := &ResolveResult{TemplateID: domainmw.StoneRepair, Count: 1}
	var gone *domainitem.Item
	out, err := s.work(ctx, charID, func(bench *appitem.Bench) (*domainitem.Item, error) {
		if pack {
			it, err := s.itemService.GetItemByID(ctx, charID, itemID)
			if err != nil || it.IsEquipment() || !domainmw.IsSubPack(it.TemplateID) {
				return nil, refuseWrongItem
			}
			res.Count = it.StackCount
		} else {
			gear, tpl, err := s.artifact(ctx, bench, itemID)
			if err != nil {
				return nil, err
			}
			gone = gear
			if domainmw.IsMainTemplate(tpl) {
				if s.roll() < 0.5 {
					res.TemplateID = domainmw.StoneSkill
				}
				if err := bench.AddSpirit(ctx, domainmw.ResolveRefund(gear.StarLevel)); err != nil {
					return nil, err
				}
			}
		}
		if err := bench.Ledger.Take(ctx, itemID, res.Count); err != nil {
			return nil, err
		}
		grant := appitem.BagGrant{TemplateID: res.TemplateID, ItemType: domainitem.ItemTypeConsumable, Count: res.Count, IsBound: bench.Ledger.UsedBound()}
		if err := bench.Ledger.Room(ctx, grant); err != nil {
			return nil, refuseNoRoom
		}
		_, err := bench.Ledger.Give(ctx, grant)
		return nil, err
	})
	res.Outcome = out
	if err == nil && gone != nil {
		s.takenOff(ctx, charID, gone, out)
		s.logger.Info("MW resolved", zap.Int64("char_id", charID), zap.Int64("item_id", itemID), zap.Int("level", gone.StarLevel))
	}
	return res, err
}

func (s *Service) takenOff(ctx context.Context, charID int64, gone *domainitem.Item, out *Outcome) {
	if !domainmw.IsEquipped(gone) {
		return
	}
	out.Worn = true
	s.syncSkills(ctx, charID, out)
}

func (s *Service) syncSkills(ctx context.Context, charID int64, out *Outcome) {
	if s.skillGranter == nil {
		return
	}
	if err := s.skillGranter.Sync(ctx, charID); err != nil {
		s.logger.Warn("Divine artifact skills not updated", zap.Int64("char_id", charID), zap.Error(err))
	}
	out.SkillsChanged = true
}
