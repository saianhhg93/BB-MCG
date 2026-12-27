// Trials (Vùng Đất Rèn Luyện) run timer status, login resume/evict, and 30s timeout expiry.
package instance

import (
	"context"
	"time"

	"mcgame-server/internal/application/stagerun"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

func (s *Service) TrialsRunStatus(ctx context.Context, charID int64) (active bool, patch map[string]interface{}, hud map[string]interface{}) {
	now := s.nowFn()
	today := gametime.DayKey(now)
	weekKey := s.TrialsWeekKey()
	st, err := s.stateStore.Update(ctx, charID, domainfeature.FeatureTrials, func(cur map[string]interface{}) (bool, error) {
		return s.normalizeTrialsState(cur, today, weekKey), nil
	})
	if err != nil {
		return false, nil, map[string]interface{}{"num": float64(0), "life": -1}
	}
	run := stagerun.ReadInt(st, "run", 0)
	endAt := stagerun.ReadInt64(st, "endAt", 0)
	life := stagerun.ReadInt(st, "life", 0)
	rem := endAt - now.UnixMilli()
	if run > 0 && life > 0 && rem > 0 {
		return true, nil, map[string]interface{}{"num": float64(rem), "life": life}
	}
	patch = map[string]interface{}{
		"m":  TrialsMaxAttempts,
		"n":  stagerun.ReadInt(st, "n", 0),
		"nf": ClampTrialsFloor(stagerun.ReadInt(st, "nf", 1)),
		"ut": weekKey,
		"kt": stagerun.ReadStrMap(st, "kt"),
		"sc": stagerun.ReadStrMap(st, "sc"),
	}
	return false, patch, map[string]interface{}{"num": float64(0), "life": -1}
}

func (s *Service) ResumeOrEvictTrialsOnLogin(ctx context.Context, charID int64, currentMapID int) TrialsLoginResult {
	spec, isTrials := stagerun.TrialsFloorByMap(currentMapID)
	if !isTrials {
		return TrialsLoginResult{}
	}
	now := s.nowFn()
	today := gametime.DayKey(now)
	weekKey := s.TrialsWeekKey()
	res := TrialsLoginResult{}
	_, err := s.stateStore.Update(ctx, charID, domainfeature.FeatureTrials, func(st map[string]interface{}) (bool, error) {
		dirty := s.normalizeTrialsState(st, today, weekKey)
		run := stagerun.ReadInt(st, "run", 0)
		endAt := stagerun.ReadInt64(st, "endAt", 0)
		life := stagerun.ReadInt(st, "life", 0)
		rem := endAt - now.UnixMilli()
		if run == spec.Floor && life > 0 && rem > 0 {
			res.Resume = true
			res.HUD = map[string]interface{}{"num": float64(rem), "life": life}
			return dirty, nil
		}
		delete(st, "run")
		delete(st, "endAt")
		delete(st, "life")
		res.Evict = true
		return true, nil
	})
	if err != nil {
		return TrialsLoginResult{}
	}
	if res.Evict {
		sx, sy := s.safePoint(SafeReturnMapID)
		s.MoveCharacterMap(ctx, charID, SafeReturnMapID, sx, sy)
	}
	return res
}

func (s *Service) ExpireTimedOutTrialsRuns(ctx context.Context, candidateIDs []int64, inBattleFn func(int64) bool, now time.Time) []int64 {
	var expired []int64
	nowMs := now.UnixMilli()
	today := gametime.DayKey(now)
	weekKey := s.TrialsWeekKey()
	for _, cid := range candidateIDs {
		if cid <= 0 {
			continue
		}
		if inBattleFn != nil && inBattleFn(cid) {
			continue
		}
		evict := false
		_, err := s.stateStore.Update(ctx, cid, domainfeature.FeatureTrials, func(st map[string]interface{}) (bool, error) {
			dirty := s.normalizeTrialsState(st, today, weekKey)
			run := stagerun.ReadInt(st, "run", 0)
			endAt := stagerun.ReadInt64(st, "endAt", 0)
			if run > 0 && (endAt <= 0 || nowMs > endAt) {
				delete(st, "run")
				delete(st, "endAt")
				delete(st, "life")
				evict = true
				return true, nil
			}
			return dirty, nil
		})
		if err == nil && evict {
			sx, sy := s.safePoint(SafeReturnMapID)
			s.MoveCharacterMap(ctx, cid, SafeReturnMapID, sx, sy)
			expired = append(expired, cid)
		}
	}
	return expired
}
