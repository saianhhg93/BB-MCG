// Open-sourced by BaoLT
// "Tăng Vòng Thần Khí": a bound level 20 main artifact at the top of tier 7 is recharged step by step along
// data_tbl_artifact (50 rows per piece: item_num, spirit_num, rate, new numbers); the 50th success makes it tier 8.
// A failed step keeps the piece and raises the next chance, stored as flag {"stageAdd": percent} which the clients print.
// The client files name no size for that raise; 5% is the step both sublimation tabs already use.
package magicweapon

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/gamedata/models"
)

const (
	stageFailBonus   = 5
	refuseStageRule  = appitem.Refusal("Thần khí chính không đủ điều kiện tăng vòng")
	refuseStageDone  = appitem.Refusal("Thần khí chính đã ở vòng 8")
	refuseStageStone = appitem.Refusal("Không đủ Pha Lê Thần Giới")
)

type StageResult struct {
	*Outcome
	Success    bool
	Calibrated bool
	FlagStr    string
}

func (s *Service) Stage(ctx context.Context, charID, itemID, stoneID int64) (*StageResult, error) {
	res := &StageResult{}
	out, err := s.work(ctx, charID, func(bench *appitem.Bench) (*domainitem.Item, error) {
		gear, tpl, err := s.mainArtifact(ctx, bench, itemID)
		if err != nil {
			return nil, err
		}
		hp, speed := domainmw.PropInt(gear, domainmw.PropKeyMainPropNum1), domainmw.PropInt(gear, domainmw.PropKeyMainPropNum2)
		if err := s.checkStageEligible(gear, tpl, hp, speed); err != nil {
			return nil, err
		}
		if !s.isOnStageMilestone(tpl, hp, speed) {
			row := s.stageCalibrationRow(tpl, hp, speed)
			if row == nil {
				return nil, refuseStageRule
			}
			flag := domainmw.ParseMainFlag(domainmw.PropString(gear, domainmw.PropKeyFlag))
			domainmw.SetPropInt(gear, domainmw.PropKeyMainPropNum1, int(row.PropNum1))
			domainmw.SetPropInt(gear, domainmw.PropKeyMainPropNum2, int(row.PropNum2))
			if res.FlagStr, err = flag.Encode(); err != nil {
				return nil, err
			}
			domainmw.SetPropString(gear, domainmw.PropKeyFlag, res.FlagStr)
			res.Success = true
			res.Calibrated = true
			return gear, bench.Save(ctx, gear)
		}
		row, err := s.stageRow(gear, tpl)
		if err != nil {
			return nil, err
		}
		if err := bench.TakeStone(ctx, stoneID, domainmw.StoneStageEight, int(row.ItemNum), string(refuseStageStone)); err != nil {
			return nil, err
		}
		if err := bench.AddSpirit(ctx, -int64(row.SpiritNum)); err != nil {
			return nil, err
		}
		flag := domainmw.ParseMainFlag(domainmw.PropString(gear, domainmw.PropKeyFlag))
		res.Success = s.roll()*100 < float64(row.Rate)+float64(flag.StageAdd)
		if res.Success {
			flag.StageAdd = 0
			domainmw.SetPropInt(gear, domainmw.PropKeyMainPropNum1, int(row.PropNum1))
			domainmw.SetPropInt(gear, domainmw.PropKeyMainPropNum2, int(row.PropNum2))
		} else {
			flag.StageAdd += stageFailBonus
		}
		if res.FlagStr, err = flag.Encode(); err != nil {
			return nil, err
		}
		domainmw.SetPropString(gear, domainmw.PropKeyFlag, res.FlagStr)
		return gear, bench.Save(ctx, gear)
	})
	res.Outcome = out
	if err == nil {
		if res.Calibrated {
			if stone, sErr := s.itemService.GetItemByID(ctx, charID, stoneID); sErr == nil && stone != nil {
				out.StoneLeft = stone.StackCount
			}
		} else {
			out.StoneLeft = out.Ledger.Left(stoneID)
		}
	}
	return res, err
}

func (s *Service) checkStageEligible(gear *domainitem.Item, tpl *models.EquiptTemplateTemplate, hp, speed int) error {
	if !gear.IsBound || gear.StarLevel < domainmw.StageEightLevel ||
		hp < domainmw.ScaledMainProp(tpl.MainPropNum1, domainmw.StageEightMin) || speed < domainmw.ScaledMainProp(tpl.MainPropNum2, domainmw.StageEightMin) {
		return refuseStageRule
	}
	if hp >= int(tpl.MainPropNum1*domainmw.StageEightMax) || speed >= int(tpl.MainPropNum2*domainmw.StageEightMax) {
		return refuseStageDone
	}
	return nil
}

func (s *Service) isOnStageMilestone(tpl *models.EquiptTemplateTemplate, hp, speed int) bool {
	if hp == domainmw.ScaledMainProp(tpl.MainPropNum1, domainmw.StageEightMin) &&
		speed == domainmw.ScaledMainProp(tpl.MainPropNum2, domainmw.StageEightMin) {
		return true
	}
	for level := 1; level <= domainmw.StageMaxLevel; level++ {
		if row := s.gameData.GetArtifactUpgrade(int(tpl.ID), level); row != nil && int(row.PropNum1) == hp && int(row.PropNum2) == speed {
			return true
		}
	}
	return false
}

func (s *Service) stageCalibrationRow(tpl *models.EquiptTemplateTemplate, hp, speed int) *models.ArtifactTemplate {
	for level := 1; level <= domainmw.StageMaxLevel; level++ {
		if row := s.gameData.GetArtifactUpgrade(int(tpl.ID), level); row != nil && int(row.PropNum1) >= hp && int(row.PropNum2) >= speed {
			return row
		}
	}
	return nil
}

func (s *Service) stageRow(gear *domainitem.Item, tpl *models.EquiptTemplateTemplate) (*models.ArtifactTemplate, error) {
	hp, speed := domainmw.PropInt(gear, domainmw.PropKeyMainPropNum1), domainmw.PropInt(gear, domainmw.PropKeyMainPropNum2)
	if err := s.checkStageEligible(gear, tpl, hp, speed); err != nil {
		return nil, err
	}
	next := 1
	for level := 1; level <= domainmw.StageMaxLevel; level++ {
		if row := s.gameData.GetArtifactUpgrade(int(tpl.ID), level); row != nil && int(row.PropNum1) <= hp && int(row.PropNum2) <= speed {
			next = level + 1
		}
	}
	row := s.gameData.GetArtifactUpgrade(int(tpl.ID), next)
	if row == nil || row.ItemNum <= 0 {
		return nil, refuseStageRule
	}
	return row, nil
}
