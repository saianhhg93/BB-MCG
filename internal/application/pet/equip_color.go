// Pet equipment colour upgrade (petEquModColor) and the colour helpers shared by the other pet gear upgrades.
// character_items.color_code is 1-based (0 = unset) while the clients use a 0-based display colour (0..4);
// every requirement, rate and response here uses the display colour.
package pet

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const petEquMaxDisplayColor = 4

var petEquStatKeys = [...]string{"mainPropNum1", "mainPropNum2", "propNum1", "propNum2"}

func petEquDisplayColor(equ *domainitem.Item) int {
	if equ == nil {
		return 0
	}
	if equ.ColorCode > 0 {
		return domainitem.EquipmentDisplayColorFromColorCode(equ.ColorCode)
	}
	return min(max(petEquipPropInt(equ.Properties, "color"), 0), petEquMaxDisplayColor)
}

func petEquColorMultiplierRange(display int) (float64, float64) {
	_, high := domainitem.EquipmentQualityMultiplierRange(display * 5)
	if display <= 0 {
		return 1, high
	}
	_, low := domainitem.EquipmentQualityMultiplierRange(display*5 - 4)
	return low, high
}

func petEquTemplateStat(tpl *models.EquiptTemplateTemplate, key string) (int, int, string) {
	switch key {
	case "mainPropNum1":
		return int(tpl.MainProp1), int(tpl.MainPropNum1), "mainProp1"
	case "mainPropNum2":
		return int(tpl.MainProp2), int(tpl.MainPropNum2), "mainProp2"
	case "propNum1":
		return int(tpl.Prop1), int(tpl.PropNum1), "prop1"
	default:
		return int(tpl.Prop2), int(tpl.PropNum2), "prop2"
	}
}

func petEquStoredStat(equ *domainitem.Item, tpl *models.EquiptTemplateTemplate, key string) (propID, value int, sameAsTemplate bool) {
	tplProp, tplValue, propKey := petEquTemplateStat(tpl, key)
	propID = petEquipPropInt(equ.Properties, propKey)
	if propID <= 0 {
		return tplProp, tplValue, true
	}
	return propID, petEquipPropInt(equ.Properties, key), propID == tplProp
}

func applyPetEquColor(equ *domainitem.Item, tpl *models.EquiptTemplateTemplate, nextDisplay int) {
	_, currentMul := petEquColorMultiplierRange(petEquDisplayColor(equ))
	nextLow, nextMul := petEquColorMultiplierRange(nextDisplay)
	if equ.Properties == nil {
		equ.Properties = make(map[string]interface{})
	}
	for _, key := range petEquStatKeys {
		propID, value, sameAsTemplate := petEquStoredStat(equ, tpl, key)
		if propID <= 0 {
			continue
		}
		scaled := int(math.Round(float64(value) * nextMul / currentMul))
		_, tplValue, propKey := petEquTemplateStat(tpl, key)
		if sameAsTemplate {
			scaled = max(scaled, int(math.Round(float64(tplValue)*nextLow)))
		}
		equ.Properties[propKey] = propID
		equ.Properties[key] = scaled
	}
	equ.ColorCode = domainitem.EquipmentColorCodeFromDisplayColor(nextDisplay)
	equ.Properties["color"] = strconv.Itoa(nextDisplay)
	if _, ok := equ.Properties["colorCode"]; ok {
		equ.Properties["colorCode"] = equ.ColorCode
	}
}

func (s *Service) openPetBench(ctx context.Context, charID, equID int64) (*appitem.Bench, *domainitem.Item, *models.EquiptTemplateTemplate, error) {
	if s.itemService == nil || s.gameDataManager == nil {
		return nil, nil, nil, pkgerrors.ErrSystemError
	}
	bench, err := s.itemService.OpenBench(ctx, charID)
	if err != nil {
		return nil, nil, nil, err
	}
	equ, err := bench.Gear(ctx, equID)
	if err != nil {
		bench.Close()
		return nil, nil, nil, newPetOperationError("Không tìm thấy trang bị pet!", pkgerrors.ErrItemNotFound)
	}
	tpl := s.gameDataManager.GetEquipment(equ.TemplateID)
	if !isPetEquipmentTemplate(tpl) {
		bench.Close()
		return nil, nil, nil, newPetOperationError("Đây không phải trang bị pet!", pkgerrors.ErrInvalidInput)
	}
	if !equ.IsBound {
		bench.Close()
		return nil, nil, nil, newPetOperationError("Phải là trang bị pet đã khóa!", pkgerrors.ErrInvalidInput)
	}
	return bench, equ, tpl, nil
}

func (s *Service) payPetEquipCost(ctx context.Context, bench *appitem.Bench, matID int64, needTID, count int, silver int64) (int, error) {
	if err := bench.TakeStone(ctx, matID, needTID, count, "Không đủ nguyên liệu!"); err != nil {
		return 0, newPetOperationError("Không đủ nguyên liệu!", errors.Join(pkgerrors.ErrInsufficientItems, bench.Cancel(ctx, err)))
	}
	err := bench.Charge(ctx, func(char *character.Character) error {
		if err := deductSilverAuto(char, silver); err != nil {
			return newPetOperationError("Không đủ bạc!", err)
		}
		return nil
	})
	if err != nil {
		return 0, bench.Cancel(ctx, err)
	}
	return bench.Ledger.Left(matID), nil
}

func (s *Service) savePetEquipment(ctx context.Context, bench *appitem.Bench, equ *domainitem.Item) error {
	if err := bench.Save(ctx, equ); err != nil {
		return bench.Cancel(ctx, err)
	}
	if equ.SlotType == domainitem.SlotTypePetEquipped {
		s.syncPetByEquippedItem(ctx, equ.CharacterID, equ.ID)
	}
	return nil
}

func (s *Service) PetEquModColor(ctx context.Context, charID, equID, matID int64) (map[string]interface{}, *character.Character, error) {
	failed := map[string]interface{}{"flag": false, "num": 0}
	bench, equ, tpl, err := s.openPetBench(ctx, charID, equID)
	if err != nil {
		return failed, nil, err
	}
	defer bench.Close()
	display := petEquDisplayColor(equ)
	if display >= petEquMaxDisplayColor {
		return failed, nil, newPetOperationError("Trang bị đã đạt màu cao nhất!", pkgerrors.ErrInvalidInput)
	}

	needTID := petEquModColorLowTID
	if display == 3 {
		needTID = petEquModColorHighTID
	}
	reqCount := specPetEquReqCount(tpl, petEquColorReq[display], false)
	_, err = s.payPetEquipCost(ctx, bench, matID, needTID, reqCount, int64(tpl.ReqLevel*tpl.ReqLevel*10))
	if err != nil {
		return failed, nil, err
	}
	failed["num"] = reqCount

	rate := petEquColorRate[display]
	if s.rateProvider != nil {
		rate = s.rateProvider.PetEquColorRates()[display]
	}
	if rand.Intn(100) >= rate {
		return failed, bench.Char, nil
	}

	applyPetEquColor(equ, tpl, display+1)
	if err := s.savePetEquipment(ctx, bench, equ); err != nil {
		return failed, bench.Char, err
	}
	return map[string]interface{}{
		"flag": true,
		"i":    equ.ID,
		"sid":  equ.CalculateSID(),
		"c":    display + 1,
		"num":  reqCount,
	}, bench.Char, nil
}
