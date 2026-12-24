// Open-sourced by BaoLT
// "Chuyển thuộc tính": the first piece the clients send is the target ("Thần khí mục tiêu"), the second the source that
// disappears. Both are the same main artifact, the target has the lower numbers, keeps its level and skills and becomes
// bound. Price: one Hoán Thần Thạch and 10% of the spirit points of the target's level.
package magicweapon

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"

	"go.uber.org/zap"
)

const (
	refuseOtherKind = appitem.Refusal("Chỉ có thể chuyển thuộc tính giữa những thần khí chính cùng loại!")
	refuseNotLower  = appitem.Refusal("Thần khí mục tiêu phải có điểm thuộc tính thấp hơn!")
)

func (s *Service) Transfer(ctx context.Context, charID, targetID, sourceID, stoneID int64) (*Outcome, error) {
	var source *domainitem.Item
	out, err := s.work(ctx, charID, func(bench *appitem.Bench) (*domainitem.Item, error) {
		target, tpl, err := s.mainArtifact(ctx, bench, targetID)
		if err != nil {
			return nil, err
		}
		if source, _, err = s.mainArtifact(ctx, bench, sourceID); err != nil || sourceID == targetID {
			return nil, refuseWrongItem
		}
		if source.TemplateID != target.TemplateID {
			return nil, refuseOtherKind
		}
		if propScore(target, tpl.MainPropNum1, tpl.MainPropNum2) >= propScore(source, tpl.MainPropNum1, tpl.MainPropNum2) {
			return nil, refuseNotLower
		}
		if err := bench.TakeStone(ctx, stoneID, domainmw.StoneTrans, 1, string(refuseWrongItem)); err != nil {
			return nil, err
		}
		if err := bench.AddSpirit(ctx, -domainmw.TransferCost(target.StarLevel)); err != nil {
			return nil, err
		}
		if err := bench.Ledger.Take(ctx, sourceID, 1); err != nil {
			return nil, err
		}
		for _, key := range []string{domainmw.PropKeyMainProp1, domainmw.PropKeyMainPropNum1, domainmw.PropKeyMainProp2, domainmw.PropKeyMainPropNum2} {
			target.Properties[key] = source.Properties[key]
		}
		appitem.SetGearBound(target)
		return target, bench.Save(ctx, target)
	})
	if err != nil {
		return out, err
	}
	out.StoneLeft = out.Ledger.Left(stoneID)
	s.takenOff(ctx, charID, source, out)
	s.logger.Info("MW transfer", zap.Int64("char_id", charID), zap.Int64("source", sourceID), zap.Int64("target", targetID))
	return out, nil
}

func propScore(it *domainitem.Item, base1, base2 float64) float64 {
	score := 0.0
	if base1 > 0 {
		score += domainmw.PropFloat(it, domainmw.PropKeyMainPropNum1) / base1
	}
	if base2 > 0 {
		score += domainmw.PropFloat(it, domainmw.PropKeyMainPropNum2) / base2
	}
	return score
}
