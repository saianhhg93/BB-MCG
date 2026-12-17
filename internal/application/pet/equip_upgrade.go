// Pet equipment level-up, color-up, bind-roll preview/confirm, and prefix-roll preview/confirm logic.
package pet

import (
	"context"
	"math"
	"math/rand"
	"strings"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	petEquLevelUpItemTID  = 2333
	petEquModBindItemTID  = 2809
	petEquModColorLowTID  = 2334
	petEquModColorHighTID = 2335
	petEquModPreItemTID   = 3491
	petEquSilverFixedFee  = int64(30000)
)

var (
	petEquLevelReqMap = map[int]int{40: 5, 60: 10, 80: 15, 100: 20, 120: 25, 140: 50, 160: 50}
	petEquBindReqMap  = map[int]int{40: 1, 80: 2, 100: 4, 120: 8, 140: 16, 160: 24}
	petEquColorRate   = map[int]int{0: 80, 1: 50, 2: 30, 3: 20}
	petEquColorReq    = map[int]int{0: 1, 1: 2, 2: 4, 3: 8}
	petEquPreReq      = map[int]int{3: 1, 4: 4}
)

type pendingPetBind struct {
	EquipID int64
	B11     int
	B12     int
}

type pendingPetPrefix struct {
	EquipID  int64
	NewProps map[string]interface{}
}

func isSpecPetEqu(tpl *models.EquiptTemplateTemplate) bool {
	if tpl == nil {
		return false
	}
	return int(tpl.Kind) == 9 && (int(tpl.Position) == 56 || int(tpl.Position) == 57)
}

func hasPipeClassList(reqClassID string) bool {
	return strings.HasPrefix(reqClassID, "|") && strings.HasSuffix(reqClassID, "|")
}

func specPetEquReqCount(tpl *models.EquiptTemplateTemplate, base int, forLevelUp bool) int {
	if !isSpecPetEqu(tpl) {
		return base
	}
	if hasPipeClassList(tpl.ReqClassID) {
		if forLevelUp {
			return base * 2
		}
		return base * 4
	}
	if forLevelUp {
		return int(math.Round(1.5 * float64(base)))
	}
	return base * 2
}

func petEquipPropInt(props map[string]interface{}, key string) int {
	if props == nil {
		return 0
	}
	return contractInt(props[key])
}

func (s *Service) consumePetEquipMaterial(ctx context.Context, charID, itemSlotID int64, needTID, reqCount int) (int, error) {
	if s.itemService == nil || reqCount <= 0 {
		return 0, pkgerrors.ErrInvalidInput
	}
	it, err := s.itemService.GetItemByID(ctx, charID, itemSlotID)
	if err != nil || it == nil || it.TemplateID != needTID || it.StackCount < reqCount {
		return 0, pkgerrors.ErrInsufficientFunds
	}
	updated, deleted, consErr := s.itemService.ConsumeItemStackByID(ctx, charID, itemSlotID, reqCount)
	if consErr != nil {
		return 0, consErr
	}
	if deleted || updated == nil {
		return 0, nil
	}
	return updated.StackCount, nil
}

func (s *Service) PetEquLevelUp(ctx context.Context, charID, equID, matID int64) (map[string]interface{}, *character.Character, error) {
	if s.itemRepo == nil || s.charRepo == nil || s.gameDataManager == nil {
		return map[string]interface{}{"flag": false}, nil, pkgerrors.ErrSystemError
	}
	equ, err := s.itemRepo.FindByID(ctx, equID)
	if err != nil || equ == nil || equ.CharacterID != charID {
		return map[string]interface{}{"flag": false}, nil, pkgerrors.ErrItemNotFound
	}
	tpl := s.gameDataManager.GetEquipment(equ.TemplateID)
	if !isPetEquipmentTemplate(tpl) || tpl.NextEquTid <= 0 {
		return map[string]interface{}{"flag": false}, nil, pkgerrors.ErrInvalidInput
	}
	nextTpl := s.gameDataManager.GetEquipment(int(tpl.NextEquTid))
	if nextTpl == nil {
		return map[string]interface{}{"flag": false}, nil, pkgerrors.ErrNotFound
	}

	baseReq := petEquLevelReqMap[int(tpl.ReqLevel)]
	if baseReq <= 0 {
		baseReq = 5
	}
	reqCount := specPetEquReqCount(tpl, baseReq, true)
	silverCost := int64(nextTpl.ReqLevel * nextTpl.ReqLevel * 10)

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return map[string]interface{}{"flag": false}, nil, pkgerrors.ErrNotFound
	}
	if err := deductSilverAuto(char, silverCost); err != nil {
		return map[string]interface{}{"flag": false}, nil, err
	}
	remStack, err := s.consumePetEquipMaterial(ctx, charID, matID, petEquLevelUpItemTID, reqCount)
	if err != nil {
		return map[string]interface{}{"flag": false}, nil, err
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return map[string]interface{}{"flag": false}, nil, err
	}

	equ.TemplateID = int(nextTpl.ID)
	if equ.Properties == nil {
		equ.Properties = make(map[string]interface{})
	}
	equ.Properties["mainPropNum1"] = int(nextTpl.MainPropNum1)
	equ.Properties["mainPropNum2"] = int(nextTpl.MainPropNum2)
	equ.Properties["propNum1"] = int(nextTpl.PropNum1)
	equ.Properties["propNum2"] = int(nextTpl.PropNum2)
	if err := s.itemRepo.Update(ctx, equ); err != nil {
		return map[string]interface{}{"flag": false}, nil, err
	}
	if equ.SlotType == domainitem.SlotTypePetEquipped {
		s.syncPetByEquippedItem(ctx, charID, equ.ID)
	}

	nextNext := -1
	if nextTpl.NextEquTid > 0 {
		nextNext = int(nextTpl.NextEquTid)
	}
	return map[string]interface{}{
		"flag": true,
		"num":  remStack,
		"i":    equ.ID,
		"tid":  equ.TemplateID,
		"sid":  equ.CalculateSID(),
		"next": nextNext,
	}, char, nil
}

func (s *Service) PetEquModColor(ctx context.Context, charID, equID, matID int64) (map[string]interface{}, *character.Character, error) {
	if s.itemRepo == nil || s.charRepo == nil || s.gameDataManager == nil {
		return map[string]interface{}{"flag": false, "num": 0}, nil, pkgerrors.ErrSystemError
	}
	equ, err := s.itemRepo.FindByID(ctx, equID)
	if err != nil || equ == nil || equ.CharacterID != charID {
		return map[string]interface{}{"flag": false, "num": 0}, nil, pkgerrors.ErrItemNotFound
	}
	tpl := s.gameDataManager.GetEquipment(equ.TemplateID)
	if !isPetEquipmentTemplate(tpl) || equ.ColorCode > 3 || equ.ColorCode < 0 {
		return map[string]interface{}{"flag": false, "num": 0}, nil, pkgerrors.ErrInvalidInput
	}

	needTID := petEquModColorLowTID
	if equ.ColorCode == 3 {
		needTID = petEquModColorHighTID
	}
	reqCount := specPetEquReqCount(tpl, petEquColorReq[equ.ColorCode], false)
	silverCost := int64(tpl.ReqLevel * tpl.ReqLevel * 10)

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return map[string]interface{}{"flag": false, "num": 0}, nil, pkgerrors.ErrNotFound
	}
	if err := deductSilverAuto(char, silverCost); err != nil {
		return map[string]interface{}{"flag": false, "num": 0}, nil, err
	}
	if _, err := s.consumePetEquipMaterial(ctx, charID, matID, needTID, reqCount); err != nil {
		return map[string]interface{}{"flag": false, "num": 0}, nil, err
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return map[string]interface{}{"flag": false, "num": 0}, nil, err
	}

	rate := petEquColorRate[equ.ColorCode]
	if s.rateProvider != nil && equ.ColorCode >= 0 && equ.ColorCode < 4 {
		rate = s.rateProvider.PetEquColorRates()[equ.ColorCode]
	}
	if rand.Intn(100) >= rate {
		return map[string]interface{}{
			"flag": false,
			"num":  reqCount,
		}, char, nil
	}

	equ.ColorCode++
	if equ.Properties == nil {
		equ.Properties = make(map[string]interface{})
	}
	equ.Properties["color"] = equ.ColorCode
	if err := s.itemRepo.Update(ctx, equ); err != nil {
		return map[string]interface{}{"flag": false, "num": reqCount}, nil, err
	}
	if equ.SlotType == domainitem.SlotTypePetEquipped {
		s.syncPetByEquippedItem(ctx, charID, equ.ID)
	}
	return map[string]interface{}{
		"flag": true,
		"i":    equ.ID,
		"sid":  equ.CalculateSID(),
		"c":    equ.ColorCode,
		"num":  reqCount,
	}, char, nil
}

func (s *Service) PetEquModBind(ctx context.Context, charID, equID, matID int64) (map[string]interface{}, *character.Character, error) {
	if s.itemRepo == nil || s.charRepo == nil || s.gameDataManager == nil {
		return map[string]interface{}{"f": false}, nil, pkgerrors.ErrSystemError
	}
	equ, err := s.itemRepo.FindByID(ctx, equID)
	if err != nil || equ == nil || equ.CharacterID != charID {
		return map[string]interface{}{"f": false}, nil, pkgerrors.ErrItemNotFound
	}
	tpl := s.gameDataManager.GetEquipment(equ.TemplateID)
	if !isPetEquipmentTemplate(tpl) {
		return map[string]interface{}{"f": false}, nil, pkgerrors.ErrInvalidInput
	}
	baseReq := petEquBindReqMap[int(tpl.ReqLevel)]
	if baseReq <= 0 {
		baseReq = 1
	}
	reqCount := specPetEquReqCount(tpl, baseReq, false)

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return map[string]interface{}{"f": false}, nil, pkgerrors.ErrNotFound
	}
	if err := deductSilverAuto(char, petEquSilverFixedFee); err != nil {
		return map[string]interface{}{"f": false}, nil, err
	}
	remStack, err := s.consumePetEquipMaterial(ctx, charID, matID, petEquModBindItemTID, reqCount)
	if err != nil {
		return map[string]interface{}{"f": false}, nil, err
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return map[string]interface{}{"f": false}, nil, err
	}

	b1 := petEquipPropInt(equ.Properties, "bindMainPropNum1")
	b2 := petEquipPropInt(equ.Properties, "bindMainPropNum2")
	maxB := int(tpl.BindPropNum) * 3
	if maxB < 5 {
		maxB = 10
	}
	b11 := rand.Intn(maxB) + 1
	b12 := rand.Intn(maxB) + 1

	s.pendingEquipMu.Lock()
	if s.pendingBindRolls == nil {
		s.pendingBindRolls = make(map[int64]*pendingPetBind)
	}
	s.pendingBindRolls[charID] = &pendingPetBind{EquipID: equ.ID, B11: b11, B12: b12}
	s.pendingEquipMu.Unlock()

	return map[string]interface{}{
		"f":   true,
		"ii":  matID,
		"n":   remStack,
		"b1":  b1,
		"b2":  b2,
		"b11": b11,
		"b12": b12,
	}, char, nil
}

func (s *Service) SurePetEquModBind(ctx context.Context, charID int64, decision int) (map[string]interface{}, *domainitem.Item, error) {
	s.pendingEquipMu.Lock()
	pending := s.pendingBindRolls[charID]
	delete(s.pendingBindRolls, charID)
	s.pendingEquipMu.Unlock()

	if decision != 1 || pending == nil {
		return map[string]interface{}{"f": ""}, nil, nil
	}
	equ, err := s.itemRepo.FindByID(ctx, pending.EquipID)
	if err != nil || equ == nil || equ.CharacterID != charID {
		return map[string]interface{}{"f": ""}, nil, pkgerrors.ErrItemNotFound
	}
	if equ.Properties == nil {
		equ.Properties = make(map[string]interface{})
	}
	equ.Properties["bindMainPropNum1"] = pending.B11
	equ.Properties["bindMainPropNum2"] = pending.B12
	if err := s.itemRepo.Update(ctx, equ); err != nil {
		return map[string]interface{}{"f": ""}, nil, err
	}
	if equ.SlotType == domainitem.SlotTypePetEquipped {
		s.syncPetByEquippedItem(ctx, charID, equ.ID)
	}
	return map[string]interface{}{
		"f":  "sure",
		"b1": pending.B11,
		"b2": pending.B12,
	}, equ, nil
}

func (s *Service) PetEquModPre(ctx context.Context, charID, equID, matID int64) (map[string]interface{}, *character.Character, error) {
	if s.itemRepo == nil || s.charRepo == nil || s.gameDataManager == nil {
		return map[string]interface{}{"f": false}, nil, pkgerrors.ErrSystemError
	}
	equ, err := s.itemRepo.FindByID(ctx, equID)
	if err != nil || equ == nil || equ.CharacterID != charID {
		return map[string]interface{}{"f": false}, nil, pkgerrors.ErrItemNotFound
	}
	tpl := s.gameDataManager.GetEquipment(equ.TemplateID)
	if !isPetEquipmentTemplate(tpl) || equ.ColorCode < 3 {
		return map[string]interface{}{"f": false}, nil, pkgerrors.ErrInvalidInput
	}
	baseReq := petEquPreReq[equ.ColorCode]
	if baseReq <= 0 {
		baseReq = 4
	}
	reqCount := specPetEquReqCount(tpl, baseReq, false)

	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return map[string]interface{}{"f": false}, nil, pkgerrors.ErrNotFound
	}
	if err := deductSilverAuto(char, petEquSilverFixedFee); err != nil {
		return map[string]interface{}{"f": false}, nil, err
	}
	remStack, err := s.consumePetEquipMaterial(ctx, charID, matID, petEquModPreItemTID, reqCount)
	if err != nil {
		return map[string]interface{}{"f": false}, nil, err
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return map[string]interface{}{"f": false}, nil, err
	}

	oldIns := map[string]interface{}{
		"upgradeNum":       equ.StarLevel,
		"mainProp1":        int(tpl.MainProp1),
		"mainPropNum1":     petEquipPropInt(equ.Properties, "mainPropNum1"),
		"mainProp2":        int(tpl.MainProp2),
		"mainPropNum2":     petEquipPropInt(equ.Properties, "mainPropNum2"),
		"prop1":            int(tpl.Prop1),
		"propNum1":         petEquipPropInt(equ.Properties, "propNum1"),
		"prop2":            int(tpl.Prop2),
		"propNum2":         petEquipPropInt(equ.Properties, "propNum2"),
		"bindMainPropNum1": petEquipPropInt(equ.Properties, "bindMainPropNum1"),
		"bindMainPropNum2": petEquipPropInt(equ.Properties, "bindMainPropNum2"),
	}
	newProps := map[string]interface{}{
		"mainProp1":        int(tpl.MainProp1),
		"mainPropNum1":     int(tpl.MainPropNum1) + rand.Intn(int(tpl.MainPropNum1)+10),
		"mainProp2":        int(tpl.MainProp2),
		"mainPropNum2":     int(tpl.MainPropNum2) + rand.Intn(int(tpl.MainPropNum2)+10),
		"prop1":            int(tpl.Prop1),
		"propNum1":         int(tpl.PropNum1) + rand.Intn(int(tpl.PropNum1)+10),
		"prop2":            int(tpl.Prop2),
		"propNum2":         int(tpl.PropNum2) + rand.Intn(int(tpl.PropNum2)+10),
		"bindMainPropNum1": petEquipPropInt(equ.Properties, "bindMainPropNum1"),
		"bindMainPropNum2": petEquipPropInt(equ.Properties, "bindMainPropNum2"),
	}

	s.pendingEquipMu.Lock()
	if s.pendingPreRolls == nil {
		s.pendingPreRolls = make(map[int64]*pendingPetPrefix)
	}
	s.pendingPreRolls[charID] = &pendingPetPrefix{EquipID: equ.ID, NewProps: newProps}
	s.pendingEquipMu.Unlock()

	return map[string]interface{}{
		"f":      true,
		"ii":     matID,
		"n":      remStack,
		"oldIns": oldIns,
		"newIns": newProps,
	}, char, nil
}
