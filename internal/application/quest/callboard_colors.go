// Dynamic CallBoard bounty color roll and Đông Huyền Lệnh Kỳ refresh spec resolver.
package quest

import (
	"context"
	"encoding/json"
	"math/rand"
	"sync"

	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

type callBoardSlot struct {
	ID    int  `json:"id"`
	Color int  `json:"color"`
	Taken bool `json:"taken"`
}

type callBoardState struct {
	Day       string          `json:"day"`
	Issued    bool            `json:"issued"`
	Quests    []callBoardSlot `json:"quests"`
	Refreshes int             `json:"refreshes"`
	Active    map[string]int  `json:"active"`
}

func (s *Service) loadCallBoardState(ctx context.Context, charID int64) (*callBoardState, error) {
	today := gametime.DayKey(s.now())
	st := &callBoardState{
		Day:    today,
		Active: map[string]int{},
	}
	if s.featureRepo != nil {
		rows, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if row == nil || row.FeatureKey != domainfeature.FeatureCallboard || row.State == nil {
				continue
			}
			raw, err := json.Marshal(row.State)
			if err != nil {
				return nil, err
			}
			_ = json.Unmarshal(raw, st)
			break
		}
	} else if s.callBoardMem != nil {
		s.callBoardMemMu.Lock()
		if saved := s.callBoardMem[charID]; saved != nil {
			cp := *saved
			cp.Quests = append([]callBoardSlot(nil), saved.Quests...)
			cp.Active = make(map[string]int, len(saved.Active))
			for k, v := range saved.Active {
				cp.Active[k] = v
			}
			st = &cp
		}
		s.callBoardMemMu.Unlock()
	}
	if st.Active == nil {
		st.Active = map[string]int{}
	}
	if st.Day != today {
		st.Day = today
		st.Issued = false
		st.Quests = nil
		st.Refreshes = 0
	} else if !st.Issued && (len(st.Quests) > 0 || st.Refreshes > 0) {
		st.Issued = true
	}
	return st, nil
}

func (s *Service) saveCallBoardState(ctx context.Context, charID int64, st *callBoardState) error {
	if st == nil {
		return nil
	}
	if st.Active == nil {
		st.Active = map[string]int{}
	}
	if s.featureRepo != nil {
		raw, err := json.Marshal(st)
		if err != nil {
			return err
		}
		var m map[string]interface{}
		if err := json.Unmarshal(raw, &m); err != nil {
			return err
		}
		return s.featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
			CharacterID: charID,
			FeatureKey:  domainfeature.FeatureCallboard,
			State:       m,
		})
	}
	s.callBoardMemMu.Lock()
	if s.callBoardMem == nil {
		s.callBoardMem = make(map[int64]*callBoardState)
	}
	cp := *st
	cp.Quests = append([]callBoardSlot(nil), st.Quests...)
	cp.Active = make(map[string]int, len(st.Active))
	for k, v := range st.Active {
		cp.Active[k] = v
	}
	s.callBoardMem[charID] = &cp
	s.callBoardMemMu.Unlock()
	return nil
}

var (
	callBoardRollMu sync.RWMutex
	callBoardRollFn func(int) int
)

func SetCallBoardRollFunc(fn func(int) int) {
	callBoardRollMu.Lock()
	defer callBoardRollMu.Unlock()
	callBoardRollFn = fn
}

func rollRandomCallBoardColor() int {
	callBoardRollMu.RLock()
	fn := callBoardRollFn
	callBoardRollMu.RUnlock()
	roll := 0
	if fn != nil {
		roll = fn(100)
	} else {
		roll = rand.Intn(100)
	}
	if roll < 50 {
		return 0
	}
	if roll < 85 {
		return 1
	}
	return 2
}

func resolveCallBoardRefreshSpec(refreshType int) (itemID int, fixedColor int, isRandom bool, ok bool) {
	switch refreshType {
	case 0:
		return 731, 0, true, true
	case 1:
		return 1330, 0, false, true
	case 2:
		return 1331, 1, false, true
	case 3:
		return 1332, 2, false, true
	case 4:
		return 1333, 3, false, true
	case 5:
		return 1335, 4, false, true
	default:
		return 0, 0, false, false
	}
}
