// Pet equipment colour upgrade (petEquModColor) and the colour helpers shared by the other pet gear upgrades.
// character_items.color_code is 1-based (0 = unset) while the clients use a 0-based display colour (0..4);
// every requirement, rate and response here uses the display colour.
package pet

import (
	"context"
	"math"
	"math/rand"
	"strconv"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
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

func (s *Service) loadPetEquipment(ctx context.Context, charID, equID int64) (*domainitem.Item, *models.EquiptTemplateTemplate, error) {
	if s.itemRepo == nil || s.charRepo == nil || s.gameDataManager == nil {
		return nil, nil, pkgerrors.ErrSystemError
	}
	equ, err := s.itemRepo.FindByID(ctx, equID)
	if err != nil || equ == nil || equ.CharacterID != charID {
		return nil, nil, newPetOperationError("Không tìm thấy trang bị pet!", pkgerrors.ErrItemNotFound)
	}
	tpl := s.gameDataManager.GetEquipment(equ.TemplateID)
	if !isPetEquipmentTemplate(tpl) {
		return nil, nil, newPetOperationError("Đây không phải trang bị pet!", pkgerrors.ErrInvalidInput)
	}
	return equ, tpl, nil
}

func (s *Service) payPetEquipCost(ctx context.Context, charID, matID int64, needTID, reqCount int, silver int64) (*character.Character, int, error) {
	if s.itemService == nil || reqCount <= 0 {
		return nil, 0, pkgerrors.ErrInvalidInput
	}
	mat, err := s.findOwnedBagItem(ctx, charID, matID)
	if err != nil || mat.TemplateID != needTID || mat.StackCount < reqCount {
		return nil, 0, newPetOperationError("Không đủ nguyên liệu!", pkgerrors.ErrInsufficientItems)
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, 0, pkgerrors.ErrNotFound
	}
	money, moneyBind := char.Money, char.MoneyBind
	if err := deductSilverAuto(char, silver); err != nil {
		return nil, 0, newPetOperationError("Không đủ bạc!", err)
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		char.Money, char.MoneyBind = money, moneyBind
		return nil, 0, err
	}
	use, err := s.consumeBagStack(ctx, mat, reqCount)
	if err != nil {
		char.Money, char.MoneyBind = money, moneyBind
		if refundErr := s.charRepo.Update(ctx, char); refundErr != nil {
			s.logger.Error("Failed to refund pet equipment fee", zap.Int64("character_id", charID), zap.Error(refundErr))
		}
		return nil, 0, err
	}
	return char, use.Remaining, nil
}

func (s *Service) savePetEquipment(ctx context.Context, charID int64, equ *domainitem.Item) error {
	if err := s.itemRepo.Update(ctx, equ); err != nil {
		return err
	}
	if equ.SlotType == domainitem.SlotTypePetEquipped {
		s.syncPetByEquippedItem(ctx, charID, equ.ID)
	}
	return nil
}

func (s *Service) PetEquModColor(ctx context.Context, charID, equID, matID int64) (map[string]interface{}, *character.Character, error) {
	failed := map[string]interface{}{"flag": false, "num": 0}
	defer s.lockPetUpgrade(charID)()

	equ, tpl, err := s.loadPetEquipment(ctx, charID, equID)
	if err != nil {
		return failed, nil, err
	}
	display := petEquDisplayColor(equ)
	if display >= petEquMaxDisplayColor {
		return failed, nil, newPetOperationError("Trang bị đã đạt màu cao nhất!", pkgerrors.ErrInvalidInput)
	}

	needTID := petEquModColorLowTID
	if display == 3 {
		needTID = petEquModColorHighTID
	}
	reqCount := specPetEquReqCount(tpl, petEquColorReq[display], false)
	char, _, err := s.payPetEquipCost(ctx, charID, matID, needTID, reqCount, int64(tpl.ReqLevel*tpl.ReqLevel*10))
	if err != nil {
		return failed, nil, err
	}
	failed["num"] = reqCount

	rate := petEquColorRate[display]
	if s.rateProvider != nil {
		rate = s.rateProvider.PetEquColorRates()[display]
	}
	if rand.Intn(100) >= rate {
		return failed, char, nil
	}

	applyPetEquColor(equ, tpl, display+1)
	if err := s.savePetEquipment(ctx, charID, equ); err != nil {
		return failed, char, err
	}
	return map[string]interface{}{
		"flag": true,
		"i":    equ.ID,
		"sid":  equ.CalculateSID(),
		"c":    display + 1,
		"num":  reqCount,
	}, char, nil
}
