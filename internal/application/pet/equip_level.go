// Pet equipment level up (petEquLevelUp): moves the item to the next template and keeps the growth
// already earned from colour upgrades and prefix rolls.
package pet

import (
	"context"
	"math"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

func (s *Service) PetEquLevelUp(ctx context.Context, charID, equID, matID int64) (map[string]interface{}, *character.Character, error) {
	failed := map[string]interface{}{"flag": false}
	bench, equ, tpl, err := s.openPetBench(ctx, charID, equID)
	if err != nil {
		return failed, nil, err
	}
	defer bench.Close()
	nextTpl := s.gameDataManager.GetEquipment(int(tpl.NextEquTid))
	if tpl.NextEquTid <= 0 || nextTpl == nil {
		return failed, nil, newPetOperationError("Trang bị đã đạt cấp cao nhất!", pkgerrors.ErrInvalidInput)
	}

	baseReq := petEquLevelReqMap[int(tpl.ReqLevel)]
	if baseReq <= 0 {
		baseReq = 5
	}
	reqCount := specPetEquReqCount(tpl, baseReq, true)
	silver := int64(nextTpl.ReqLevel * nextTpl.ReqLevel * 10)
	remStack, err := s.payPetEquipCost(ctx, bench, matID, petEquLevelUpItemTID, reqCount, silver)
	if err != nil {
		return failed, nil, err
	}

	applyPetEquLevel(equ, tpl, nextTpl)
	if err := s.savePetEquipment(ctx, bench, equ); err != nil {
		return failed, bench.Char, err
	}
	s.pendingEquipMu.Lock()
	delete(s.pendingBindRolls, charID)
	delete(s.pendingPreRolls, charID)
	s.pendingEquipMu.Unlock()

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
	}, bench.Char, nil
}

func applyPetEquLevel(equ *domainitem.Item, tpl, nextTpl *models.EquiptTemplateTemplate) {
	if equ.Properties == nil {
		equ.Properties = make(map[string]interface{})
	}
	for _, key := range petEquStatKeys {
		nextProp, nextValue, propKey := petEquTemplateStat(nextTpl, key)
		_, baseValue, _ := petEquTemplateStat(tpl, key)
		_, value, sameAsTemplate := petEquStoredStat(equ, tpl, key)
		ratio := 1.0
		if sameAsTemplate && baseValue > 0 && value > baseValue {
			ratio = float64(value) / float64(baseValue)
		}
		equ.Properties[propKey] = nextProp
		equ.Properties[key] = int(math.Round(float64(nextValue) * ratio))
	}
	equ.TemplateID = int(nextTpl.ID)
	if _, ok := equ.Properties["tid"]; ok {
		equ.Properties["tid"] = equ.TemplateID
	}
}
