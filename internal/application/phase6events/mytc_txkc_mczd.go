// MYTC (3 RPCs), TXKC (7 RPCs), and MCZD (5 RPCs) logic using data_tbl_mytc_* static tables.
package phase6events

import (
	"context"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"
)

func (s *Service) ensureMYTC(st map[string]interface{}) map[string]interface{} {
	my := mapFromState(st, "mytc")
	if my["tc"] == nil {
		my["tc"] = map[string]interface{}{}
	}
	if my["ymd"] != s.todayKey() {
		my["ymd"] = s.todayKey()
		my["lt"] = 0
		my["lt2"] = 0
		my["lt3"] = 0
		my["lt4"] = 0
	}
	return my
}

func (s *Service) mytcPayload(my map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"tc":  mapFromState(my, "tc"),
		"lt":  intFromMap(my, "lt", 0),
		"lt2": intFromMap(my, "lt2", 0),
		"lt3": intFromMap(my, "lt3", 0),
		"lt4": intFromMap(my, "lt4", 0),
		"ymd": stringFromMap(my, "ymd"),
	}
}

func (s *Service) GetMYTCDataView(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	my := s.ensureMYTC(st)
	return s.mytcPayload(my)
}

func (s *Service) findMytcSuit(tid int) *models.MytcSuitTemplate {
	if s.gameData == nil || tid <= 0 {
		return nil
	}
	for _, suit := range s.gameData.ListMytcSuits() {
		if suit != nil && int(suit.ID) == tid {
			return suit
		}
	}
	return nil
}

func (s *Service) findMytcUpgradeCost(tid, targetLev int) (int, bool) {
	if s.gameData == nil {
		return 0, true
	}
	details := s.gameData.ListMytcDetails()
	if len(details) == 0 {
		return 0, true
	}
	for _, d := range details {
		if d != nil && int(d.Tid) == tid && int(d.Lev) == targetLev {
			if d.Cost < 0 {
				return 0, true
			}
			return int(d.Cost), true
		}
	}
	return 0, false
}

func (s *Service) ActiveMYTCItem(ctx context.Context, charID int64, tid int) (*domainchar.Character, map[string]interface{}, bool) {
	st := s.loadState(ctx, charID)
	my := s.ensureMYTC(st)
	if tid <= 0 {
		return nil, s.mytcPayload(my), false
	}
	tc := mapFromState(my, "tc")
	if intFromMap(tc, itoa(tid), 0) > 0 {
		return nil, s.mytcPayload(my), false
	}
	var suit *models.MytcSuitTemplate
	if s.gameData != nil {
		suits := s.gameData.ListMytcSuits()
		if len(suits) > 0 {
			suit = s.findMytcSuit(tid)
			if suit == nil {
				return nil, s.mytcPayload(my), false
			}
		}
	}
	if s.itemConsumer != nil && suit != nil {
		for _, eqTID := range []int{int(suit.M1), int(suit.M2), int(suit.M3)} {
			if eqTID > 0 && !s.itemConsumer.HasPermanentEquip(ctx, charID, eqTID) {
				return nil, s.mytcPayload(my), false
			}
		}
	}
	char, paid := s.deductGold(ctx, charID, 599)
	if !paid {
		return char, s.mytcPayload(my), false
	}
	tc[itoa(tid)] = 1
	s.saveState(ctx, charID, st)
	return char, s.mytcPayload(my), true
}

func (s *Service) BuyMYYanLiao(ctx context.Context, charID int64, tab int) (*domainchar.Character, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	my := s.ensureMYTC(st)
	ltKey := "lt"
	capLimit := 3
	goldCost := int64(888)
	qty := 10
	switch tab {
	case 1:
		ltKey = "lt"
		goldCost = 1299
		qty = 255
	case 2:
		ltKey = "lt2"
	case 3:
		ltKey = "lt3"
		capLimit = 1
		goldCost = 1688
	case 4:
		ltKey = "lt4"
	}
	used := intFromMap(my, ltKey, 0)
	if used >= capLimit {
		return nil, s.mytcPayload(my)
	}
	char, paid := s.deductGold(ctx, charID, goldCost)
	if !paid {
		return char, s.mytcPayload(my)
	}
	my[ltKey] = used + 1
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 6874, qty)
	return char, s.mytcPayload(my)
}

func (s *Service) UpdateMYTCItem(ctx context.Context, charID int64, tid int) (map[string]interface{}, bool) {
	st := s.loadState(ctx, charID)
	my := s.ensureMYTC(st)
	if tid <= 0 {
		return s.mytcPayload(my), false
	}
	tc := mapFromState(my, "tc")
	cur := intFromMap(tc, itoa(tid), 0)
	if cur < 1 || cur >= 10 {
		return s.mytcPayload(my), false
	}
	cost, found := s.findMytcUpgradeCost(tid, cur+1)
	if !found {
		return s.mytcPayload(my), false
	}
	if cost > 0 && (s.itemConsumer == nil || !s.itemConsumer.ConsumeItemByTemplate(ctx, charID, 6874, cost)) {
		return s.mytcPayload(my), false
	}
	tc[itoa(tid)] = cur + 1
	s.saveState(ctx, charID, st)
	return s.mytcPayload(my), true
}

func (s *Service) GetTXKCData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	hadTX := st["txkc"] != nil
	tx := s.ensureTXKC(st)
	if !hadTX {
		s.saveState(ctx, charID, st)
	}
	return s.txkcPayload(tx)
}

func (s *Service) ensureTXKC(st map[string]interface{}) map[string]interface{} {
	tx := mapFromState(st, "txkc")
	if tx["init"] == nil {
		tx["init"] = true
		tx["v"] = 1
		tx["exp"] = 0
		tx["lev"] = 1
		tx["awd1"] = 0
		tx["awd2"] = 0
		tx["p"] = 0
		tx["dd"] = map[string]interface{}{"1": "true", "2": "true"}
		tx["spIndex"] = "1"
		tx["wd"] = map[string]interface{}{"1": "true"}
	}
	return tx
}

func (s *Service) txkcPayload(tx map[string]interface{}) map[string]interface{} {
	now := gametime.InICT(s.nowFn())
	return map[string]interface{}{
		"start": gametime.DayKey(now.AddDate(0, 0, -1)),
		"end":   gametime.DayKey(now.AddDate(0, 0, 30)),
		"days":  30,
		"flag": map[string]interface{}{
			"v":       intFromMap(tx, "v", 1),
			"exp":     intFromMap(tx, "exp", 0),
			"lev":     intFromMap(tx, "lev", 1),
			"awd1":    intFromMap(tx, "awd1", 0),
			"awd2":    intFromMap(tx, "awd2", 0),
			"p":       intFromMap(tx, "p", 0),
			"dd":      tx["dd"],
			"spIndex": stringFromMap(tx, "spIndex"),
			"wd":      tx["wd"],
		},
	}
}

func applyTXKCExp(tx map[string]interface{}, gain int) {
	exp := intFromMap(tx, "exp", 0) + gain
	lev := intFromMap(tx, "lev", 1)
	for exp >= 500 && lev < 70 {
		exp -= 500
		lev++
	}
	tx["exp"] = exp
	tx["lev"] = lev
}

func (s *Service) BuyTXKCEXP(ctx context.Context, charID int64, expAmount int) (*domainchar.Character, map[string]interface{}) {
	if expAmount <= 0 {
		expAmount = 500
	}
	units := int64((expAmount + 499) / 500)
	char, paid := s.deductGold(ctx, charID, units*300)
	st := s.loadState(ctx, charID)
	tx := s.ensureTXKC(st)
	if paid {
		applyTXKCExp(tx, int(units)*500)
		s.saveState(ctx, charID, st)
	}
	return char, s.txkcPayload(tx)
}

func (s *Service) OpenTXKCAdvanceCourse(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	char, paid := s.deductGold(ctx, charID, 680)
	st := s.loadState(ctx, charID)
	tx := s.ensureTXKC(st)
	if paid {
		tx["p"] = 1
		s.saveState(ctx, charID, st)
	}
	return char, s.txkcPayload(tx)
}

func (s *Service) OpenTXKCShop(_ context.Context, _ int64) bool {
	return true
}

func (s *Service) TakeTXKCAdvanAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	tx := s.ensureTXKC(st)
	if intFromMap(tx, "p", 0) != 1 {
		return nil, s.txkcPayload(tx)
	}
	lev := intFromMap(tx, "lev", 1)
	awd2 := intFromMap(tx, "awd2", 0)
	var char *domainchar.Character
	if lev > awd2 {
		tx["awd2"] = lev
		s.saveState(ctx, charID, st)
		s.grantItem(ctx, charID, 4753, lev-awd2)
		char = s.grantRewards(ctx, charID, int64(lev-awd2)*10000, 0, domainchar.CurrencyShowTime2, (lev-awd2)*20)
	}
	return char, s.txkcPayload(tx)
}

func (s *Service) TakeTXKCFreeAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	tx := s.ensureTXKC(st)
	lev := intFromMap(tx, "lev", 1)
	awd1 := intFromMap(tx, "awd1", 0)
	var char *domainchar.Character
	if lev > awd1 {
		tx["awd1"] = lev
		s.saveState(ctx, charID, st)
		s.grantItem(ctx, charID, 4724, lev-awd1)
		char = s.grantRewards(ctx, charID, int64(lev-awd1)*5000, 0, domainchar.CurrencyShowTime2, (lev-awd1)*10)
	}
	return char, s.txkcPayload(tx)
}

func (s *Service) TakeTXKCDailyQuest(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	tx := s.ensureTXKC(st)
	tx["dd"] = map[string]interface{}{"1": "true", "2": "true"}
	tx["spIndex"] = "1"
	s.saveState(ctx, charID, st)
	return s.txkcPayload(tx)
}

func (s *Service) TXKCGetProgressEXP(ctx context.Context, charID int64, qType, qID int) map[string]interface{} {
	st := s.loadState(ctx, charID)
	tx := s.ensureTXKC(st)
	key := "dd"
	gain := 120
	if qType == 2 {
		key = "wd"
		gain = 280
	}
	qm := mapFromState(tx, key)
	if qm[itoa(qID)] != "exped" {
		qm[itoa(qID)] = "exped"
		applyTXKCExp(tx, gain)
		s.saveState(ctx, charID, st)
	}
	return s.txkcPayload(tx)
}

func (s *Service) ensureMCZD(st map[string]interface{}, charID int64) map[string]interface{} {
	mz := mapFromState(st, "mczd")
	if mz["conf1"] == nil {
		conf1 := map[string]interface{}{}
		for pos := 5; pos <= 9; pos++ {
			conf1[itoa(pos)] = map[string]interface{}{
				"pid":     0,
				"pos":     pos,
				"cmdList": []interface{}{},
			}
		}
		mz["cid"] = charID
		mz["conf1"] = conf1
		mz["purchases"] = 0
		mz["myregion"] = 0
		mz["type"] = 1
		mz["allpnt"] = 0
		mz["alltimes"] = 5
		mz["totaltimes"] = 0
	}
	today := s.todayKey()
	if stringFromMap(mz, "dayKey") != today {
		mz["dayKey"] = today
		mz["todaypnt"] = 0
		mz["mytimes"] = 5
		mz["purchases"] = 0
	}
	return mz
}

func (s *Service) GetMCZDData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	had := st["mczd"] != nil
	mz := s.ensureMCZD(st, charID)
	if !had {
		s.saveState(ctx, charID, st)
	}
	now := gametime.InICT(s.nowFn())
	return map[string]interface{}{
		"start":         now.Format("2006-01-02 15:04:05"),
		"end":           now.Add(7 * 24 * time.Hour).Format("2006-01-02 15:04:05"),
		"mczdTodayRank": map[string]interface{}{},
		"mczdAllRank":   map[string]interface{}{},
		"todayMyRank":   -1,
		"allMyRank":     -1,
		"flag": map[string]interface{}{
			"myregion":        intFromMap(mz, "myregion", 0),
			"type":            intFromMap(mz, "type", 1),
			"todaypnt":        intFromMap(mz, "todaypnt", 0),
			"allpnt":          intFromMap(mz, "allpnt", 0),
			"mytimes":         intFromMap(mz, "mytimes", 5),
			"alltimes":        intFromMap(mz, "alltimes", 5),
			"myPurchaseTimes": intFromMap(mz, "purchases", 0),
			"totaltimes":      intFromMap(mz, "totaltimes", 0),
		},
	}
}

func (s *Service) GetMCZDConf(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	mz := s.ensureMCZD(st, charID)
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"cid":   charID,
		"conf1": mz["conf1"],
	}
}

func (s *Service) UpdateMCZDConf(ctx context.Context, charID int64, conf map[string]interface{}) map[string]interface{} {
	st := s.loadState(ctx, charID)
	mz := s.ensureMCZD(st, charID)
	if conf != nil {
		mz["conf1"] = conf
		s.saveState(ctx, charID, st)
	}
	return map[string]interface{}{"f": true}
}

func (s *Service) StartFightMCZD(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	mz := s.ensureMCZD(st, charID)
	roundNo := intFromMap(mz, "roundNo", 0) + 1
	mz["roundNo"] = roundNo
	if curTimes := intFromMap(mz, "mytimes", 5); curTimes > 0 {
		mz["mytimes"] = curTimes - 1
	}
	charLevel := 50
	if ch := s.loadChar(ctx, charID); ch != nil && ch.Level > 0 {
		charLevel = ch.Level
	}
	list := map[string]interface{}{}
	wins := 0
	for pos := 5; pos <= 9; pos++ {
		bid := "mczd-" + itoa(int(charID)) + "-" + itoa(roundNo) + "-" + itoa(pos)
		won := simulateMCZDRound(bid, charID, pos, charLevel)
		resCode := 2
		if won {
			resCode = 1
			wins++
		}
		list[itoa(pos)] = map[string]interface{}{
			"result": resCode,
			"bid":    bid,
		}
	}
	ptsGain := wins * 4
	if ptsGain <= 0 {
		ptsGain = 2
	}
	mz["todaypnt"] = intFromMap(mz, "todaypnt", 0) + ptsGain
	mz["allpnt"] = intFromMap(mz, "allpnt", 0) + ptsGain
	mz["totaltimes"] = intFromMap(mz, "totaltimes", 0) + 1
	s.saveState(ctx, charID, st)
	c := s.grantRewards(ctx, charID, int64(wins)*5000, int64(wins)*4000, 0, 0)
	charName := ""
	if c != nil {
		charName = c.Name
	}
	isWin := 0
	if wins >= 3 {
		isWin = 1
	}
	return c, map[string]interface{}{"r": 0}, map[string]interface{}{
		"cid":   charID,
		"cpt":   charName,
		"gname": "",
		"iswin": isWin,
		"list":  list,
	}
}

func (s *Service) ReplayMCZDFight(_ context.Context, bid string) bool {
	_, _, ok := s.GetMCZDReplay(bid)
	return ok
}

func (s *Service) MCZDAddMoreTime(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	char, paid := s.deductGold(ctx, charID, 50)
	st := s.loadState(ctx, charID)
	mz := s.ensureMCZD(st, charID)
	purchases := intFromMap(mz, "purchases", 0)
	if paid {
		purchases++
		mz["purchases"] = purchases
		mz["mytimes"] = intFromMap(mz, "mytimes", 0) + 5
		s.saveState(ctx, charID, st)
	}
	return char, map[string]interface{}{
		"cid":             charID,
		"myPurchaseTimes": purchases,
	}
}
