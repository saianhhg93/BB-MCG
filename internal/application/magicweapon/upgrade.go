// Open-sourced by BaoLT
// "Thăng cấp" of a main artifact: bound, paid with spirit points only, level 20 at most, level 16 and above needs a level
// 100 character. Levels 3 and 4 give the grown skills (domain/magicweapon/skills.go). The base numbers of the piece stay;
// the client and the stat sum multiply them by the level.
package magicweapon

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
)

const (
	UpgradeRefused  = 1
	UpgradeTopLevel = 2
	UpgradeUnbound  = 3

	refuseTopLevel  = appitem.Refusal("Đã thăng cấp cao nhất!")
	refuseCharLevel = appitem.Refusal("Để tiếp tục thăng cấp nhân vật cần đạt cấp 100")
)

func UpgradeFailType(err error) int {
	switch appitem.RefusalText(err, "") {
	case string(refuseTopLevel):
		return UpgradeTopLevel
	case string(refuseUnbound):
		return UpgradeUnbound
	default:
		return UpgradeRefused
	}
}

func (s *Service) GetSpiritRequire(ctx context.Context, charID, itemID int64) (int64, error) {
	gear, tpl, err := s.view(ctx, charID, itemID)
	if err != nil || !domainmw.IsMainTemplate(tpl) {
		return 0, err
	}
	return domainmw.SpiritToNext(gear.StarLevel), nil
}

func (s *Service) Upgrade(ctx context.Context, charID, itemID int64) (*Outcome, error) {
	grown := false
	out, err := s.work(ctx, charID, func(bench *appitem.Bench) (*domainitem.Item, error) {
		gear, tpl, err := s.mainArtifact(ctx, bench, itemID)
		if err != nil {
			return nil, err
		}
		if !gear.IsBound {
			return nil, refuseUnbound
		}
		if gear.StarLevel >= domainmw.MaxUpgrade {
			return nil, refuseTopLevel
		}
		if gear.StarLevel >= domainmw.UpgradeNumPlayerLevel100 && bench.Char.Level < 100 {
			return nil, refuseCharLevel
		}
		if err := bench.AddSpirit(ctx, -domainmw.SpiritToNext(gear.StarLevel)); err != nil {
			return nil, err
		}
		appitem.SetGearStar(gear, gear.StarLevel+1)
		gear.ColorCode = domainitem.EquipmentColorCodeFromDisplayColor(displayColorAt(gear.StarLevel))
		domainmw.SetPropInt(gear, "color", displayColorAt(gear.StarLevel))
		grown = domainmw.FillSkills(gear, tpl, s.pick)
		return gear, bench.Save(ctx, gear)
	})
	if err == nil && grown && out.Worn {
		s.syncSkills(ctx, charID, out)
	}
	return out, err
}

func displayColorAt(level int) int {
	switch {
	case level >= 16:
		return 4
	case level >= 11:
		return 3
	case level >= 6:
		return 2
	default:
		return 1
	}
}
