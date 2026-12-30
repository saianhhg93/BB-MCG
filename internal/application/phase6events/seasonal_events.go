// Seasonal, Welfare, Consume, Feast, Return, RedEnvelope, PPCHES, DragonBall, and CardPlayTime logic (16 RPCs).
package phase6events

import (
	"context"
	"sort"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

var consumeStageThresholds = [6]int{100, 500, 1000, 2000, 5000, 10000}

func (s *Service) TakeConsumeAward(ctx context.Context, charID int64) (*domainchar.Character, int) {
	o := s.open(ctx, charID)
	st := o.state
	if boolFromMap(st, "consumeAwardTaken", false) {
		return nil, 5
	}
	total := intFromMap(mapFromState(st, "consume"), "total", 0)
	if total < 100 {
		return nil, 3
	}
	st["consumeAwardTaken"] = true
	o.give(4724, 1)
	o.earn(20000, 20000, domainchar.CurrencyAnniConsume, 20)
	if !o.commit() {
		return o.char, 4
	}
	return o.char, 1
}

func (s *Service) TakeStageConsumeAward(ctx context.Context, charID int64, stageIdx int) (*domainchar.Character, int) {
	if stageIdx < 0 || stageIdx >= len(consumeStageThresholds) {
		return nil, 4
	}
	o := s.open(ctx, charID)
	st := o.state
	taken := mapFromState(st, "consumeStages")
	if boolFromMap(taken, itoa(stageIdx), false) {
		return nil, 5
	}
	total := intFromMap(mapFromState(st, "consume"), "total", 0)
	if total < consumeStageThresholds[stageIdx] {
		return nil, 3
	}
	taken[itoa(stageIdx)] = true
	o.give(4724+stageIdx, 1)
	o.earn(int64(stageIdx+1)*10000, int64(stageIdx+1)*10000, domainchar.CurrencyAnniConsume, (stageIdx+1)*10)
	if !o.commit() {
		return o.char, 4
	}
	return o.char, 1
}

func (s *Service) TakeFeastGift(ctx context.Context, charID int64) (*domainchar.Character, bool) {
	awardItemID := 0
	if s.gameData != nil {
		feasts := append([]*models.FeastTemplate(nil), s.gameData.ListFeasts()...)
		sort.SliceStable(feasts, func(i, j int) bool {
			if feasts[i] == nil || feasts[j] == nil {
				return feasts[i] != nil
			}
			return feasts[i].ID < feasts[j].ID
		})
		now := s.nowFn()
		for _, f := range feasts {
			if f != nil && f.Aw > 0 && models.IsFeastActiveAt(f, now) {
				awardItemID = int(f.Aw)
				break
			}
		}
	}
	if awardItemID <= 0 {
		c, _ := s.charRepo.FindByID(ctx, charID)
		return c, false
	}

	o := s.open(ctx, charID)
	if stringFromMap(o.state, "feastGiftDay") == s.todayKey() {
		return nil, false
	}
	o.state["feastGiftDay"] = s.todayKey()
	o.give(awardItemID, 1)
	o.earn(15000, 15000, 0, 0)
	done := o.commit()
	return o.char, done
}

var gameGiftKeys = [...]string{"0", "1"}

func (s *Service) GetGameGift(ctx context.Context, charID int64, giftMap map[string]interface{}) (*domainchar.Character, map[string]interface{}) {
	o := s.open(ctx, charID)
	taken := mapFromState(o.state, "gameGift")
	claimed := map[string]interface{}{}
	for _, key := range gameGiftKeys {
		if _, asked := giftMap[key]; !asked || boolFromMap(taken, key, false) {
			continue
		}
		taken[key] = true
		claimed[key] = true
		o.give(4724, 1)
		o.earn(10000, 0, 0, 0)
	}
	if len(claimed) == 0 {
		return nil, claimed
	}
	if !o.commit() {
		return o.char, map[string]interface{}{}
	}
	return o.char, claimed
}

func (s *Service) GetRedEnvelope(ctx context.Context, charID int64, v interface{}, reType int) (*domainchar.Character, map[string]interface{}) {
	o := s.open(ctx, charID)
	charName := ""
	if c := o.who(); c != nil {
		charName = c.Name
	}
	re := mapFromState(o.state, "redEnvelope")
	cash := 0
	code := 1
	if stringFromMap(re, "dayKey") != s.todayKey() {
		re["dayKey"] = s.todayKey()
		o.credit(domainchar.BasicCurrencyGoldBind, 50)
		if o.commit() {
			cash = 50
			code = 3
		}
	}
	return o.char, map[string]interface{}{
		"code": code,
		"data": map[string]interface{}{
			"v":    v,
			"type": reType,
			"d":    s.todayKey(),
			"c":    10,
			"g":    500,
			"clist": map[string]interface{}{
				itoa(int(charID)): map[string]interface{}{"cname": charName, "cash": cash},
			},
		},
	}
}

const stoneToGoldCost = int64(50)

func (s *Service) ensureStoneToGold(st map[string]interface{}) map[string]interface{} {
	stg := mapFromState(st, "stoneToGold")
	today := s.todayKey()
	if stringFromMap(stg, "dayKey") != today {
		stg["dayKey"] = today
		stg["left"] = 5
	}
	return stg
}

func (s *Service) stoneToGoldPayload(stg map[string]interface{}) map[string]interface{} {
	left := intFromMap(stg, "left", 5)
	btnFlag := 0
	if left > 0 {
		btnFlag = 1
	}
	return map[string]interface{}{
		"btnFlag": btnFlag,
		"conf": map[string]interface{}{
			"needMoney":  stoneToGoldCost,
			"allNumbers": 5,
			"leftNum":    map[string]interface{}{"num": left},
			"iInfo": map[string]interface{}{
				"0": map[string]interface{}{"inc": 1, "iid": 4724, "number": 1},
			},
		},
	}
}

func (s *Service) GetStoneToGoldAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	o := s.open(ctx, charID)
	stg := s.ensureStoneToGold(o.state)
	left := intFromMap(stg, "left", 5)
	if left <= 0 {
		return nil, s.stoneToGoldPayload(stg)
	}
	if o.pay(stoneToGoldCost) {
		stg["left"] = left - 1
		o.give(4724, 1)
		o.earn(25000, 0, 0, 0)
		o.commit()
	}
	return o.char, s.stoneToGoldPayload(s.ensureStoneToGold(o.state))
}

func (s *Service) InitPPCHESData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	pp := mapFromState(st, "ppches")
	items := []interface{}{
		map[string]interface{}{"id": 1, "name": "Gói Tân Thủ Đặc Biệt", "price": 100, "leftDays": 3, "btnStatus": ppStatus(pp, 1)},
		map[string]interface{}{"id": 2, "name": "Gói Tinh Anh VIP", "price": 300, "leftDays": 5, "btnStatus": ppStatus(pp, 2)},
	}
	return map[string]interface{}{
		"timeStr": "Đang mở bán ưu đãi",
		"items":   items,
	}
}

func ppStatus(pp map[string]interface{}, id int) int {
	if boolFromMap(pp, "claimed_"+itoa(id), false) {
		return 4
	}
	if boolFromMap(pp, "bought_"+itoa(id), false) {
		return 5
	}
	return 2
}

func (s *Service) GetPPCHESItem(ctx context.Context, charID int64, itemID int) (*domainchar.Character, map[string]interface{}) {
	if itemID != 1 && itemID != 2 {
		return nil, s.InitPPCHESData(ctx, charID)
	}
	o := s.open(ctx, charID)
	pp := mapFromState(o.state, "ppches")
	cost := int64(100)
	if itemID == 2 {
		cost = 300
	}
	if !boolFromMap(pp, "bought_"+itoa(itemID), false) && o.pay(cost) {
		pp["bought_"+itoa(itemID)] = true
		pp["claimed_"+itoa(itemID)] = true
		o.give(4753, itemID)
		o.commit()
	}
	return o.char, s.InitPPCHESData(ctx, charID)
}

func (s *Service) AddDragonBallNum(ctx context.Context, charID int64, count int, _ int64) (*domainchar.Character, int) {
	o := s.open(ctx, charID)
	if count <= 0 || count > 20 {
		return nil, intFromMap(o.state, "dragonBallBought", 0)
	}
	if today := s.todayKey(); stringFromMap(o.state, "dragonBallDay") != today {
		o.state["dragonBallDay"] = today
		o.state["dragonBallBought"] = 0
	}
	bought := intFromMap(o.state, "dragonBallBought", 0)
	if bought+count > 50 || !o.pay(int64(count)*50) {
		return o.char, bought
	}
	o.state["dragonBallBought"] = bought + count
	o.give(4724, count)
	if !o.commit() {
		return o.char, bought
	}
	return o.char, bought + count
}

func (s *Service) OnAddNeedDragonBall(ctx context.Context, charID int64, _ int64) (*domainchar.Character, bool) {
	o := s.open(ctx, charID)
	o.give(4724, 1)
	done := o.pay(50) && o.commit()
	return o.char, done
}
