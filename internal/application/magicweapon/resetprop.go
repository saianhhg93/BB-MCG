// Open-sourced by BaoLT
// "Tái lập thuộc tính": bound main artifact of level 5+, 5 Tinh Hồn Thạch and 40000 spirit points per roll. Each of the
// two numbers lands on the top of a random tier 1..7 (GamePredef.ARTIFACT_QUALITY, 30%..90% of the template); tier 8 is
// reached with "Tăng Vòng" only. The roll is paid at the preview and applied only when the player accepts it.
package magicweapon

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
)

const (
	refuseResetLevel = appitem.Refusal("Cấp độ thần khí thấp nhất là 5")
	refuseResetStone = appitem.Refusal("Không đủ Tinh Hồn Thạch！")
)

type PropReset struct {
	ItemID         int64
	OldHP, NewHP   int
	OldSpd, NewSpd int
}

func (s *Service) ResetPropMax(ctx context.Context, charID, itemID int64) (int, int, error) {
	_, tpl, err := s.view(ctx, charID, itemID)
	if err != nil {
		return 0, 0, err
	}
	if !domainmw.IsMainTemplate(tpl) {
		return 0, 0, refuseWrongItem
	}
	return domainmw.ScaledMainProp(tpl.MainPropNum1, domainmw.StageEightMin), domainmw.ScaledMainProp(tpl.MainPropNum2, domainmw.StageEightMin), nil
}

func (s *Service) ResetProp(ctx context.Context, charID, itemID, stoneID int64) (*PropReset, *Outcome, error) {
	var preview *PropReset
	out, err := s.work(ctx, charID, func(bench *appitem.Bench) (*domainitem.Item, error) {
		gear, tpl, err := s.mainArtifact(ctx, bench, itemID)
		if err != nil {
			return nil, err
		}
		if !gear.IsBound {
			return nil, refuseUnbound
		}
		if gear.StarLevel < domainmw.MWResetLevelLimit {
			return nil, refuseResetLevel
		}
		if err := bench.TakeStone(ctx, stoneID, domainmw.StoneProp, domainmw.ResetStoneNeed, string(refuseResetStone)); err != nil {
			return nil, err
		}
		if err := bench.AddSpirit(ctx, -domainmw.ResetSpiritualityNeed); err != nil {
			return nil, err
		}
		roll := func(value float64) int {
			_, ratio := domainmw.QualityRatioRange(1 + s.pick(domainmw.ResetTierCount))
			return domainmw.ScaledMainProp(value, ratio)
		}
		preview = &PropReset{
			ItemID: gear.ID,
			OldHP:  domainmw.PropInt(gear, domainmw.PropKeyMainPropNum1), NewHP: roll(tpl.MainPropNum1),
			OldSpd: domainmw.PropInt(gear, domainmw.PropKeyMainPropNum2), NewSpd: roll(tpl.MainPropNum2),
		}
		return nil, nil
	})
	if err != nil {
		return nil, out, err
	}
	out.StoneLeft = out.Ledger.Left(stoneID)
	s.mu.Lock()
	s.resets[charID] = preview
	s.mu.Unlock()
	return preview, out, nil
}

func (s *Service) ApplyReset(ctx context.Context, charID int64) (*PropReset, *Outcome, error) {
	s.mu.Lock()
	preview := s.resets[charID]
	delete(s.resets, charID)
	s.mu.Unlock()
	if preview == nil {
		return nil, nil, nil
	}
	out, err := s.work(ctx, charID, func(bench *appitem.Bench) (*domainitem.Item, error) {
		gear, _, err := s.mainArtifact(ctx, bench, preview.ItemID)
		if err != nil {
			return nil, err
		}
		domainmw.SetPropInt(gear, domainmw.PropKeyMainPropNum1, preview.NewHP)
		domainmw.SetPropInt(gear, domainmw.PropKeyMainPropNum2, preview.NewSpd)
		return gear, bench.Save(ctx, gear)
	})
	return preview, out, err
}
