// MYTC (3 RPCs) and TXKC (7 RPCs) logic using data_tbl_mytc_* static tables.
package phase6events

import (
	"context"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const mytcPaintItem = 6874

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
	o := s.open(ctx, charID)
	my := s.ensureMYTC(o.state)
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
	if !o.pay(599) {
		return o.char, s.mytcPayload(my), false
	}
	tc[itoa(tid)] = 1
	done := o.commit()
	return o.char, s.mytcPayload(s.ensureMYTC(o.state)), done
}

func (s *Service) BuyMYYanLiao(ctx context.Context, charID int64, tab int) (*domainchar.Character, map[string]interface{}) {
	o := s.open(ctx, charID)
	my := s.ensureMYTC(o.state)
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
	if o.pay(goldCost) {
		my[ltKey] = used + 1
		o.give(mytcPaintItem, qty)
		o.commit()
	}
	return o.char, s.mytcPayload(s.ensureMYTC(o.state))
}

func (s *Service) UpdateMYTCItem(ctx context.Context, charID int64, tid int) (map[string]interface{}, bool) {
	o := s.open(ctx, charID)
	my := s.ensureMYTC(o.state)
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
	if cost > 0 && (s.itemConsumer == nil || !s.itemConsumer.ConsumeItemByTemplate(ctx, charID, mytcPaintItem, cost)) {
		return s.mytcPayload(my), false
	}
	tc[itoa(tid)] = cur + 1
	done := o.commit()
	if !done {
		if err := rewards.Give(ctx, s.items, charID, rewards.Gift{TemplateID: mytcPaintItem, Qty: cost}); err != nil {
			s.logger.Error("costume paint not returned", zap.Int64("char_id", charID), zap.Int("qty", cost), zap.Error(err))
		}
	}
	return s.mytcPayload(s.ensureMYTC(o.state)), done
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
	o := s.open(ctx, charID)
	if o.pay(units * 300) {
		applyTXKCExp(s.ensureTXKC(o.state), int(units)*500)
		o.commit()
	}
	return o.char, s.txkcPayload(s.ensureTXKC(o.state))
}

func (s *Service) OpenTXKCAdvanceCourse(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	o := s.open(ctx, charID)
	if o.pay(680) {
		s.ensureTXKC(o.state)["p"] = 1
		o.commit()
	}
	return o.char, s.txkcPayload(s.ensureTXKC(o.state))
}

func (s *Service) OpenTXKCShop(_ context.Context, _ int64) bool {
	return true
}

func (s *Service) TakeTXKCAdvanAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	o := s.open(ctx, charID)
	if intFromMap(s.ensureTXKC(o.state), "p", 0) == 1 {
		s.takeTXKCLevels(o, "awd2", 4753, 10000, 20)
	}
	return o.char, s.txkcPayload(s.ensureTXKC(o.state))
}

func (s *Service) takeTXKCLevels(o *order, mark string, itemID int, silver int64, points int) {
	tx := s.ensureTXKC(o.state)
	lev := intFromMap(tx, "lev", 1)
	levels := lev - intFromMap(tx, mark, 0)
	if levels <= 0 {
		return
	}
	tx[mark] = lev
	o.give(itemID, levels)
	o.earn(int64(levels)*silver, 0, domainchar.CurrencyShowTime2, levels*points)
	o.commit()
}

func (s *Service) TakeTXKCFreeAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	o := s.open(ctx, charID)
	s.takeTXKCLevels(o, "awd1", 4724, 5000, 10)
	return o.char, s.txkcPayload(s.ensureTXKC(o.state))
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
