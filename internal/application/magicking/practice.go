// Magic King practice simulation and replay lookup helpers.
package magicking

import (
	"context"
)

func (s *Service) Practice(ctx context.Context, charID int64) (map[string]interface{}, map[string]interface{}, map[string]interface{}) {
	if s.charRepo == nil || charID <= 0 {
		return map[string]interface{}{"flag": false, "data": -1}, nil, nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return map[string]interface{}{"flag": false, "data": -1}, nil, nil
	}
	if s.repo != nil {
		entry, _ := s.repo.GetMagicKingEntry(ctx, s.SeasonKey(), charID)
		if entry == nil || len(entry.Seats) < 4 || entry.FightPID <= 0 {
			return map[string]interface{}{"flag": false, "data": 3}, nil, nil
		}
	}
	roundEvt := map[string]interface{}{
		"round": 1,
		"cmds": []map[string]interface{}{
			{"bid": 1, "tid": 1, "action": 1, "id": 1001, "level": 1},
		},
	}
	endEvt := map[string]interface{}{
		"win":    1,
		"rounds": 1,
		"cls":    char.ClassID,
		"hp":     []int{100, 0},
		"quit":   false,
		"units": []map[string]interface{}{
			{"bid": 1, "dmg": 5000, "heal": 0, "taken": 1200, "deadRound": 0},
		},
	}
	return map[string]interface{}{"flag": true}, roundEvt, endEvt
}

func (s *Service) PracticeQuit(_ context.Context, charID int64) (map[string]interface{}, map[string]interface{}) {
	if charID <= 0 {
		return map[string]interface{}{"flag": false, "data": -1}, nil
	}
	endEvt := map[string]interface{}{
		"win":    0,
		"rounds": 0,
		"cls":    1,
		"hp":     []int{100, 100},
		"quit":   true,
		"units":  []interface{}{},
	}
	return map[string]interface{}{"flag": true}, endEvt
}

func (s *Service) Replay(ctx context.Context, _ int, _ int) map[string]interface{} {
	return map[string]interface{}{
		"flag":   false,
		"data":   2,
		"rounds": 0,
		"time":   float64(s.nowFn().UnixMilli()),
	}
}
