// Bounded in-memory cache of tower duels, served to replayPetPVEFight.
package pet

import "mcgame-server/internal/domain/petarena"

const ppveMaxCachedReplays = 500

func (s *PPVEService) storeReplay(replayID string, data *petarena.DuelReplay) {
	if s == nil || replayID == "" || data == nil {
		return
	}
	s.replayMu.Lock()
	defer s.replayMu.Unlock()
	if s.replays == nil {
		s.replays = make(map[string]*petarena.DuelReplay)
	}
	if _, exists := s.replays[replayID]; !exists {
		if len(s.replays) >= ppveMaxCachedReplays && len(s.replayOrder) > 0 {
			delete(s.replays, s.replayOrder[0])
			s.replayOrder = s.replayOrder[1:]
		}
		s.replayOrder = append(s.replayOrder, replayID)
	}
	s.replays[replayID] = data
}

func (s *PPVEService) GetReplay(replayID string) (map[string]interface{}, []interface{}, bool) {
	if s == nil || replayID == "" {
		return nil, nil, false
	}
	s.replayMu.RLock()
	defer s.replayMu.RUnlock()
	rec := s.replays[replayID]
	if rec == nil {
		return nil, nil, false
	}
	return rec.Start, rec.Rounds, true
}
