// The guarding fairy: the one that follows the character on the map.
//
// Both clients build the follower from fairy.resCode, the creature model code (TBL_FAIRY_TEMPALTE.rc, 2060100300001 and
// up). A template id there makes Flash ask for a creature file that does not exist, which is Error #2044. An active skin
// is also a fairy template id and is resolved the same way. Only one fairy can guard.
//
// All 22 fairy models (NPC_CRE_300001..300022) exist in frontend/s/res with both base and _NEW variants, so every fairy
// template guards with its own model code.
//
// The first activation binds the fairy; the clients ask for that ("được kích hoạt mặc định là khóa") while binded is 0.
package fairy

import (
	"context"

	domainfairy "mcgame-server/internal/domain/fairy"
)

const (
	fairyStateRest  = domainfairy.StateRest
	fairyStateGuard = domainfairy.StateGuard
)

type StateChange struct {
	CharID  int64
	FairyID int64
	State   int
	ResCode int64
	Rested  []int64
	Bound   bool
}

func (s *State) guarding() *Fairy {
	var found *Fairy
	for _, f := range s.Fairies {
		if f != nil && f.State == fairyStateGuard && (found == nil || f.ID < found.ID) {
			found = f
		}
	}
	return found
}

func (s *Service) modelCode(tid int) int64 {
	if s.gameData == nil {
		return 0
	}
	tpl := s.gameData.GetFairyTempalte(tid)
	if tpl == nil {
		return 0
	}
	return int64(tpl.Rc)
}

func (s *Service) guardResCode(ctx context.Context, charID int64, tid int) int64 {
	if skin, err := s.loadSkinState(ctx, charID); err == nil && skin.ActFairy > 0 {
		if code := s.modelCode(skin.ActFairy); code > 0 {
			return code
		}
	}
	return s.modelCode(tid)
}

func (s *Service) ChangeState(ctx context.Context, charID, fairyID int64, newState int) (*StateChange, error) {
	defer s.lock(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	f, ok := state.fairy(fairyID)
	if !ok {
		return nil, ErrFairyMissing
	}
	change := &StateChange{CharID: charID, FairyID: fairyID, State: fairyStateRest}
	if newState == fairyStateGuard {
		change.State = fairyStateGuard
		change.ResCode = s.guardResCode(ctx, charID, f.Tid)
		change.Bound = f.Binded == 0
		f.Binded = 1
		for id, other := range state.Fairies {
			if other != nil && id != fairyID && other.State == fairyStateGuard {
				other.State = fairyStateRest
				change.Rested = append(change.Rested, id)
			}
		}
	}
	f.State = change.State
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return change, nil
}

func (s *Service) Delete(ctx context.Context, charID, fairyID int64) (wasGuarding bool, err error) {
	defer s.lock(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return false, err
	}
	f, ok := state.fairy(fairyID)
	if !ok {
		return false, ErrFairyMissing
	}
	delete(state.Fairies, fairyID)
	return f.State == fairyStateGuard, s.saveState(ctx, charID, state)
}

func (s *Service) GuardVisual(ctx context.Context, charID int64) map[string]interface{} {
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil
	}
	f := state.guarding()
	if f == nil {
		return nil
	}
	code := s.guardResCode(ctx, charID, f.Tid)
	if code <= 0 {
		return nil
	}
	return map[string]interface{}{"resCode": code}
}
