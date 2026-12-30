// SmallGame (4 RPCs), HorseRace (4 RPCs), and Monopoly (3 RPCs) mini-game logic.
package minigame

import (
	"context"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
)

type smallGameCfg struct {
	initTimes int
	maxTimes  int
	buyGold   int64
}

var smallGameCatalog = map[string]smallGameCfg{
	"hideAndSeek": {initTimes: 3, maxTimes: 8, buyGold: 5},
	"TwoSame":     {initTimes: 3, maxTimes: 8, buyGold: 5},
	"magicPower":  {initTimes: 3, maxTimes: 8, buyGold: 7},
	"speed":       {initTimes: 1, maxTimes: 3, buyGold: 10},
}

func (s *Service) ensureSmallGame(st map[string]interface{}, key string) map[string]interface{} {
	cfg, ok := smallGameCatalog[key]
	if !ok {
		cfg = smallGameCfg{initTimes: 3, maxTimes: 8, buyGold: 5}
	}
	sgRoot := mapFromState(st, "smallgame")
	entry, exists := sgRoot[key].(map[string]interface{})
	if !exists || entry == nil {
		entry = map[string]interface{}{
			"playTimes":      0,
			"playTotalTimes": cfg.initTimes,
			"winTimes":       0,
			"lostTimes":      0,
			"awardFlag":      0,
		}
		sgRoot[key] = entry
	}
	return entry
}

func (s *Service) AddSmallGameTime(ctx context.Context, charID int64, gameKey string) (*domainchar.Character, bool) {
	cfg, ok := smallGameCatalog[gameKey]
	if !ok {
		return nil, false
	}
	st := s.loadDayState(ctx, charID)
	entry := s.ensureSmallGame(st, gameKey)
	total := intFromMap(entry, "playTotalTimes", cfg.initTimes)
	if total >= cfg.maxTimes {
		return nil, false
	}
	entry["playTotalTimes"] = total + 1
	return s.spend(ctx, charID, cfg.buyGold, st)
}

func (s *Service) SaveSmallGame(ctx context.Context, charID int64, gameKey string, win bool) map[string]interface{} {
	cfg, ok := smallGameCatalog[gameKey]
	if !ok {
		return map[string]interface{}{"state": false, "flag": false}
	}
	st := s.loadDayState(ctx, charID)
	entry := s.ensureSmallGame(st, gameKey)
	playTimes := intFromMap(entry, "playTimes", 0)
	playTotal := intFromMap(entry, "playTotalTimes", cfg.initTimes)
	if playTimes >= playTotal {
		return map[string]interface{}{"state": false, "flag": false}
	}
	entry["playTimes"] = playTimes + 1
	if win {
		entry["winTimes"] = intFromMap(entry, "winTimes", 0) + 1
	} else {
		entry["lostTimes"] = intFromMap(entry, "lostTimes", 0) + 1
	}
	entry["awardFlag"] = 0
	s.saveState(ctx, charID, st)
	return map[string]interface{}{"state": true, "flag": win}
}

func (s *Service) GetSmallGameAward(ctx context.Context, charID int64, gameKey string) (*domainchar.Character, bool) {
	if _, ok := smallGameCatalog[gameKey]; !ok {
		return nil, false
	}
	st := s.loadDayState(ctx, charID)
	entry := s.ensureSmallGame(st, gameKey)
	if intFromMap(entry, "awardFlag", 0) == 1 {
		return nil, false
	}
	wins := int64(intFromMap(entry, "winTimes", 0))
	losses := int64(intFromMap(entry, "lostTimes", 0))
	rewardedWins := int64(intFromMap(entry, "rewardedWins", 0))
	rewardedLosses := int64(intFromMap(entry, "rewardedLosses", 0))
	deltaWins := wins - rewardedWins
	deltaLosses := losses - rewardedLosses
	if deltaWins <= 0 && deltaLosses <= 0 {
		return nil, false
	}
	if deltaWins < 0 {
		deltaWins = 0
	}
	if deltaLosses < 0 {
		deltaLosses = 0
	}
	entry["rewardedWins"] = int(wins)
	entry["rewardedLosses"] = int(losses)
	entry["awardFlag"] = 1
	return s.payout(ctx, charID, st, prize{
		money:    deltaWins*12000 + deltaLosses*4000,
		exp:      deltaWins*8000 + deltaLosses*2500,
		currency: domainchar.CurrencySummerGame,
		amount:   int(deltaWins)*10 + int(deltaLosses)*3,
	})
}

func (s *Service) GetSmallGameStepAward(ctx context.Context, charID int64, stepType string, myStep, _ int) (*domainchar.Character, map[string]interface{}) {
	if myStep < 0 || myStep > 49 {
		return nil, map[string]interface{}{"flag": false}
	}
	st := s.loadDayState(ctx, charID)
	claimedSteps := mapFromState(st, "smallgameStepClaimed")
	stepKey := stepType + "_" + itoaInt(myStep)
	if boolFromMap(claimedSteps, stepKey, false) {
		return nil, map[string]interface{}{"flag": false}
	}
	claimedSteps[stepKey] = true
	won, res := prize{}, map[string]interface{}{"flag": true}
	var gifts []rewards.Gift
	switch stepType {
	case "money":
		val := 5000 + (myStep * 200)
		won.money, res["val"] = int64(val), val
	case "exp":
		val := 6000 + (myStep * 250)
		won.exp, res["val"] = int64(val), val
	case "goods":
		itemID := 3876 + (myStep % 6)
		gifts = append(gifts, rewards.Gift{TemplateID: itemID, Qty: 1})
		res["type"], res["item"] = 29, itemID
	}
	c, ok := s.payout(ctx, charID, st, won, gifts...)
	if !ok {
		return nil, map[string]interface{}{"flag": false}
	}
	return c, res
}

func (s *Service) ensureHorseRace(st map[string]interface{}) map[string]interface{} {
	hr := mapFromState(st, "horserace")
	if intFromMap(hr, "state", 0) == 0 {
		hr["state"] = 1
		hr["line"] = 2
		hr["index"] = 0
		hr["speed"] = 2
		hr["score"] = 0
		hr["step"] = 0
		hr["eats"] = map[string]interface{}{}
		hr["claimed"] = false
	}
	return hr
}

func (s *Service) HorseCrash(ctx context.Context, charID int64) bool {
	st := s.loadDayState(ctx, charID)
	hr := s.ensureHorseRace(st)
	idx := intFromMap(hr, "index", 0) + 10
	if idx >= 102 {
		idx = 102
		hr["state"] = 2
	}
	hr["index"] = idx
	hr["score"] = intFromMap(hr, "score", 0) + 25
	s.saveState(ctx, charID, st)
	return true
}

func (s *Service) HorseRaceGo(ctx context.Context, charID int64, actions []int) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	hr := s.ensureHorseRace(st)
	if len(actions) == 0 {
		actions = []int{3, 5}
	}
	line := intFromMap(hr, "line", 2)
	speed := intFromMap(hr, "speed", 2)
	idx := intFromMap(hr, "index", 0)
	score := intFromMap(hr, "score", 0)
	eats := mapFromState(hr, "eats")
	steps := make([]interface{}, 0, len(actions))

	for _, act := range actions {
		line1 := line
		speed1 := speed
		moveNum := speed
		radish := false
		stone := false
		pit := false
		switch act {
		case 1:
			if line > 1 {
				line--
			}
		case 2:
			if line < 3 {
				line++
			}
		case 3:
			if speed < 5 {
				speed++
			}
			moveNum = speed
		case 4:
			if speed > 1 {
				speed--
			}
			moveNum = speed
		case 5:
			moveNum = speed + 2
			radish = true
		case 6:
			moveNum = 5
			radish = true
		}
		if (idx+moveNum)%13 == 0 {
			stone = true
			if speed > 1 {
				speed--
			}
		} else if (idx+moveNum)%11 == 0 {
			pit = true
		} else if (idx+moveNum)%5 == 0 {
			radish = true
			score += 30
			lineKey := string(rune('0' + line))
			row := mapFromState(eats, lineKey)
			row[itoaInt(idx+moveNum)] = true
		}
		idx += moveNum
		score += moveNum * 5
		if idx >= 102 {
			idx = 102
			hr["state"] = 2
		}
		steps = append(steps, map[string]interface{}{
			"type":      act,
			"num":       moveNum,
			"line1":     line1,
			"line2":     line,
			"line":      line,
			"speed1":    speed1,
			"speed2":    speed,
			"mc_stone":  stone,
			"mc_pit":    pit,
			"mc_radish": radish,
		})
	}
	hr["line"] = line
	hr["speed"] = speed
	hr["index"] = idx
	hr["score"] = score
	hr["step"] = intFromMap(hr, "step", 0) + len(steps)
	s.saveState(ctx, charID, st)
	s.upsertRank(ctx, "horserace", charID, score)
	return map[string]interface{}{
		"flag":  true,
		"state": intFromMap(hr, "state", 1),
		"score": score,
		"eats":  eats,
		"steps": steps,
	}
}

func (s *Service) HorseRaceGetAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	hr := s.ensureHorseRace(st)
	score := intFromMap(hr, "score", 0)
	if boolFromMap(hr, "claimed", false) {
		return nil, map[string]interface{}{"flag": true, "score": score}
	}
	hr["state"] = 2
	hr["claimed"] = true
	earned := score
	if score <= 0 {
		score = 50
	}
	c, ok := s.payout(ctx, charID, st, prize{int64(score) * 200, int64(score) * 100, domainchar.CurrencySummerGame, score / 10})
	if !ok {
		return nil, map[string]interface{}{"flag": false, "score": earned}
	}
	return c, map[string]interface{}{"flag": true, "score": score}
}

func (s *Service) HorseRaceGetRankAward(ctx context.Context, charID int64) (*domainchar.Character, bool) {
	return s.claimRankAward(ctx, "horserace", charID, 15000, 10000, domainchar.CurrencySummerGame)
}

func (s *Service) ensureMonopoly(st map[string]interface{}) map[string]interface{} {
	mp := mapFromState(st, "monopoly")
	if mp["initialized"] == nil {
		mp["initialized"] = true
		mp["itemNum"] = 10
		mp["index"] = 0
		mp["score"] = 0
		mp["record"] = []interface{}{}
	}
	return mp
}

func (s *Service) MonopolyGo(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	mp := s.ensureMonopoly(st)
	itemNum := intFromMap(mp, "itemNum", 10)
	if itemNum <= 0 {
		return map[string]interface{}{"flag": false, "num": 0, "itemNum": 0}
	}
	roll := s.randInt(6) + 1
	prevIdx := intFromMap(mp, "index", 0)
	idx := (prevIdx + roll) % 18
	itemNum--
	mp["itemNum"] = itemNum
	mp["index"] = idx
	mp["pendingRoll"] = true
	if prevIdx+roll >= 18 {
		mp["pendingStartAward"] = true
	}
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"flag":    true,
		"num":     roll,
		"itemNum": itemNum,
	}
}

func (s *Service) MonopolyBoxAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	mp := s.ensureMonopoly(st)
	nothing := map[string]interface{}{
		"score":   intFromMap(mp, "score", 0),
		"isStart": false,
		"item":    0,
		"go":      0,
		"record":  mp["record"],
	}
	if !boolFromMap(mp, "pendingRoll", false) {
		return nil, nothing
	}
	idx := intFromMap(mp, "index", 0)
	scoreAdd := 20 + (idx%6)*5
	score := intFromMap(mp, "score", 0) + scoreAdd
	mp["score"] = score
	goSteps := 0
	recType := 1
	recData := scoreAdd
	var gifts []rewards.Gift
	if idx%5 == 3 {
		recType = 3
		goSteps = 2
		recData = goSteps
		mp["index"] = (idx + goSteps) % 18
	} else if idx%4 == 2 && s.items != nil && charID > 0 {
		recType = 2
		recData = 3876
		gifts = append(gifts, rewards.Gift{TemplateID: 3876, Qty: 1})
	}
	entry := map[string]interface{}{
		"type": recType,
		"data": recData,
		"num":  1,
		"q":    1,
	}
	var rec []interface{}
	if existing, ok := mp["record"].([]interface{}); ok {
		rec = append(existing, entry)
	} else {
		rec = []interface{}{entry}
	}
	if len(rec) > 15 {
		rec = rec[len(rec)-15:]
	}
	mp["record"] = rec
	mp["pendingRoll"] = false
	c, ok := s.payout(ctx, charID, st, prize{int64(scoreAdd) * 150, int64(scoreAdd) * 100, domainchar.CurrencySummerGame, scoreAdd / 5}, gifts...)
	if !ok {
		return nil, nothing
	}
	s.upsertRank(ctx, "monopoly", charID, score)
	return c, map[string]interface{}{
		"score":   score,
		"isStart": idx == 0,
		"item":    recData,
		"go":      goSteps,
		"record":  rec,
	}
}

func (s *Service) MonopolyStartAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	mp := s.ensureMonopoly(st)
	if !boolFromMap(mp, "pendingStartAward", false) {
		return nil, map[string]interface{}{
			"itemNum": intFromMap(mp, "itemNum", 10),
			"record":  mp["record"],
		}
	}
	mp["pendingStartAward"] = false
	score := intFromMap(mp, "score", 0) + 50
	mp["score"] = score
	c, ok := s.payout(ctx, charID, st, prize{20000, 10000, domainchar.CurrencySummerGame, 15})
	if ok {
		s.upsertRank(ctx, "monopoly", charID, score)
	}
	return c, map[string]interface{}{
		"itemNum": intFromMap(mp, "itemNum", 10),
		"record":  mp["record"],
	}
}

func itoaInt(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
