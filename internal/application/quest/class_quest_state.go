// Daily state persistence for class quests (type 3, FIX_84 A2) rejecting read/write/JSON errors instead of resetting.
package quest

import (
	"context"
	"encoding/json"

	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

type classQuestState struct {
	Day   string `json:"day"`
	N     int    `json:"n"`
	D     int    `json:"d"`
	Offer int    `json:"offer"`
}

func (s *Service) loadClassQuestState(ctx context.Context, charID int64) (*classQuestState, error) {
	today := gametime.DayKey(s.now())
	st := &classQuestState{Day: today}
	if s.featureRepo != nil {
		rows, err := s.featureRepo.ListCharacterFeatureStates(ctx, charID)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if row == nil || row.FeatureKey != domainfeature.FeatureClassQuest || row.State == nil {
				continue
			}
			raw, err := json.Marshal(row.State)
			if err != nil {
				return nil, err
			}
			if err := json.Unmarshal(raw, st); err != nil {
				return nil, err
			}
			break
		}
	} else {
		s.classQuestMemMu.Lock()
		if saved := s.classQuestMem[charID]; saved != nil {
			cp := *saved
			st = &cp
		}
		s.classQuestMemMu.Unlock()
	}
	if st.Day != today {
		st.Day = today
		st.N = 0
		st.D = 0
		st.Offer = 0
	}
	return st, nil
}

func (s *Service) saveClassQuestState(ctx context.Context, charID int64, st *classQuestState) error {
	if st == nil {
		return nil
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
			FeatureKey:  domainfeature.FeatureClassQuest,
			State:       m,
		})
	}
	s.classQuestMemMu.Lock()
	if s.classQuestMem == nil {
		s.classQuestMem = make(map[int64]*classQuestState)
	}
	cp := *st
	s.classQuestMem[charID] = &cp
	s.classQuestMemMu.Unlock()
	return nil
}
