// Trials (Vùng Đất Rèn Luyện) panel init and daily attempt reset helpers.
package instance

import (
	"context"

	"mcgame-server/internal/application/stagerun"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

const (
	trialsMinFloor   = 1
	trialsMaxFloor   = 5
	trialsEmptyWeek  = "0|0|0"
	trialsWeekKeyUT  = "ut"
	trialsAttemptKey = "n"
)

func (s *Service) TrialsPanelInit(ctx context.Context, charID int64) map[string]interface{} {
	now := s.nowFn()
	today := gametime.DayKey(now)
	weekKey := s.TrialsWeekKey()
	st := map[string]interface{}{}
	if charID > 0 {
		loaded, err := s.stateStore.Update(ctx, charID, domainfeature.FeatureTrials, func(cur map[string]interface{}) (bool, error) {
			return s.normalizeTrialsState(cur, today, weekKey), nil
		})
		if err == nil {
			st = loaded
		}
	}
	at := stagerun.ReadString(st, "at")
	if at == "" {
		at = trialsEmptyWeek
	}
	ut := stagerun.ReadString(st, trialsWeekKeyUT)
	if ut == "" {
		ut = weekKey
	}
	return map[string]interface{}{
		"m":  TrialsMaxAttempts,
		"n":  stagerun.ReadInt(st, trialsAttemptKey, 0),
		"t":  float64(now.UnixMilli()),
		"ut": ut,
		"kt": stagerun.ReadStrMap(st, "kt"),
		"a":  stagerun.ReadStrMap(st, "a"),
		"at": at,
		"sc": stagerun.ReadStrMap(st, "sc"),
		"nf": ClampTrialsFloor(stagerun.ReadInt(st, "nf", trialsMinFloor)),
	}
}

func ClampTrialsFloor(floor int) int {
	if floor < trialsMinFloor {
		return trialsMinFloor
	}
	if floor > trialsMaxFloor {
		return trialsMaxFloor
	}
	return floor
}
