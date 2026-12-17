// WaWa Game (6 RPCs), Anniversary Turntable (3 RPCs), CardAward, LoginAward, and CheckLuckyTime (12 RPCs).
package phase6events

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

var anniAwardList = []int{5262, 5949, 5357, 3837, 5948, 5905, 4786, 5906, 6252, 3755}

var cardAwardTable = map[int]int{
	1: 144000, 2: 90000, 3: 54000, 4: 30000, 5: 18000,
	6: 12000, 7: 7200, 8: 3600, 9: 600,
}

func (s *Service) ensureWaWa(st map[string]interface{}) map[string]interface{} {
	ww := mapFromState(st, "wawa")
	if ww["init"] == nil {
		ww["init"] = true
		ww["v"] = 1
		ww["coin"] = 5
		ww["fr"] = 1
		ww["exp"] = 0
		ww["l"] = map[string]interface{}{}
		for i := 1; i <= 4; i++ {
			ww["d"+itoa(i)] = map[string]interface{}{
				"n":   0,
				"tid": 29,
				"g":   4920 + i,
				"l":   1,
			}
		}
	}
	return ww
}

func (s *Service) BuyWaWaGameCoin(ctx context.Context, charID int64, isPack bool, num int) (*domainchar.Character, int) {
	if num <= 0 {
		num = 1
	}
	if num > 100 {
		num = 100
	}
	addCoins := num
	goldCost := int64(num) * 10
	if isPack {
		addCoins = 10
		goldCost = 90
	}
	char, paid := s.deductGold(ctx, charID, goldCost)
	st := s.loadState(ctx, charID)
	ww := s.ensureWaWa(st)
	coins := intFromMap(ww, "coin", 5)
	if !paid {
		return char, coins
	}
	coins += addCoins
	ww["coin"] = coins
	s.saveState(ctx, charID, st)
	return char, coins
}

func (s *Service) PlayWaWaGame(ctx context.Context, charID int64, targetIdx, playTimes int) map[string]interface{} {
	if targetIdx < 1 || targetIdx > 4 {
		return nil
	}
	if playTimes <= 0 {
		playTimes = 1
	}
	st := s.loadState(ctx, charID)
	ww := s.ensureWaWa(st)
	coins := intFromMap(ww, "coin", 0)
	if coins < playTimes {
		playTimes = coins
	}
	if playTimes <= 0 {
		return nil
	}
	slot := mapFromState(ww, "d"+itoa(targetIdx))
	n := intFromMap(slot, "n", 0)
	if n >= 4 {
		return nil
	}
	oldExp := intFromMap(ww, "exp", 0)
	sc := s.randInt(8) - 3
	expGain := playTimes * 10
	if sc > 0 {
		expGain += sc * 5
		n += playTimes
		if n > 4 {
			n = 4
		}
	}
	coins -= playTimes
	newExp := oldExp + expGain
	slot["n"] = n
	ww["coin"] = coins
	ww["exp"] = newExp
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"exp":      newExp,
		"n":        n,
		"sc":       sc,
		"i":        targetIdx,
		"oExp":     oldExp,
		"coin":     coins,
		"costTime": playTimes,
	}
}

var wawaExchangeCatalog = map[int]int{
	4921: 20,
	4724: 20,
	4725: 30,
	4726: 40,
	4753: 50,
}

func (s *Service) ExchangeWaWaItem(ctx context.Context, charID int64, itemID, _ int) (int, int, map[string]interface{}, int) {
	cost, ok := wawaExchangeCatalog[itemID]
	if !ok {
		st := s.loadState(ctx, charID)
		ww := s.ensureWaWa(st)
		return 0, intFromMap(ww, "exp", 0), nil, 0
	}
	st := s.loadState(ctx, charID)
	ww := s.ensureWaWa(st)
	exp := intFromMap(ww, "exp", 0)
	if exp < cost {
		return 0, exp, nil, 0
	}
	exp -= cost
	ww["exp"] = exp
	used := 1
	if s.eventRepo != nil {
		if u, err := s.eventRepo.IncrementWaWaLimit(ctx, itemID); err == nil {
			used = u
		}
	}
	lMap := mapFromState(ww, "l")
	recIdx := len(lMap)
	recObj := map[string]interface{}{"t": 29, "i": itemID, "tt": 1}
	lMap[itoa(recIdx)] = recObj
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, itemID, 1)
	return used, exp, recObj, recIdx
}

func (s *Service) GetWaWaAward(ctx context.Context, charID int64, itemIdx int, takeItem bool) map[string]interface{} {
	if itemIdx < 1 || itemIdx > 4 {
		return nil
	}
	st := s.loadState(ctx, charID)
	ww := s.ensureWaWa(st)
	slot := mapFromState(ww, "d"+itoa(itemIdx))
	if intFromMap(slot, "l", 0) <= 0 {
		return nil
	}
	slot["l"] = 0
	slot["n"] = 0
	lMap := mapFromState(ww, "l")
	recIdx := len(lMap)
	exp := intFromMap(ww, "exp", 0)
	gid := intFromMap(slot, "g", 4921)
	if takeItem {
		rec := map[string]interface{}{"t": 29, "i": gid, "tt": 1}
		lMap[itoa(recIdx)] = rec
		s.saveState(ctx, charID, st)
		s.grantItem(ctx, charID, gid, 1)
		return map[string]interface{}{
			"t":      true,
			"index":  recIdx,
			"d":      rec,
			"exp":    exp,
			"l":      0,
			"index1": itemIdx,
		}
	}
	exp += 30
	ww["exp"] = exp
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"t":      false,
		"index":  recIdx,
		"exp":    exp,
		"l":      0,
		"index1": itemIdx,
	}
}

func (s *Service) ResetWaWaGameItem(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	char, paid := s.deductGold(ctx, charID, 10)
	st := s.loadState(ctx, charID)
	ww := s.ensureWaWa(st)
	if paid {
		for i := 1; i <= 4; i++ {
			ww["d"+itoa(i)] = map[string]interface{}{"n": 0, "tid": 29, "g": 4920 + i, "l": 1}
		}
		s.saveState(ctx, charID, st)
	}
	return char, ww
}

func (s *Service) GetLimitData(ctx context.Context) map[string]interface{} {
	out := map[string]interface{}{}
	if s.eventRepo == nil {
		return out
	}
	rows, err := s.eventRepo.ListWaWaLimits(ctx)
	if err != nil {
		return out
	}
	for k, v := range rows {
		out[itoa(k)] = v
	}
	return out
}

func (s *Service) ensureAnni(st map[string]interface{}) map[string]interface{} {
	an := mapFromState(st, "anni")
	if an["dayKey"] != s.todayKey() {
		an["dayKey"] = s.todayKey()
		an["i"] = 3
		an["f"] = map[string]interface{}{}
	}
	return an
}

func (s *Service) InitAnniTablePanelData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	an := s.ensureAnni(st)
	s.saveState(ctx, charID, st)
	hl := []interface{}{}
	if s.eventRepo != nil {
		if rows, err := s.eventRepo.ListEventBroadcasts(ctx, "anni", 10); err == nil {
			for _, r := range rows {
				hl = append(hl, map[string]interface{}{"c": r.CharName, "i": r.II})
			}
		}
	}
	return map[string]interface{}{
		"f":  mapFromState(an, "f"),
		"hl": hl,
		"i":  intFromMap(an, "i", 3),
	}
}

func (s *Service) PlayAnniTurnTable(ctx context.Context, charID int64) int {
	st := s.loadState(ctx, charID)
	an := s.ensureAnni(st)
	chances := intFromMap(an, "i", 3)
	if chances <= 0 {
		return 0
	}
	pickIdx := s.randInt(len(anniAwardList))
	awardID := anniAwardList[pickIdx]
	fMap := mapFromState(an, "f")
	fMap[itoa(pickIdx)] = true
	an["i"] = chances - 1
	an["pendingAward"] = awardID
	s.saveState(ctx, charID, st)
	return awardID
}

func (s *Service) GetAnniTurnTableAward(ctx context.Context, charID int64, _ int) map[string]interface{} {
	st := s.loadState(ctx, charID)
	an := s.ensureAnni(st)
	awardID := intFromMap(an, "pendingAward", 0)
	if awardID <= 0 {
		return s.InitAnniTablePanelData(ctx, charID)
	}
	an["pendingAward"] = 0
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, awardID, 1)
	if s.eventRepo != nil && charID > 0 {
		charName := ""
		if c := s.loadChar(ctx, charID); c != nil {
			charName = c.Name
		}
		_, _ = s.eventRepo.AddEventBroadcast(ctx, "anni", charID, charName, 29, awardID, 1, 1, 0, 0)
	}
	return s.InitAnniTablePanelData(ctx, charID)
}

func (s *Service) GetCardAward(ctx context.Context, charID int64) (*domainchar.Character, bool) {
	st := s.loadState(ctx, charID)
	if stringFromMap(st, "cardAwardDay") == s.todayKey() {
		return nil, false
	}
	st["cardAwardDay"] = s.todayKey()
	s.saveState(ctx, charID, st)
	c := s.loadChar(ctx, charID)
	level := 60
	if c != nil && c.Level > 60 {
		level = c.Level
	}
	base := cardAwardTable[4]
	money := int64(float64(base) * (1.0 + 0.0125*float64(level-60)) / 2.0)
	updated := s.grantRewards(ctx, charID, money, money/2, 0, 0)
	return updated, true
}

func (s *Service) GetLoginAward(ctx context.Context, charID int64) (*domainchar.Character, bool) {
	st := s.loadState(ctx, charID)
	if stringFromMap(st, "loginAwardDay") == s.todayKey() {
		return nil, false
	}
	st["loginAwardDay"] = s.todayKey()
	s.saveState(ctx, charID, st)
	c := s.grantRewards(ctx, charID, 30000, 50000, domainchar.CurrencyGenericPoint, 10)
	return c, true
}

func (s *Service) CheckLuckyTime(_ context.Context, _ int) map[string]interface{} {
	return map[string]interface{}{"lastTime": 3600}
}
