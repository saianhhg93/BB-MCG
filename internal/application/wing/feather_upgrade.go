// Feather upgrade (five equal feathers for one of the next tier) and formula fusion. Room in the bag is checked
// before anything is spent, and the product is bound only when a bound input went into it.
package wing

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	featherUpdateLuckTID = 3021
	featherMixLuckTID    = 3017
	featherPerUpgrade    = 5
)

var featherUpdateRates = []int{100, 90, 75, 55}

func failedFeatherUpdate() map[string]interface{} {
	return map[string]interface{}{"flag": false, "finalNum": 0}
}

func failedFeatherMix(code int) map[string]interface{} {
	return map[string]interface{}{"f": false, "fid": code}
}

func (s *Service) featherUpgradeRate(color, luck int) int {
	rates, luckBonus := featherUpdateRates, 5
	if s.rateProvider != nil {
		configured := s.rateProvider.WingFeatherUpdateRates()
		rates, luckBonus = configured[:], s.rateProvider.WingFeatherUpdateLuckBonus()
	}
	return rates[min(max(color, 0), len(rates)-1)] + luck*luckBonus
}

func (s *Service) FeatherUpdate(ctx context.Context, charID, featherID, luckID int64, luckPerTry int, once, fromTempBag bool) (*Outcome, error) {
	defer s.lockCharacter(charID)()
	feather, err := s.resolveItemRef(ctx, charID, featherID, fromTempBag)
	if err != nil {
		return rejected(failedFeatherUpdate(), "")
	}
	tpl := s.gameData.GetItem(feather.TemplateID)
	if !isFeatherTpl(tpl) || int(tpl.Type) == featherFormulaType || int(tpl.NextJewelTid) <= 0 {
		return rejected(failedFeatherUpdate(), "")
	}
	tries := feather.StackCount / featherPerUpgrade
	if once {
		tries = min(tries, 1)
	}
	bound := feather.IsBound
	var luck *domainitem.Item
	if luckID > 0 && luckPerTry > 0 {
		luck, err = s.resolveItemRef(ctx, charID, luckID, false)
		if err != nil || luck.TemplateID != featherUpdateLuckTID {
			return rejected(failedFeatherUpdate(), "")
		}
		tries = min(tries, luck.StackCount/luckPerTry)
		bound = bound || luck.IsBound
	} else {
		luckID, luckPerTry = 0, 0
	}
	if tries <= 0 {
		return rejected(failedFeatherUpdate(), "")
	}
	op := s.begin(charID)
	freesSlot := !fromTempBag && feather.StackCount == tries*featherPerUpgrade
	if !op.hasRoom(ctx, int(tpl.NextJewelTid), tries, bound, freesSlot) {
		return rejected(failedFeatherUpdate(), noticeBagFull)
	}
	if err := op.take(ctx, luck, tries*luckPerTry); err != nil {
		return op.undo(ctx, failedFeatherUpdate(), err)
	}
	if err := op.take(ctx, feather, tries*featherPerUpgrade); err != nil {
		return op.undo(ctx, failedFeatherUpdate(), err)
	}
	rate := s.featherUpgradeRate(int(tpl.Color), luckPerTry)
	made := 0
	for i := 0; i < tries; i++ {
		if s.rollPercent() < rate {
			made++
		}
	}
	if made > 0 {
		if err := op.grant(ctx, int(tpl.NextJewelTid), made, bound); err != nil {
			return op.undo(ctx, failedFeatherUpdate(), err)
		}
	}
	return op.finish(map[string]interface{}{
		"slotId":   featherID,
		"num":      op.left(feather.ID),
		"lSid":     luckID,
		"lnum":     op.left(luckID),
		"flag":     made > 0,
		"finalNum": made,
	}, nil), nil
}

func featherMixInputsValid(formula *models.ItemTemplateTemplate, t1, t2 int) bool {
	if formula == nil || int(formula.Type) != featherFormulaType || int(formula.NextJewelTid) <= 0 {
		return false
	}
	req1, req2 := int(formula.I1), int(formula.I2)
	if req1 <= 0 || req2 <= 0 {
		return false
	}
	return (t1 == req1 && t2 == req2) || (t1 == req2 && t2 == req1)
}

func (s *Service) featherMixRate(output *models.ItemTemplateTemplate, luck int) int {
	normal, rare, luckBonus := 60, 30, 10
	if s.rateProvider != nil {
		normal, rare, luckBonus = s.rateProvider.WingFeatherMixRates()
	}
	if output != nil && output.I3 > 0 {
		return rare + luck*luckBonus
	}
	return normal + luck*luckBonus
}

func (s *Service) FeatherMix(ctx context.Context, charID int64, formulaRef FeatherSlotRef, featherRefs map[string]FeatherSlotRef, luckyID int64, luckyNum int) (*Outcome, error) {
	defer s.lockCharacter(charID)()
	formula, errF := s.resolveItemRef(ctx, charID, formulaRef.Idx, formulaRef.Flag)
	mat1, err1 := s.resolveItemRef(ctx, charID, featherRefs["1"].Idx, featherRefs["1"].Flag)
	mat2, err2 := s.resolveItemRef(ctx, charID, featherRefs["2"].Idx, featherRefs["2"].Flag)
	if errF != nil || err1 != nil || err2 != nil || mat1.ID == mat2.ID {
		return rejected(failedFeatherMix(-1), "")
	}
	formulaTpl := s.gameData.GetItem(formula.TemplateID)
	if !featherMixInputsValid(formulaTpl, mat1.TemplateID, mat2.TemplateID) {
		return rejected(failedFeatherMix(-1), "")
	}
	bound := formula.IsBound || mat1.IsBound || mat2.IsBound
	var luck *domainitem.Item
	if luckyID > 0 && luckyNum > 0 {
		var err error
		luck, err = s.resolveItemRef(ctx, charID, luckyID, false)
		if err != nil || luck.TemplateID != featherMixLuckTID || luck.StackCount < luckyNum {
			return rejected(failedFeatherMix(-2), "")
		}
		bound = bound || luck.IsBound
	} else {
		luckyID, luckyNum = 0, 0
	}
	op := s.begin(charID)
	outTID := int(formulaTpl.NextJewelTid)
	inputs := []*domainitem.Item{formula, mat1, mat2}
	freesSlot := false
	for _, input := range inputs {
		freesSlot = freesSlot || (input.SlotType == domainitem.SlotTypeBag && input.StackCount == 1)
	}
	if !op.hasRoom(ctx, outTID, 1, bound, freesSlot) {
		return rejected(failedFeatherMix(-1), noticeBagFull)
	}
	if err := op.take(ctx, luck, luckyNum); err != nil {
		return op.undo(ctx, failedFeatherMix(-2), err)
	}
	for _, input := range inputs {
		if err := op.take(ctx, input, 1); err != nil {
			return op.undo(ctx, failedFeatherMix(-1), err)
		}
	}
	made := s.rollPercent() < s.featherMixRate(s.gameData.GetItem(outTID), luckyNum)
	if made {
		if err := op.grant(ctx, outTID, 1, bound); err != nil {
			return op.undo(ctx, failedFeatherMix(-1), err)
		}
	}
	return op.finish(map[string]interface{}{
		"f":    made,
		"fid":  formulaRef.Idx,
		"fnum": op.left(formula.ID),
		"i": map[string]interface{}{
			"1": map[string]interface{}{"id": featherRefs["1"].Idx, "num": op.left(mat1.ID)},
			"2": map[string]interface{}{"id": featherRefs["2"].Idx, "num": op.left(mat2.ID)},
		},
		"lid":  luckyID,
		"lnum": op.left(luckyID),
	}, nil), nil
}
