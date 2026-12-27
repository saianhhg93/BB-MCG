// Trials (Vùng Đất Rèn Luyện, K6 maps 561/559/558/560/576) run lifecycle, D9 migration, daily reset, and timer expiry.
package instance

import (
	"context"
	"fmt"
	"strconv"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

const trialsStateVersion = 2

type TrialsEnterResult struct {
	OK        bool
	TargetMap int
	SafeX     int
	SafeY     int
	Notice    string
	Patches   map[int64]map[string]interface{}
	HUD       map[string]interface{}
}

type TrialsLoginResult struct {
	Resume bool
	Evict  bool
	HUD    map[string]interface{}
}

func (s *Service) normalizeTrialsState(st map[string]interface{}, today, weekKey string) bool {
	dirty := false
	if stagerun.ReadInt(st, "v", 0) != trialsStateVersion {
		_, hasKT := st["kt"]
		_, hasSC := st["sc"]
		_, hasN := st["n"]
		_, hasNF := st["nf"]
		_, hasEnd := st["endAt"]
		_, hasLife := st["life"]
		if hasKT || hasSC || hasN || hasNF || hasEnd || hasLife {
			st["kt"] = map[string]interface{}{}
			st["sc"] = map[string]interface{}{}
			st["nf"] = 1
			st["n"] = 0
			delete(st, "endAt")
			delete(st, "life")
			delete(st, "run")
		}
		st["v"] = trialsStateVersion
		dirty = true
	}
	if stagerun.ReadString(st, "day") != today {
		st["day"] = today
		st["n"] = 0
		dirty = true
	}
	if stagerun.ReadString(st, trialsWeekKeyUT) != weekKey {
		st[trialsWeekKeyUT] = weekKey
		dirty = true
	}
	if st["at"] == nil {
		st["at"] = trialsEmptyWeek
		dirty = true
	}
	if st["kt"] == nil {
		st["kt"] = map[string]interface{}{}
		dirty = true
	}
	if st["sc"] == nil {
		st["sc"] = map[string]interface{}{}
		dirty = true
	}
	if st["a"] == nil {
		st["a"] = map[string]interface{}{}
		dirty = true
	}
	return dirty
}

func (s *Service) EnterTrialsFloor(
	ctx context.Context,
	roster []*domainchar.Character,
	floor int,
	inBattleFn func(int64) bool,
) (*TrialsEnterResult, error) {
	out := &TrialsEnterResult{Patches: make(map[int64]map[string]interface{})}
	if !TrialsOpen() {
		out.Notice = FeatureNotOpenMessage
		return out, nil
	}
	spec, ok := stagerun.TrialsFormations[floor]
	if !ok {
		out.Notice = "Ải Thí Luyện không hợp lệ."
		return out, nil
	}
	now := s.nowFn()
	today := gametime.DayKey(now)
	weekKey := s.TrialsWeekKey()

	valid, msg := stagerun.ValidatePartyMembers(roster, func(m *domainchar.Character) (bool, string) {
		if m.Level < NineFloorMinLevel {
			return false, fmt.Sprintf("%s chưa đạt cấp %d.", m.Name, NineFloorMinLevel)
		}
		if inBattleFn != nil && inBattleFn(m.ID) {
			return false, fmt.Sprintf("%s đang trong trận đấu khác.", m.Name)
		}
		st, err := s.stateStore.Update(ctx, m.ID, domainfeature.FeatureTrials, func(cur map[string]interface{}) (bool, error) {
			return s.normalizeTrialsState(cur, today, weekKey), nil
		})
		if err != nil {
			return false, fmt.Sprintf("Không thể đọc tiến độ của %s.", m.Name)
		}
		if stagerun.ReadInt(st, "n", 0) >= TrialsMaxAttempts {
			return false, fmt.Sprintf("%s đã hết lượt Thí Luyện hôm nay.", m.Name)
		}
		if floor > 1 {
			kt := stagerun.ReadStrMap(st, "kt")
			if kt[strconv.Itoa(floor-1)] == nil && kt[strconv.Itoa(floor)] == nil {
				return false, fmt.Sprintf("%s chưa vượt qua ải %d.", m.Name, floor-1)
			}
		}
		return true, ""
	})
	if !valid {
		out.Notice = msg
		return out, nil
	}

	durationMs := int64(spec.DurationMin) * 60 * 1000
	endAt := now.UnixMilli() + durationMs
	safeX, safeY := s.safePoint(spec.MapID)

	for _, m := range roster {
		if m == nil {
			continue
		}
		st, err := s.stateStore.Update(ctx, m.ID, domainfeature.FeatureTrials, func(cur map[string]interface{}) (bool, error) {
			s.normalizeTrialsState(cur, today, weekKey)
			used := stagerun.ReadInt(cur, "n", 0) + 1
			cur["m"] = TrialsMaxAttempts
			cur["n"] = used
			cur["nf"] = floor
			cur["run"] = floor
			cur["endAt"] = endAt
			cur["life"] = spec.Lives
			cur["day"] = today
			cur[trialsWeekKeyUT] = weekKey
			return true, nil
		})
		if err != nil {
			return nil, err
		}
		s.MoveCharacterMap(ctx, m.ID, spec.MapID, safeX, safeY)
		out.Patches[m.ID] = map[string]interface{}{
			"m":  TrialsMaxAttempts,
			"n":  stagerun.ReadInt(st, "n", 0),
			"nf": ClampTrialsFloor(floor),
			"ut": weekKey,
			"kt": stagerun.ReadStrMap(st, "kt"),
			"sc": stagerun.ReadStrMap(st, "sc"),
		}
	}

	out.OK = true
	out.TargetMap = spec.MapID
	out.SafeX = safeX
	out.SafeY = safeY
	out.HUD = map[string]interface{}{
		"num":  float64(durationMs),
		"life": spec.Lives,
	}
	return out, nil
}

func (s *Service) ValidateTrialsFight(ctx context.Context, roster []*domainchar.Character, mapID, floor int) (int, string, error) {
	spec, ok := stagerun.TrialsFormations[floor]
	if !ok || spec.MapID != mapID {
		return 0, "Bạn không đứng đúng bản đồ của ải Thí Luyện này.", nil
	}
	now := s.nowFn()
	nowMs := now.UnixMilli()
	today := gametime.DayKey(now)
	weekKey := s.TrialsWeekKey()

	valid, msg := stagerun.ValidatePartyMembers(roster, func(m *domainchar.Character) (bool, string) {
		st, err := s.stateStore.Update(ctx, m.ID, domainfeature.FeatureTrials, func(cur map[string]interface{}) (bool, error) {
			return s.normalizeTrialsState(cur, today, weekKey), nil
		})
		if err != nil {
			return false, fmt.Sprintf("Không thể đọc tiến độ của %s.", m.Name)
		}
		if stagerun.ReadInt(st, "run", 0) != floor {
			return false, fmt.Sprintf("%s chưa vào lượt Thí Luyện ải %d.", m.Name, floor)
		}
		endAt := stagerun.ReadInt64(st, "endAt", 0)
		if endAt <= 0 || endAt <= nowMs {
			return false, fmt.Sprintf("%s đã hết giờ Thí Luyện.", m.Name)
		}
		if stagerun.ReadInt(st, "life", 0) <= 0 {
			return false, fmt.Sprintf("%s đã hết mạng Thí Luyện.", m.Name)
		}
		return true, ""
	})
	if !valid {
		return 0, msg, nil
	}
	maxLv := stagerun.MaxMemberLevel(roster)
	if maxLv < NineFloorMinLevel {
		maxLv = NineFloorMinLevel
	}
	return maxLv, "", nil
}

func trialsStarScoreFromLives(lives int) int {
	if lives >= 3 {
		return stagerun.TrialsStar3Score
	}
	if lives == 2 {
		return stagerun.TrialsStar2Score
	}
	return stagerun.TrialsStar1Score
}

func (s *Service) OnTrialsBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	if ev.StageKey != stagerun.StageTrials {
		return
	}
	floor := ev.StageFloor
	if floor < 1 || floor > 5 {
		return
	}
	endedAt := ev.EndedAt
	if endedAt.IsZero() {
		endedAt = s.nowFn()
	}
	endedMs := endedAt.UnixMilli()
	today := gametime.DayKey(endedAt)
	weekKey := s.TrialsWeekKey()
	fKey := strconv.Itoa(floor)

	for _, charID := range ev.PlayerIDs {
		if charID <= 0 {
			continue
		}
		wonRecorded := false
		_, err := s.stateStore.Update(ctx, charID, domainfeature.FeatureTrials, func(st map[string]interface{}) (bool, error) {
			s.normalizeTrialsState(st, today, weekKey)
			if stagerun.ReadInt(st, "run", 0) != floor {
				return false, nil
			}
			endAt := stagerun.ReadInt64(st, "endAt", 0)
			if endAt <= 0 {
				return false, nil
			}
			life := stagerun.ReadInt(st, "life", TrialsLivesDefault)
			if ev.Won && endedMs <= endAt {
				kt := stagerun.ReadStrMap(st, "kt")
				kt[fKey] = weekKey
				st["kt"] = kt
				sc := stagerun.ReadStrMap(st, "sc")
				newScore := trialsStarScoreFromLives(life)
				oldScore := stagerun.ReadInt(sc, fKey, 0)
				if newScore > oldScore {
					sc[fKey] = newScore
				}
				st["sc"] = sc
				st["nf"] = ClampTrialsFloor(floor)
				delete(st, "run")
				delete(st, "endAt")
				delete(st, "life")
				wonRecorded = true
				return true, nil
			}
			if ev.Won && endedMs > endAt {
				delete(st, "run")
				delete(st, "endAt")
				delete(st, "life")
				return true, nil
			}
			life--
			st["life"] = life
			if life <= 0 || endedMs > endAt {
				delete(st, "run")
				delete(st, "endAt")
				delete(st, "life")
			}
			return true, nil
		})
		if err == nil && wonRecorded && s.dailyActRecorder != nil {
			_ = s.dailyActRecorder(ctx, charID, "38", 1)
		}
	}
}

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
