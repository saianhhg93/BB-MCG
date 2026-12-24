// Wing prefix washing, binding wash, hole drilling, and star upgrading.
package wing

import (
	"context"
	"math/rand"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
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
)

var (
	wingJoinRates      = []int{100, 80, 50, 30}
	wingHoleMatCounts  = []int{1, 5, 25, 125, 625}
	wingEquStarSuccess = []int{100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30}
)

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
	if tpl == nil {
		return map[string]interface{}{"f": false}, nil, nil
	}
	advLvl := wingPropInt(parseWingFlag(wing.Properties["flag"]), "level")
	advMult := wingAdvanceMultiplier(advLvl)
	rolled := domainitem.RollWingStats(appitem.WingBaseStatsFromTemplate(tpl), wing.ColorCode, advMult, rand.Intn)
	preview := map[string]interface{}{"preNameType": 1 + rand.Intn(5)}
	for key, value := range rolled {
		if key != "bindMainPropNum1" && key != "bindMainPropNum2" {
			preview[key] = value
		}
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
	maxBind := wingMaxBindPercentForColor(tpl, wing.ColorCode)
	b1 := rand.Intn(maxBind + 1)
	b2 := rand.Intn(maxBind + 1)
	if b1 == 0 && b2 == 0 {
		b1 = 1 + rand.Intn(maxBind)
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
