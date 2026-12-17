// Wing fusion, senior fusion, prefix washing, binding wash, hole drilling, and star upgrading.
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
	wingPrefixMatTID    = 2937
	wingBindMatTID      = 2843
	wingHoleMatTID      = 2907
	wingStarMatTID      = 2906
	wingPrefixSilver    = int64(50000)
	wingBindSilver      = int64(30000)
	wingHoleSilver      = int64(50000)
	wingBindNeedCount   = 10
	wingMaxBindPercent  = 21
)

var (
	wingJoinRates      = []int{100, 80, 50, 30}
	wingHoleMatCounts  = []int{1, 5, 25, 125, 625}
	wingEquStarSuccess = []int{100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30}
)

func (s *Service) validateSubWings(ctx context.Context, charID int64, mainWing *domainitem.Item, subIDs []int64, requireSameTID bool) ([]*domainitem.Item, int, error) {
	seen := map[int64]bool{mainWing.ID: true}
	subs := make([]*domainitem.Item, 0, len(subIDs))
	diffTid := 0
	for _, sid := range subIDs {
		if sid <= 0 || seen[sid] {
			continue
		}
		seen[sid] = true
		sub, tpl, err := s.resolveWingItem(ctx, charID, sid)
		if err != nil {
			return nil, 0, err
		}
		if sub.SlotType == domainitem.SlotTypeEquipped || sub.ColorCode != mainWing.ColorCode {
			return nil, 0, pkgerrors.ErrInvalidInput
		}
		if requireSameTID && sub.TemplateID != mainWing.TemplateID {
			return nil, 0, pkgerrors.ErrInvalidInput
		}
		if sub.TemplateID != mainWing.TemplateID && tpl != nil {
			diffTid++
		}
		subs = append(subs, sub)
	}
	if len(subs) == 0 {
		return nil, 0, pkgerrors.ErrInvalidInput
	}
	return subs, diffTid, nil
}

func (s *Service) promoteWingColor(ctx context.Context, mainWing *domainitem.Item, tpl *models.EquiptTemplateTemplate) error {
	mainWing.ColorCode++
	if mainWing.Properties == nil {
		mainWing.Properties = make(map[string]interface{})
	}
	mainWing.Properties["color"] = fmt.Sprintf("%d", mainWing.ColorCode)
	mainWing.Properties["quality"] = mainWing.ColorCode
	m1 := wingPropInt(mainWing.Properties, "mainPropNum1")
	if m1 <= 0 && tpl != nil {
		m1 = int(tpl.MainPropNum1)
	}
	m2 := wingPropInt(mainWing.Properties, "mainPropNum2")
	if m2 <= 0 && tpl != nil {
		m2 = int(tpl.MainPropNum2)
	}
	p1 := wingPropInt(mainWing.Properties, "propNum1")
	if p1 <= 0 && tpl != nil {
		p1 = int(tpl.PropNum1)
	}
	p2 := wingPropInt(mainWing.Properties, "propNum2")
	if p2 <= 0 && tpl != nil {
		p2 = int(tpl.PropNum2)
	}
	if tpl != nil {
		if mainWing.Properties["mainProp1"] == nil && tpl.MainProp1 > 0 {
			mainWing.Properties["mainProp1"] = int(tpl.MainProp1)
		}
		if mainWing.Properties["mainProp2"] == nil && tpl.MainProp2 > 0 {
			mainWing.Properties["mainProp2"] = int(tpl.MainProp2)
		}
		if mainWing.Properties["prop1"] == nil && tpl.Prop1 > 0 {
			mainWing.Properties["prop1"] = int(tpl.Prop1)
		}
		if mainWing.Properties["prop2"] == nil && tpl.Prop2 > 0 {
			mainWing.Properties["prop2"] = int(tpl.Prop2)
		}
	}
	if m1 > 0 {
		mainWing.Properties["mainPropNum1"] = scaleWingStat(m1, 1.2)
	}
	if m2 > 0 {
		mainWing.Properties["mainPropNum2"] = scaleWingStat(m2, 1.2)
	}
	if p1 > 0 {
		mainWing.Properties["propNum1"] = scaleWingStat(p1, 1.15)
	}
	if p2 > 0 {
		mainWing.Properties["propNum2"] = scaleWingStat(p2, 1.15)
	}
	return s.itemRepo.Update(ctx, mainWing)
}

func (s *Service) WingJoin(ctx context.Context, charID, mainID int64, subIDs []int64) (map[string]interface{}, error) {
	mainWing, tpl, err := s.resolveWingItem(ctx, charID, mainID)
	if err != nil {
		return map[string]interface{}{"f": false}, nil
	}
	if mainWing.ColorCode < 0 || mainWing.ColorCode >= 4 {
		return map[string]interface{}{"f": false}, nil
	}
	subs, diffTid, err := s.validateSubWings(ctx, charID, mainWing, subIDs, false)
	if err != nil {
		return map[string]interface{}{"f": false}, nil
	}
	for _, sub := range subs {
		if delErr := s.itemRepo.Delete(ctx, sub.ID); delErr != nil {
			return nil, delErr
		}
	}
	joinRates := wingJoinRates
	if s.rateProvider != nil {
		configured := s.rateProvider.WingJoinRates()
		joinRates = configured[:]
	}
	rate := joinRates[mainWing.ColorCode] - 5*diffTid
	if rate < 5 {
		rate = 5
	}
	if rand.Intn(100) >= rate {
		return map[string]interface{}{"f": false}, nil
	}
	if err := s.promoteWingColor(ctx, mainWing, tpl); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"f":   true,
		"i":   mainWing.ID,
		"e":   mainWing.ID,
		"sid": mainWing.CalculateSID(),
		"n":   s.buildWingDTO(mainWing),
	}, nil
}

func (s *Service) WingSeniorJoin(ctx context.Context, charID, mainID int64, subIDs []int64) (map[string]interface{}, error) {
	mainWing, tpl, err := s.resolveWingItem(ctx, charID, mainID)
	if err != nil {
		return map[string]interface{}{"f": false}, nil
	}
	if mainWing.ColorCode != 2 && mainWing.ColorCode != 3 {
		return map[string]interface{}{"f": false}, nil
	}
	subs, _, err := s.validateSubWings(ctx, charID, mainWing, subIDs, true)
	if err != nil {
		return map[string]interface{}{"f": false}, nil
	}
	n := len(subs)
	rate := 0
	if mainWing.ColorCode == 2 {
		if n < 4 || n > 10 {
			return map[string]interface{}{"f": false}, nil
		}
		rate = 50 + (n-4)*50/6
	} else {
		if n < 4 || n > 16 {
			return map[string]interface{}{"f": false}, nil
		}
		rate = 30 + (n-4)*70/12
	}
	for _, sub := range subs {
		if delErr := s.itemRepo.Delete(ctx, sub.ID); delErr != nil {
			return nil, delErr
		}
	}
	if rand.Intn(100) >= rate {
		return map[string]interface{}{"f": false}, nil
	}
	if err := s.promoteWingColor(ctx, mainWing, tpl); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"f":   true,
		"i":   mainWing.ID,
		"sid": mainWing.CalculateSID(),
		"n":   s.buildWingDTO(mainWing),
	}, nil
}

func (s *Service) ChangeWingPrefix(ctx context.Context, charID, wingID, matID int64) (map[string]interface{}, *domainchar.Character, error) {
	wing, tpl, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil || !wing.IsBound || (wing.ColorCode != 3 && wing.ColorCode != 4) {
		return map[string]interface{}{"f": false}, nil, nil
	}
	needMat := 5
	if wing.ColorCode == 4 {
		needMat = 15
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, nil, pkgerrors.ErrNotFound
	}
	if err := deductSilverAuto(char, wingPrefixSilver); err != nil {
		return map[string]interface{}{"f": false}, nil, nil
	}
	usedID, remStack, err := s.consumeBagItemByTID(ctx, charID, wingPrefixMatTID, needMat, matID)
	if err != nil {
		return map[string]interface{}{"f": false}, nil, nil
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, nil, err
	}
	baseM1 := int(tpl.MainPropNum1)
	if baseM1 <= 0 {
		baseM1 = 10
	}
	baseM2 := int(tpl.MainPropNum2)
	if baseM2 <= 0 {
		baseM2 = 10
	}
	baseP1 := int(tpl.PropNum1)
	baseP2 := int(tpl.PropNum2)
	preview := map[string]interface{}{
		"preNameType":  1 + rand.Intn(5),
		"mainProp1":    int(tpl.MainProp1),
		"mainPropNum1": baseM1 + rand.Intn(baseM1/2+5),
		"mainProp2":    int(tpl.MainProp2),
		"mainPropNum2": baseM2 + rand.Intn(baseM2/2+5),
		"prop1":        int(tpl.Prop1),
		"propNum1":     baseP1 + rand.Intn(baseP1/2+3),
		"prop2":        int(tpl.Prop2),
		"propNum2":     baseP2 + rand.Intn(baseP2/2+3),
	}
	s.mu.Lock()
	s.pendingPrefix[charID] = &pendingWingPrefix{WingID: wing.ID, Props: preview}
	s.mu.Unlock()
	if matID <= 0 {
		matID = usedID
	}
	return map[string]interface{}{
		"f":    true,
		"i":    wing.ID,
		"sid":  wing.CalculateSID(),
		"ii":   matID,
		"inum": remStack,
		"n":    preview,
	}, char, nil
}

func (s *Service) SureChangeWingPrefix(ctx context.Context, charID int64, decision int) (map[string]interface{}, error) {
	s.mu.Lock()
	pending := s.pendingPrefix[charID]
	delete(s.pendingPrefix, charID)
	s.mu.Unlock()
	if decision != 1 || pending == nil {
		return map[string]interface{}{"f": "cancel"}, nil
	}
	wing, _, err := s.resolveWingItem(ctx, charID, pending.WingID)
	if err != nil {
		return map[string]interface{}{"f": "cancel"}, nil
	}
	if wing.Properties == nil {
		wing.Properties = make(map[string]interface{})
	}
	for k, v := range pending.Props {
		wing.Properties[k] = v
	}
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"f": "sure",
		"i": wing.ID,
		"e": wing.ID,
		"n": s.buildWingDTO(wing),
	}, nil
}

func (s *Service) ChangeWingBind(ctx context.Context, charID, wingID, matID int64) (map[string]interface{}, *domainchar.Character, error) {
	wing, tpl, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil || !wing.IsBound || wing.ColorCode < 2 {
		return map[string]interface{}{"f": false}, nil, nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, nil, pkgerrors.ErrNotFound
	}
	if err := deductSilverAuto(char, wingBindSilver); err != nil {
		return map[string]interface{}{"f": false}, nil, nil
	}
	usedID, remStack, err := s.consumeBagItemByTID(ctx, charID, wingBindMatTID, wingBindNeedCount, matID)
	if err != nil {
		return map[string]interface{}{"f": false}, nil, nil
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, nil, err
	}
	m1 := wingPropInt(wing.Properties, "mainPropNum1")
	if m1 <= 0 && tpl != nil {
		m1 = int(tpl.MainPropNum1)
	}
	m2 := wingPropInt(wing.Properties, "mainPropNum2")
	if m2 <= 0 && tpl != nil {
		m2 = int(tpl.MainPropNum2)
	}
	maxB1 := m1 * wingMaxBindPercent / 100
	if maxB1 < 1 && m1 > 0 {
		maxB1 = 1
	}
	maxB2 := m2 * wingMaxBindPercent / 100
	if maxB2 < 1 && m2 > 0 {
		maxB2 = 1
	}
	b1 := 0
	if maxB1 > 0 {
		b1 = 1 + rand.Intn(maxB1)
	}
	b2 := 0
	if maxB2 > 0 {
		b2 = 1 + rand.Intn(maxB2)
	}
	s.mu.Lock()
	s.pendingBind[charID] = &pendingWingBind{WingID: wing.ID, B1: b1, B2: b2}
	s.mu.Unlock()
	if matID <= 0 {
		matID = usedID
	}
	return map[string]interface{}{
		"f":   true,
		"ii":  matID,
		"n":   remStack,
		"b1":  b1,
		"b2":  b2,
		"b11": wingPropInt(wing.Properties, "bindMainPropNum1"),
		"b12": wingPropInt(wing.Properties, "bindMainPropNum2"),
	}, char, nil
}

func (s *Service) SureChangeWingBind(ctx context.Context, charID int64, decision int) (map[string]interface{}, error) {
	s.mu.Lock()
	pending := s.pendingBind[charID]
	delete(s.pendingBind, charID)
	s.mu.Unlock()
	if decision != 1 || pending == nil {
		return map[string]interface{}{"f": "cancel"}, nil
	}
	wing, _, err := s.resolveWingItem(ctx, charID, pending.WingID)
	if err != nil {
		return map[string]interface{}{"f": "cancel"}, nil
	}
	if wing.Properties == nil {
		wing.Properties = make(map[string]interface{})
	}
	wing.Properties["bindMainPropNum1"] = pending.B1
	wing.Properties["bindMainPropNum2"] = pending.B2
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"f":  "sure",
		"b1": pending.B1,
		"b2": pending.B2,
	}, nil
}
