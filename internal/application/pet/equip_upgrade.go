// Pet equipment requirement tables, bind-roll preview/confirm, and prefix-roll preview/confirm logic.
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

func (s *Service) PetEquModBind(ctx context.Context, charID, equID, matID int64) (map[string]interface{}, *character.Character, error) {
	bench, equ, tpl, err := s.openPetBench(ctx, charID, equID)
	if err != nil {
		return map[string]interface{}{"f": false}, nil, err
	}
	defer bench.Close()
	baseReq := petEquBindReqMap[int(tpl.ReqLevel)]
	if baseReq <= 0 {
		baseReq = 1
	}
	reqCount := specPetEquReqCount(tpl, baseReq, false)

	remStack, err := s.payPetEquipCost(ctx, bench, matID, petEquModBindItemTID, reqCount, petEquSilverFixedFee)
	if err != nil {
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
	}, bench.Char, nil
}

func (s *Service) SurePetEquModBind(ctx context.Context, charID int64, decision int) (map[string]interface{}, *domainitem.Item, error) {
	s.pendingEquipMu.Lock()
	pending := s.pendingBindRolls[charID]
	delete(s.pendingBindRolls, charID)
	s.pendingEquipMu.Unlock()

	if decision != 1 || pending == nil {
		return map[string]interface{}{"f": ""}, nil, nil
	}
	equ, err := s.applyPetPreview(ctx, charID, pending.EquipID, map[string]interface{}{"bindMainPropNum1": pending.B11, "bindMainPropNum2": pending.B12})
	if err != nil {
		return map[string]interface{}{"f": ""}, nil, err
	}
	return map[string]interface{}{"f": "sure", "b1": pending.B11, "b2": pending.B12}, equ, nil
}

func (s *Service) SurePetEquModPre(ctx context.Context, charID int64, decision int) (map[string]interface{}, *domainitem.Item, error) {
	s.pendingEquipMu.Lock()
	pending := s.pendingPreRolls[charID]
	delete(s.pendingPreRolls, charID)
	s.pendingEquipMu.Unlock()

	if decision != 1 || pending == nil {
		return map[string]interface{}{"f": ""}, nil, nil
	}
	equ, err := s.applyPetPreview(ctx, charID, pending.EquipID, pending.NewProps)
	if err != nil {
		return map[string]interface{}{"f": ""}, nil, err
	}
	return map[string]interface{}{"f": "sure", "n": s.itemService.BuildClientItemDTO(equ)}, equ, nil
}

func (s *Service) applyPetPreview(ctx context.Context, charID, equID int64, props map[string]interface{}) (*domainitem.Item, error) {
	bench, equ, _, err := s.openPetBench(ctx, charID, equID)
	if err != nil {
		return nil, err
	}
	defer bench.Close()
	for key, value := range props {
		equ.Properties[key] = value
	}
	return equ, s.savePetEquipment(ctx, bench, equ)
}

func (s *Service) PetEquModPre(ctx context.Context, charID, equID, matID int64) (map[string]interface{}, *character.Character, error) {
	bench, equ, tpl, err := s.openPetBench(ctx, charID, equID)
	if err != nil {
		return map[string]interface{}{"f": false}, nil, err
	}
	defer bench.Close()
	display := petEquDisplayColor(equ)
	if display < 3 {
		return map[string]interface{}{"f": false}, nil, newPetOperationError("Trang bị chưa đủ phẩm chất!", pkgerrors.ErrInvalidInput)
	}
	baseReq := petEquPreReq[display]
	if baseReq <= 0 {
		baseReq = 4
	}
	reqCount := specPetEquReqCount(tpl, baseReq, false)

	remStack, err := s.payPetEquipCost(ctx, bench, matID, petEquModPreItemTID, reqCount, petEquSilverFixedFee)
	if err != nil {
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
		"mainPropNum1":     rollPetEquStat(int(tpl.MainPropNum1), display),
		"mainProp2":        int(tpl.MainProp2),
		"mainPropNum2":     rollPetEquStat(int(tpl.MainPropNum2), display),
		"prop1":            int(tpl.Prop1),
		"propNum1":         rollPetEquStat(int(tpl.PropNum1), display),
		"prop2":            int(tpl.Prop2),
		"propNum2":         rollPetEquStat(int(tpl.PropNum2), display),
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
	}, bench.Char, nil
}

func rollPetEquStat(base, display int) int {
	if base <= 0 {
		return 0
	}
	low, high := petEquColorMultiplierRange(display)
	minValue := int(math.Round(float64(base) * low))
	maxValue := int(math.Round(float64(base) * high))
	return minValue + rand.Intn(max(0, maxValue-minValue)+1)
}
