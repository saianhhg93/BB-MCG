// Wing evolution (newWingAdvanced/showNewWingPro), form switching, and dye recoloring.
package wing

import (
	"context"
	"errors"
	"math"
	"math/rand"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	wingFeatherFeedTID = 3627
	wingCritCharmTID   = 3628
	wingDyeNormalTID   = 3677
	wingDyeRMBAwardTID = 3762
	wingRMBDyeResCode  = int64(2070390033003)
)

var ErrWingNoDye = errors.New("Cánh này chỉ có một màu, không thể nhuộm thường.")

func buildWingResStages(tpl *models.EquiptTemplateTemplate) []int64 {
	if tpl == nil {
		return []int64{0, 0, 0}
	}
	base := int64(tpl.ResCode)
	lv5 := int64(tpl.ResCodeMale2)
	if lv5 <= 0 {
		lv5 = base
	}
	lv10 := int64(tpl.ResCodeFemale2)
	if lv10 <= 0 {
		lv10 = lv5
	}
	return []int64{base, lv5, lv10}
}

func (s *Service) buildNewWingProPayload(ctx context.Context, charID int64, wing *domainitem.Item, tpl *models.EquiptTemplateTemplate) map[string]interface{} {
	flagMap := parseWingFlag(wing.Properties["flag"])
	lvl := wingPropInt(flagMap, "level")
	curExp := wingPropInt(flagMap, "curExp")
	curRes := wingPropInt64(flagMap, "curRescode")
	if curRes <= 0 && tpl != nil {
		curRes = int64(tpl.ResCode)
	}
	nextExp := 0
	addPercent := 0
	if lvl > 0 && lvl <= len(wingProTotalAdd) {
		addPercent = wingProTotalAdd[lvl-1]
	}
	if lvl >= 0 && lvl < wingMaxAdvanceLvl {
		nextExp = wingEvolutionExpReq[lvl]
	}
	return map[string]interface{}{
		"flag":       true,
		"level":      lvl,
		"curExp":     curExp,
		"nextExp":    nextExp,
		"addPercent": addPercent,
		"curRescode": curRes,
		"itemNum1":   s.countBagItemByTID(ctx, charID, wingFeatherFeedTID),
		"itemNum2":   s.countBagItemByTID(ctx, charID, wingCritCharmTID),
		"arr":        buildWingResStages(tpl),
	}
}

func (s *Service) ShowNewWingPro(ctx context.Context, charID int64) (map[string]interface{}, error) {
	wing, tpl, err := s.findEquippedWing(ctx, charID)
	if err != nil {
		return map[string]interface{}{"flag": false}, nil
	}
	return s.buildNewWingProPayload(ctx, charID, wing, tpl), nil
}

func (s *Service) NewWingAdvanced(ctx context.Context, charID int64, useCrit bool, mode int) (map[string]interface{}, error) {
	wing, tpl, err := s.findEquippedWing(ctx, charID)
	if err != nil || !wing.IsBound || wing.ColorCode < 3 {
		return map[string]interface{}{"flag": false}, nil
	}
	flagMap := parseWingFlag(wing.Properties["flag"])
	lvl := wingPropInt(flagMap, "level")
	curExp := wingPropInt(flagMap, "curExp")
	if lvl >= wingMaxAdvanceLvl {
		return s.buildNewWingProPayload(ctx, charID, wing, tpl), nil
	}
	startLvl := lvl
	for lvl < wingMaxAdvanceLvl {
		if _, _, cErr := s.consumeBagItemByTID(ctx, charID, wingFeatherFeedTID, 1, 0); cErr != nil {
			break
		}
		gain := 10
		if useCrit {
			critX5Rate := 20
			if s.rateProvider != nil {
				critX5Rate = s.rateProvider.WingEvoCritX5Rate()
			}
			if _, _, critErr := s.consumeBagItemByTID(ctx, charID, wingCritCharmTID, 1, 0); critErr == nil {
				if rand.Intn(100) < critX5Rate {
					gain *= 5
				} else {
					gain *= 2
				}
			}
		}
		curExp += gain
		for lvl < wingMaxAdvanceLvl && curExp >= wingEvolutionExpReq[lvl] {
			curExp -= wingEvolutionExpReq[lvl]
			lvl++
		}
		if mode != 2 || lvl > startLvl {
			break
		}
	}
	if lvl >= wingMaxAdvanceLvl {
		curExp = 0
	}
	if wing.Properties == nil {
		wing.Properties = make(map[string]interface{})
	}
	if lvl > startLvl {
		oldMult := wingAdvanceMultiplier(startLvl)
		newMult := wingAdvanceMultiplier(lvl)
		ratio := newMult / oldMult
		scaleKey := func(key string, fallback int) {
			cur := wingPropInt(wing.Properties, key)
			if cur <= 0 && fallback > 0 {
				minM, _ := wingQualityMultiplierRange(wing.ColorCode)
				cur = int(math.Round(float64(fallback) * minM * oldMult))
			}
			if cur > 0 {
				wing.Properties[key] = int(math.Round(float64(cur) * ratio))
			}
		}
		var fbM1, fbM2, fbP1, fbP2 int
		if tpl != nil {
			fbM1 = int(tpl.MainPropNum1)
			fbM2 = int(tpl.MainPropNum2)
			fbP1 = int(tpl.PropNum1)
			fbP2 = int(tpl.PropNum2)
		}
		scaleKey("mainPropNum1", fbM1)
		scaleKey("mainPropNum2", fbM2)
		scaleKey("propNum1", fbP1)
		scaleKey("propNum2", fbP2)
	}
	flagMap["level"] = lvl
	flagMap["curExp"] = curExp
	if wingPropInt64(flagMap, "curRescode") <= 0 && tpl != nil {
		flagMap["curRescode"] = int64(tpl.ResCode)
	}
	wing.Properties["flag"] = marshalWingFlag(flagMap)
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		return nil, err
	}
	return s.buildNewWingProPayload(ctx, charID, wing, tpl), nil
}

func (s *Service) ChangeWingRes(ctx context.Context, charID int64, formIndex int) (map[string]interface{}, int64, error) {
	wing, tpl, err := s.findEquippedWing(ctx, charID)
	if err != nil || wing.ColorCode < 4 || formIndex < 0 || formIndex > 3 {
		return map[string]interface{}{"flag": false}, 0, nil
	}
	flagMap := parseWingFlag(wing.Properties["flag"])
	lvl := wingPropInt(flagMap, "level")
	if (formIndex == 1 && lvl < 5) || (formIndex == 2 && lvl < 10) {
		return map[string]interface{}{"flag": false}, 0, nil
	}
	stages := buildWingResStages(tpl)
	var newRes int64
	if formIndex < len(stages) {
		newRes = stages[formIndex]
	} else {
		newRes = wingPropInt64(flagMap, "dyeRescode")
		if newRes <= 0 {
			newRes = stages[0]
		}
	}
	flagMap["curRescode"] = newRes
	if wing.Properties == nil {
		wing.Properties = make(map[string]interface{})
	}
	wing.Properties["flag"] = marshalWingFlag(flagMap)
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		return nil, 0, err
	}
	return map[string]interface{}{
		"flag":       true,
		"newResCode": newRes,
	}, newRes, nil
}

func (s *Service) ChangeWingColor(ctx context.Context, charID int64, _ int) ([]WingDyePick, error) {
	_, tpl, err := s.findEquippedWing(ctx, charID)
	if err != nil {
		return nil, err
	}
	if tpl == nil {
		return nil, ErrWingNoDye
	}
	red, gold := int64(tpl.ResCode)+1, int64(tpl.ResCode)+2
	if !domainitem.WingLookExists(red) || !domainitem.WingLookExists(gold) {
		return nil, ErrWingNoDye
	}
	if _, _, err := s.consumeBagItemByTID(ctx, charID, wingDyeNormalTID, 5, 0); err != nil {
		return nil, err
	}
	picks := []WingDyePick{{Color: "red", Res: red}, {Color: "gold", Res: gold}}
	s.mu.Lock()
	s.pendingDye[charID] = picks
	s.mu.Unlock()
	return picks, nil
}

func (s *Service) ChangeRMBWingColor(ctx context.Context, charID int64) ([]WingDyePick, error) {
	if _, _, err := s.findEquippedWing(ctx, charID); err != nil {
		return nil, err
	}
	if _, _, err := s.consumeBagItemByTID(ctx, charID, wingDyeRMBAwardTID, 1, 0); err != nil {
		return nil, err
	}
	picks := []WingDyePick{
		{Color: "rmb", Res: wingRMBDyeResCode},
		{Color: "", Res: 0},
	}
	s.mu.Lock()
	s.pendingDye[charID] = picks
	s.mu.Unlock()
	return picks, nil
}

func (s *Service) OnSureChangeWingColor(ctx context.Context, charID int64, colorStr string) (bool, int64, error) {
	s.mu.Lock()
	picks := s.pendingDye[charID]
	delete(s.pendingDye, charID)
	s.mu.Unlock()
	if len(picks) == 0 {
		return false, 0, nil
	}
	chosenRes := picks[0].Res
	chosenColor := picks[0].Color
	for _, p := range picks {
		if p.Color == colorStr && p.Res > 0 {
			chosenRes = p.Res
			chosenColor = p.Color
			break
		}
	}
	wing, _, err := s.findEquippedWing(ctx, charID)
	if err != nil {
		return false, 0, pkgerrors.ErrItemNotFound
	}
	flagMap := parseWingFlag(wing.Properties["flag"])
	flagMap["curRescode"] = chosenRes
	flagMap["dyeRescode"] = chosenRes
	flagMap["wingColor"] = chosenColor
	if wing.Properties == nil {
		wing.Properties = make(map[string]interface{})
	}
	wing.Properties["flag"] = marshalWingFlag(flagMap)
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		return false, 0, err
	}
	return true, chosenRes, nil
}
