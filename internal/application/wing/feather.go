// Feather socketing, removal, tier upgrading, and formula mixing operations.
package wing

import (
	"context"
	"fmt"
	"math/rand"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	featherUpdateLuckTID = 3021
	featherMixLuckTID    = 3017
	featherPerUpgrade    = 5
)

var (
	featherDelMoney    = []int64{25000, 125000, 700000, 4500000, 40000000}
	featherUpdateRates = []int{100, 90, 75, 55}
)

type FeatherSlotRef struct {
	Idx  int64
	Flag bool
}

func (s *Service) GetFeatherData(ctx context.Context, charID, wingID int64) (map[string]interface{}, error) {
	wing, _, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil {
		return nil, err
	}
	return s.buildWingDTO(wing), nil
}

func isFeatherHoleUnlocked(holeNum int, holeIdx int) bool {
	if holeIdx < 1 || holeIdx > 10 {
		return false
	}
	charH, petH := decodeWingHoles(holeNum)
	if holeIdx%2 == 1 {
		return (holeIdx+1)/2 <= charH
	}
	return holeIdx/2 <= petH
}

func (s *Service) sideFeatherStats(props map[string]interface{}, oddSide bool) (map[int]int, map[int]bool) {
	typeCounts := make(map[int]int)
	statUsed := make(map[int]bool)
	start := 2
	if oddSide {
		start = 1
	}
	for h := start; h <= 10; h += 2 {
		tid := wingPropInt(props, fmt.Sprintf("t%d", h))
		if tid <= 0 {
			continue
		}
		tpl := s.gameData.GetItem(tid)
		if tpl == nil {
			continue
		}
		typeCounts[int(tpl.Type)]++
		for _, statID := range []int{int(tpl.I1), int(tpl.I2), int(tpl.I3)} {
			if statID > 0 {
				statUsed[statID] = true
			}
		}
	}
	return typeCounts, statUsed
}

func (s *Service) AddWingFeather(ctx context.Context, charID, wingID int64, sets map[int]FeatherSlotRef) (int, error) {
	wing, _, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil {
		return 0, err
	}
	if wing.Properties == nil {
		wing.Properties = make(map[string]interface{})
	}
	holeNum := wingPropInt(wing.Properties, "holeNum")
	successNum := 0
	for holeIdx := 1; holeIdx <= 10; holeIdx++ {
		ref, ok := sets[holeIdx]
		if !ok || ref.Idx <= 0 {
			continue
		}
		if !isFeatherHoleUnlocked(holeNum, holeIdx) {
			continue
		}
		holeKey := fmt.Sprintf("t%d", holeIdx)
		if wingPropInt(wing.Properties, holeKey) > 0 {
			continue
		}
		mat, findErr := s.resolveItemRef(ctx, charID, ref.Idx, ref.Flag)
		if findErr != nil || mat == nil || mat.StackCount < 1 {
			continue
		}
		fTpl := s.gameData.GetItem(mat.TemplateID)
		if !isFeatherTpl(fTpl) || int(fTpl.Color) > wing.ColorCode {
			continue
		}
		oddSide := holeIdx%2 == 1
		typeCounts, statUsed := s.sideFeatherStats(wing.Properties, oddSide)
		t := int(fTpl.Type)
		capLimit := 1
		if t == 1404 {
			capLimit = 2
		}
		if typeCounts[t] >= capLimit {
			continue
		}
		dupStat := false
		for _, statID := range []int{int(fTpl.I1), int(fTpl.I2), int(fTpl.I3)} {
			if statID > 0 && statUsed[statID] {
				dupStat = true
				break
			}
		}
		if dupStat {
			continue
		}
		if _, _, consErr := s.itemService.ConsumeItemStackByID(ctx, charID, mat.ID, 1); consErr != nil {
			continue
		}
		wing.Properties[holeKey] = mat.TemplateID
		successNum++
	}
	if successNum > 0 {
		if err := s.itemRepo.Update(ctx, wing); err != nil {
			return 0, err
		}
	}
	return successNum, nil
}

func (s *Service) FeatherDel(ctx context.Context, charID, wingID int64, holeIdx int) (bool, *domainchar.Character, error) {
	if holeIdx < 1 || holeIdx > 10 {
		return false, nil, nil
	}
	wing, _, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil {
		return false, nil, nil
	}
	holeKey := fmt.Sprintf("t%d", holeIdx)
	tid := wingPropInt(wing.Properties, holeKey)
	if tid <= 0 {
		return false, nil, nil
	}
	costIdx := wing.ColorCode
	if costIdx < 0 {
		costIdx = 0
	}
	if costIdx >= len(featherDelMoney) {
		costIdx = len(featherDelMoney) - 1
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return false, nil, pkgerrors.ErrNotFound
	}
	if err := deductSilverAuto(char, featherDelMoney[costIdx]); err != nil {
		return false, nil, nil
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return false, nil, err
	}
	wing.Properties[holeKey] = 0
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		return false, nil, err
	}
	if s.itemService != nil {
		if _, err := s.itemService.AddItemWithBind(ctx, charID, tid, domainitem.ItemTypeMaterial, 1, true); err != nil {
			return false, nil, err
		}
	}
	return true, char, nil
}

func (s *Service) FeatherUpdate(ctx context.Context, charID, featherID, luckID int64, luckBasic, starOnce int, tempBagFlag bool) (map[string]interface{}, error) {
	feather, err := s.resolveItemRef(ctx, charID, featherID, tempBagFlag)
	if err != nil || feather == nil {
		return map[string]interface{}{"flag": false, "finalNum": 0}, nil
	}
	tpl := s.gameData.GetItem(feather.TemplateID)
	if !isFeatherTpl(tpl) || int(tpl.NextJewelTid) <= 0 || feather.StackCount < featherPerUpgrade {
		return map[string]interface{}{"flag": false, "finalNum": 0}, nil
	}
	updateRates := featherUpdateRates
	luckPerItem := 5
	if s.rateProvider != nil {
		configured := s.rateProvider.WingFeatherUpdateRates()
		updateRates = configured[:]
		luckPerItem = s.rateProvider.WingFeatherUpdateLuckBonus()
	}
	rateIdx := int(tpl.Color)
	if rateIdx < 0 {
		rateIdx = 0
	}
	if rateIdx >= len(updateRates) {
		rateIdx = len(updateRates) - 1
	}
	baseRate := updateRates[rateIdx]
	luckAdd := 0
	if luckID > 0 && luckBasic > 0 {
		luckAdd = luckBasic * luckPerItem
	}
	finalNum := 0
	remLuck := 0
	for feather.StackCount >= featherPerUpgrade {
		if luckID > 0 && luckBasic > 0 {
			luckItem, lErr := s.itemService.GetItemByID(ctx, charID, luckID)
			if lErr != nil || luckItem == nil || luckItem.TemplateID != featherUpdateLuckTID || luckItem.StackCount < luckBasic {
				break
			}
			updL, delL, cErr := s.itemService.ConsumeItemStackByID(ctx, charID, luckItem.ID, luckBasic)
			if cErr != nil {
				break
			}
			if !delL && updL != nil {
				remLuck = updL.StackCount
			} else {
				remLuck = 0
			}
		}
		updF, delF, cErr := s.itemService.ConsumeItemStackByID(ctx, charID, feather.ID, featherPerUpgrade)
		if cErr != nil {
			break
		}
		if delF {
			feather.StackCount = 0
		} else if updF != nil {
			feather.StackCount = updF.StackCount
		}
		if rand.Intn(100) < baseRate+luckAdd {
			finalNum++
		}
		if starOnce == 0 {
			break
		}
	}
	if finalNum > 0 && s.itemService != nil {
		if _, err := s.itemService.AddItemWithBind(ctx, charID, int(tpl.NextJewelTid), domainitem.ItemTypeMaterial, finalNum, true); err != nil {
			return nil, err
		}
	}
	return map[string]interface{}{
		"slotId":   featherID,
		"num":      feather.StackCount,
		"lSid":     luckID,
		"lnum":     remLuck,
		"flag":     finalNum > 0,
		"finalNum": finalNum,
	}, nil
}

func featherMixInputsValid(formula *models.ItemTemplateTemplate, t1, t2 int) bool {
	if formula == nil || int(formula.Type) != featherFormulaType {
		return false
	}
	req1, req2 := int(formula.I1), int(formula.I2)
	if req1 <= 0 || req2 <= 0 {
		return false
	}
	return (t1 == req1 && t2 == req2) || (t1 == req2 && t2 == req1)
}

func (s *Service) FeatherMix(ctx context.Context, charID int64, formulaRef FeatherSlotRef, featherRefs map[string]FeatherSlotRef, luckyID int64, luckyNum int, _ bool) (map[string]interface{}, error) {
	formulaItem, err := s.resolveItemRef(ctx, charID, formulaRef.Idx, formulaRef.Flag)
	if err != nil || formulaItem == nil || formulaItem.StackCount < 1 {
		return map[string]interface{}{"f": false, "fid": -1}, nil
	}
	fTpl := s.gameData.GetItem(formulaItem.TemplateID)
	r1, ok1 := featherRefs["1"]
	r2, ok2 := featherRefs["2"]
	if !ok1 || !ok2 {
		return map[string]interface{}{"f": false, "fid": -1}, nil
	}
	mat1, err1 := s.resolveItemRef(ctx, charID, r1.Idx, r1.Flag)
	mat2, err2 := s.resolveItemRef(ctx, charID, r2.Idx, r2.Flag)
	if err1 != nil || err2 != nil || mat1 == nil || mat2 == nil || mat1.ID == mat2.ID || !featherMixInputsValid(fTpl, mat1.TemplateID, mat2.TemplateID) {
		return map[string]interface{}{"f": false, "fid": -1}, nil
	}
	remLuck := 0
	if luckyID > 0 && luckyNum > 0 {
		luckItem, lErr := s.itemService.GetItemByID(ctx, charID, luckyID)
		if lErr != nil || luckItem == nil || luckItem.TemplateID != featherMixLuckTID || luckItem.StackCount < luckyNum {
			return map[string]interface{}{"f": false, "fid": -2}, nil
		}
		updL, delL, cErr := s.itemService.ConsumeItemStackByID(ctx, charID, luckItem.ID, luckyNum)
		if cErr != nil {
			return map[string]interface{}{"f": false, "fid": -2}, nil
		}
		if !delL && updL != nil {
			remLuck = updL.StackCount
		}
	}
	_, delF, _ := s.itemService.ConsumeItemStackByID(ctx, charID, formulaItem.ID, 1)
	fnum := 0
	if !delF {
		fnum = formulaItem.StackCount
	}
	upd1, del1, _ := s.itemService.ConsumeItemStackByID(ctx, charID, mat1.ID, 1)
	n1 := 0
	if !del1 && upd1 != nil {
		n1 = upd1.StackCount
	}
	upd2, del2, _ := s.itemService.ConsumeItemStackByID(ctx, charID, mat2.ID, 1)
	n2 := 0
	if !del2 && upd2 != nil {
		n2 = upd2.StackCount
	}
	outTid := int(fTpl.NextJewelTid)
	if outTid <= 0 {
		outTid = int(fTpl.I3)
	}
	outTpl := s.gameData.GetItem(outTid)
	normalRate, rareRate, luckBonus := 60, 30, 10
	if s.rateProvider != nil {
		normalRate, rareRate, luckBonus = s.rateProvider.WingFeatherMixRates()
	}
	rate := normalRate
	if outTpl != nil && outTpl.I3 > 0 {
		rate = rareRate
	}
	rate += luckyNum * luckBonus
	ok := rand.Intn(100) < rate
	if ok && outTid > 0 && s.itemService != nil {
		_, _ = s.itemService.AddItemWithBind(ctx, charID, outTid, domainitem.ItemTypeMaterial, 1, true)
	}
	return map[string]interface{}{
		"f":    ok,
		"fid":  formulaItem.ID,
		"fnum": fnum,
		"i": map[string]interface{}{
			"1": map[string]interface{}{"id": mat1.ID, "num": n1},
			"2": map[string]interface{}{"id": mat2.ID, "num": n2},
		},
		"lid":  luckyID,
		"lnum": remLuck,
	}, nil
}
