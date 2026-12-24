// Wing prefix wash and lock (bind) wash. The roll is paid for and shown first, and only stored when the player
// keeps it. A kept roll belongs to one wing at one colour and level: it is dropped when either changed meanwhile.
package wing

import (
	"context"
	"math/rand"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
)

const (
	wingPrefixMatTID  = 2937
	wingBindMatTID    = 2843
	wingHoleMatTID    = 2907
	wingStarMatTID    = 2906
	wingPrefixSilver  = int64(50000)
	wingBindSilver    = int64(30000)
	wingHoleSilver    = int64(50000)
	wingBindNeedCount = 10
)

var (
	wingJoinRates      = []int{100, 80, 50, 30}
	wingPrefixMatCount = map[int]int{3: 5, 4: 15}
	wingHoleMatCounts  = []int{1, 5, 25, 125, 625}
	wingEquStarSuccess = []int{100, 100, 100, 90, 80, 70, 60, 50, 30, 30, 30}
)

func failedStep() map[string]interface{} {
	return map[string]interface{}{"f": false}
}

func cancelled() map[string]interface{} {
	return map[string]interface{}{"f": "cancel"}
}

func wingLevel(wing *domainitem.Item) int {
	return wingPropInt(parseWingFlag(wing.Properties["flag"]), "level")
}

func (s *Service) ChangeWingPrefix(ctx context.Context, charID, wingID, matID int64) (*Outcome, error) {
	defer s.lockCharacter(charID)()
	wing, tpl, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil {
		return rejected(failedStep(), "")
	}
	need, washable := wingPrefixMatCount[wing.ColorCode]
	if !wing.IsBound || !washable {
		return rejected(failedStep(), "")
	}
	op := s.begin(charID)
	if err := op.takeTemplate(ctx, wingPrefixMatTID, need, matID); err != nil {
		return op.undo(ctx, failedStep(), err)
	}
	if err := op.pay(ctx, wingPrefixSilver); err != nil {
		return op.undo(ctx, failedStep(), err)
	}
	level := wingLevel(wing)
	preview := domainitem.RollWingStats(appitem.WingBaseStatsFromTemplate(tpl), wing.ColorCode, wingAdvanceMultiplier(level), rand.Intn)
	delete(preview, "bindMainPropNum1")
	delete(preview, "bindMainPropNum2")
	preview["preNameType"] = 1 + rand.Intn(5)
	s.mu.Lock()
	s.pendingPrefix[charID] = &pendingWingPrefix{WingID: wing.ID, Color: wing.ColorCode, Level: level, Props: preview}
	s.mu.Unlock()
	usedID, left := op.materialRef(matID)
	return op.finish(map[string]interface{}{
		"f":    true,
		"i":    wing.ID,
		"sid":  wing.CalculateSID(),
		"ii":   usedID,
		"inum": left,
		"n":    preview,
	}, nil), nil
}

func (s *Service) SureChangeWingPrefix(ctx context.Context, charID int64, decision int) (*Outcome, error) {
	defer s.lockCharacter(charID)()
	s.mu.Lock()
	pending := s.pendingPrefix[charID]
	delete(s.pendingPrefix, charID)
	s.mu.Unlock()
	if decision != 1 || pending == nil {
		return rejected(cancelled(), "")
	}
	wing, _, err := s.resolveWingItem(ctx, charID, pending.WingID)
	if err != nil || wing.ColorCode != pending.Color || wingLevel(wing) != pending.Level {
		return rejected(cancelled(), "")
	}
	for key, value := range pending.Props {
		wing.Properties[key] = value
	}
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		return nil, err
	}
	return s.begin(charID).finish(map[string]interface{}{
		"f": "sure",
		"i": wing.ID,
		"e": wing.ID,
		"n": s.buildWingDTO(wing),
	}, wing), nil
}

func (s *Service) ChangeWingBind(ctx context.Context, charID, wingID, matID int64) (*Outcome, error) {
	defer s.lockCharacter(charID)()
	wing, tpl, err := s.resolveWingItem(ctx, charID, wingID)
	if err != nil || !wing.IsBound || wing.ColorCode < 2 {
		return rejected(failedStep(), "")
	}
	op := s.begin(charID)
	if err := op.takeTemplate(ctx, wingBindMatTID, wingBindNeedCount, matID); err != nil {
		return op.undo(ctx, failedStep(), err)
	}
	if err := op.pay(ctx, wingBindSilver); err != nil {
		return op.undo(ctx, failedStep(), err)
	}
	b1, b2 := domainitem.RollWingBind(int(tpl.BindPropNum), wing.ColorCode, rand.Intn)
	s.mu.Lock()
	s.pendingBind[charID] = &pendingWingBind{WingID: wing.ID, B1: b1, B2: b2}
	s.mu.Unlock()
	usedID, left := op.materialRef(matID)
	return op.finish(map[string]interface{}{
		"f":   true,
		"ii":  usedID,
		"n":   left,
		"b1":  b1,
		"b2":  b2,
		"b11": wingPropInt(wing.Properties, "bindMainPropNum1"),
		"b12": wingPropInt(wing.Properties, "bindMainPropNum2"),
	}, nil), nil
}

func (s *Service) SureChangeWingBind(ctx context.Context, charID int64, decision int) (*Outcome, error) {
	defer s.lockCharacter(charID)()
	s.mu.Lock()
	pending := s.pendingBind[charID]
	delete(s.pendingBind, charID)
	s.mu.Unlock()
	if decision != 1 || pending == nil {
		return rejected(cancelled(), "")
	}
	wing, _, err := s.resolveWingItem(ctx, charID, pending.WingID)
	if err != nil {
		return rejected(cancelled(), "")
	}
	wing.Properties["bindMainPropNum1"] = pending.B1
	wing.Properties["bindMainPropNum2"] = pending.B2
	if err := s.itemRepo.Update(ctx, wing); err != nil {
		return nil, err
	}
	return s.begin(charID).finish(map[string]interface{}{
		"f":  "sure",
		"b1": pending.B1,
		"b2": pending.B2,
	}, wing), nil
}
