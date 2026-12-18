// Open-sourced by BaoLT

// Trials (Vùng Đất Rèn Luyện) panel init and weekly attempt reset (FIX_26).
// trialsPanelInit is a Responder RPC (Flash TrialsPassMainPanel.initView ->
// onTrialsPanelInit -> trialsCharDataInit; H5 net.call) and must not push
// onUpdateTrialsCharData: the Flash onTrialsScordUpdate indexes "trialsBtn0"+nf and an
// nf of 0 raised #1069 trialsBtn00, while the H5 push handler re-invokes trialsPanelInit.
// Payload keys mirror trialsCharDataInit: m (max attempts), n (used this week),
// t (server ms), ut (week key of the attempt counter), kt (floor -> clear week key),
// a (floor -> first-kill claimed), at (week key of the last weekly award claim),
// sc (floor -> star score), nf (last floor, always clamped to 1..5).
package instance

import (
	"context"

	domainfeature "mcgame-server/internal/domain/statfeature"
)

const (
	trialsMinFloor   = 1
	trialsMaxFloor   = 5
	trialsEmptyWeek  = "0|0|0"
	trialsWeekKeyUT  = "ut"
	trialsAttemptKey = "n"
)

func (s *Service) TrialsPanelInit(ctx context.Context, charID int64) map[string]interface{} {
	st := map[string]interface{}{}
	if charID > 0 {
		st = s.loadFeatureMap(ctx, charID, domainfeature.FeatureTrials)
		if s.applyTrialsWeeklyReset(st) {
			s.saveFeatureMap(ctx, charID, domainfeature.FeatureTrials, st)
		}
	}
	at, _ := st["at"].(string)
	if at == "" {
		at = trialsEmptyWeek
	}
	ut, _ := st[trialsWeekKeyUT].(string)
	if ut == "" {
		ut = s.TrialsWeekKey()
	}
	return map[string]interface{}{
		"m":  TrialsMaxAttempts,
		"n":  readIntFromMap(st, trialsAttemptKey, 0),
		"t":  float64(s.nowFn().UnixMilli()),
		"ut": ut,
		"kt": readStrMap(st, "kt"),
		"a":  readStrMap(st, "a"),
		"at": at,
		"sc": readStrMap(st, "sc"),
		"nf": ClampTrialsFloor(readIntFromMap(st, "nf", trialsMinFloor)),
	}
}

func (s *Service) applyTrialsWeeklyReset(st map[string]interface{}) bool {
	week := s.TrialsWeekKey()
	if cur, _ := st[trialsWeekKeyUT].(string); cur == week {
		return false
	}
	st[trialsWeekKeyUT] = week
	st[trialsAttemptKey] = 0
	return true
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
