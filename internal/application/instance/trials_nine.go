// Trials (floors 1..5, maps 558..561) and Nine Floor Boss (floors 1..9) progression and awards.
// Trials attempts (n) reset weekly via applyTrialsWeeklyReset (trials_panel.go, FIX_26).
package instance

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

const (
	TrialsMaxAttempts  = 5
	TrialsLivesDefault = 3
	TrialsTimerMs      = int64(600000)
	NineFloorMinLevel  = 130
	NineFloorMax       = 9
	NineFloorDailyMax  = 3
	NineFloorClaimGold = 20
)

var (
	trialsFloorMaps = map[int]int{1: 558, 2: 559, 3: 560, 4: 562, 5: 561}
	trialsWeeklyMap = map[int][]AwardPair{
		1: {{4730, 1}, {4724, 3}, {4674, 1}, {4673, 1}, {4740, 1}},
		2: {{4731, 1}, {4591, 1}, {4674, 2}, {4741, 1}},
		3: {{4732, 1}, {4591, 1}, {4724, 2}, {4674, 4}, {4742, 1}},
		4: {{4733, 1}, {4591, 1}, {4724, 4}, {4674, 5}, {4743, 1}},
		5: {{4734, 1}, {4591, 2}, {4724, 2}, {4674, 6}, {4744, 1}},
	}
	trialsFirstKillMap = map[int][]AwardPair{
		1: {{4725, 1}, {4591, 1}, {4674, 4}, {4735, 1}},
		2: {{4726, 1}, {4591, 2}, {4674, 5}, {4736, 1}},
		3: {{4727, 1}, {4592, 1}, {4674, 8}, {4737, 1}},
		4: {{4728, 1}, {4592, 1}, {4674, 9}, {4738, 1}},
		5: {{4729, 1}, {4592, 2}, {4674, 10}, {4739, 1}},
	}
)

func (s *Service) TrialsWeekKey() string {
	mon := gametime.StartOfWeekMonday(s.nowFn())
	return fmt.Sprintf("%d|%d|1", int(mon.Month())-1, mon.Day())
}

func (s *Service) TrialsStart(ctx context.Context, charID int64, floor int) (int, map[string]interface{}, map[string]interface{}, bool) {
	if !TrialsOpen() {
		return 0, nil, nil, false
	}
	if floor < 1 || floor > 5 || charID <= 0 {
		return 0, nil, nil, false
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureTrials)
	s.applyTrialsWeeklyReset(st)
	kt := readStrMap(st, "kt")
	if floor > 1 && kt[strconv.Itoa(floor-1)] == nil && kt[strconv.Itoa(floor)] == nil {
		return 0, nil, nil, false
	}
	used := readIntFromMap(st, "n", 0)
	if used >= TrialsMaxAttempts {
		return 0, nil, nil, false
	}
	used++
	weekKey := s.TrialsWeekKey()
	kt[strconv.Itoa(floor)] = weekKey
	sc := readStrMap(st, "sc")
	sc[strconv.Itoa(floor)] = 70
	st["m"] = TrialsMaxAttempts
	st["n"] = used
	st["nf"] = floor
	st["kt"] = kt
	st["sc"] = sc
	st["endAt"] = s.nowFn().UnixMilli() + TrialsTimerMs
	st["life"] = TrialsLivesDefault
	if st["at"] == nil {
		st["at"] = "0|0|0"
	}
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureTrials, st)

	targetMap := trialsFloorMaps[floor]
	s.MoveCharacterMap(ctx, charID, targetMap, 500, 500)
	patch := map[string]interface{}{
		"m":  TrialsMaxAttempts,
		"n":  used,
		"nf": ClampTrialsFloor(floor),
		"ut": st[trialsWeekKeyUT],
		"kt": kt,
		"sc": sc,
	}
	hud := map[string]interface{}{
		"num":  TrialsTimerMs,
		"life": TrialsLivesDefault,
	}
	return targetMap, patch, hud, true
}

func (s *Service) TrialsOut(ctx context.Context, charID int64) {
	if charID <= 0 {
		return
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureTrials)
	delete(st, "endAt")
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureTrials, st)
	s.MoveCharacterMap(ctx, charID, SafeReturnMapID, SafeReturnX, SafeReturnY)
}

func (s *Service) TrialsAwardTake(ctx context.Context, charID int64) (string, bool) {
	if !TrialsOpen() {
		return "", false
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureTrials)
	weekKey := s.TrialsWeekKey()
	if curAt, ok := st["at"].(string); ok && curAt == weekKey {
		return weekKey, false
	}
	kt := readStrMap(st, "kt")
	topFloor := 1
	for f := 5; f >= 1; f-- {
		if kt[strconv.Itoa(f)] != nil {
			topFloor = f
			break
		}
	}
	s.grantPairs(ctx, charID, trialsWeeklyMap[topFloor])
	st["at"] = weekKey
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureTrials, st)
	return weekKey, true
}

func (s *Service) TrialsFirstKillAwardTake(ctx context.Context, charID int64, floor int) (map[string]interface{}, bool) {
	if !TrialsOpen() {
		return nil, false
	}
	if floor < 1 || floor > 5 || charID <= 0 {
		return nil, false
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureTrials)
	kt := readStrMap(st, "kt")
	if kt[strconv.Itoa(floor)] == nil {
		return nil, false
	}
	claimedMap := readStrMap(st, "a")
	fKey := strconv.Itoa(floor)
	if claimedMap[fKey] != nil {
		return nil, false
	}
	s.grantPairs(ctx, charID, trialsFirstKillMap[floor])
	claimedMap[fKey] = 1
	st["a"] = claimedMap
	st["nf"] = floor
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureTrials, st)
	return map[string]interface{}{
		"nf": floor,
		"a":  map[string]interface{}{fKey: 1},
	}, true
}

func (s *Service) TrialsTimerAward(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureTrials)
	endAt := int64(readIntFromMap(st, "endAt", 0))
	if v, ok := st["endAt"].(float64); ok {
		endAt = int64(v)
	} else if v, ok := st["endAt"].(int64); ok {
		endAt = v
	}
	rem := int64(0)
	if endAt > 0 {
		rem = endAt - s.nowFn().UnixMilli()
		if rem < 0 {
			rem = 0
		}
	}
	return map[string]interface{}{
		"num":  float64(rem),
		"life": readIntFromMap(st, "life", TrialsLivesDefault),
	}
}

func (s *Service) InitNineFloorPanel(ctx context.Context, charID int64) map[string]interface{} {
	if charID <= 0 {
		return s.buildNineFloorPayload(0, 0, "")
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureNineFloor)
	today := gametime.DayKey(s.nowFn())
	if savedDay, _ := st["day"].(string); savedDay != today {
		st["day"] = today
		st["claimed"] = 0
		st["digits"] = ""
		s.saveFeatureMap(ctx, charID, domainfeature.FeatureNineFloor, st)
	}
	digits, _ := st["digits"].(string)
	return s.buildNineFloorPayload(
		readIntFromMap(st, "f", 0),
		readIntFromMap(st, "claimed", 0),
		digits,
	)
}

func (s *Service) AttachNineFloorBoss(ctx context.Context, charID int64, floor int) (int, bool) {
	if !NineFloorOpen() {
		return 0, false
	}
	if floor < 1 || floor > NineFloorMax || charID <= 0 || s.charRepo == nil {
		return 0, false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil || char.Level < NineFloorMinLevel {
		return 0, false
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureNineFloor)
	today := gametime.DayKey(s.nowFn())
	if savedDay, _ := st["day"].(string); savedDay != today {
		st["day"] = today
		st["claimed"] = 0
		st["digits"] = ""
	}
	topFloor := readIntFromMap(st, "f", 0)
	if floor > topFloor+1 {
		return topFloor, false
	}
	if floor > topFloor {
		topFloor = floor
	}
	digits, _ := st["digits"].(string)
	fToken := strconv.Itoa(floor)
	if !strings.Contains(digits, fToken) {
		digits += fToken
	}
	st["f"] = topFloor
	st["digits"] = digits
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureNineFloor, st)
	return topFloor, true
}

func (s *Service) GetNineBossAward(ctx context.Context, charID int64, floorID, awardType int) (*domainchar.Character, map[string]interface{}, bool) {
	if !NineFloorOpen() {
		return nil, s.buildNineFloorPayload(0, 0, ""), false
	}
	if charID <= 0 || s.charRepo == nil {
		return nil, s.buildNineFloorPayload(0, 0, ""), false
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, s.buildNineFloorPayload(0, 0, ""), false
	}
	st := s.loadFeatureMap(ctx, charID, domainfeature.FeatureNineFloor)
	today := gametime.DayKey(s.nowFn())
	if savedDay, _ := st["day"].(string); savedDay != today {
		st["day"] = today
		st["claimed"] = 0
		st["digits"] = ""
	}
	topFloor := readIntFromMap(st, "f", 0)
	claimed := readIntFromMap(st, "claimed", 0)
	digits, _ := st["digits"].(string)

	ok := false
	if awardType == 1 && floorID == 10 {
		if claimed < NineFloorDailyMax {
			if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, int64(NineFloorClaimGold)); err == nil {
				_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, 25000)
				_ = s.charRepo.Update(ctx, char)
				claimed++
				if topFloor < 1 {
					topFloor = 1
					digits = "1"
				}
				ok = true
			}
		}
	} else if claimed < NineFloorDailyMax && topFloor > 0 {
		_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, int64(15000*topFloor))
		_ = s.charRepo.Update(ctx, char)
		claimed++
		ok = true
	}

	st["f"] = topFloor
	st["claimed"] = claimed
	st["digits"] = digits
	s.saveFeatureMap(ctx, charID, domainfeature.FeatureNineFloor, st)
	return char, s.buildNineFloorPayload(topFloor, claimed, digits), ok
}

func (s *Service) buildNineFloorPayload(topFloor, claimed int, digits string) map[string]interface{} {
	return map[string]interface{}{
		"f": topFloor,
		"df": map[string]interface{}{
			"1": claimed,
			"2": digits,
			"3": NineFloorDailyMax,
		},
	}
}
