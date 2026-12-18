// Seasonal, Welfare, Consume, Feast, Return, RedEnvelope, PPCHES, DragonBall, and CardPlayTime logic (16 RPCs).
package phase6events

import (
	"context"
	"sort"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
)

func (s *Service) TakeConsumeAward(ctx context.Context, charID int64) (*domainchar.Character, int) {
	st := s.loadState(ctx, charID)
	if boolFromMap(st, "consumeAwardTaken", false) {
		return nil, 5
	}
	st["consumeAwardTaken"] = true
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4724, 1)
	c := s.grantRewards(ctx, charID, 20000, 20000, domainchar.CurrencyAnniConsume, 20)
	return c, 1
}

func (s *Service) TakeStageConsumeAward(ctx context.Context, charID int64, stageIdx int) (*domainchar.Character, int) {
	if stageIdx < 0 || stageIdx > 5 {
		return nil, 4
	}
	st := s.loadState(ctx, charID)
	taken := mapFromState(st, "consumeStages")
	if boolFromMap(taken, itoa(stageIdx), false) {
		return nil, 5
	}
	taken[itoa(stageIdx)] = true
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4724+stageIdx, 1)
	c := s.grantRewards(ctx, charID, int64(stageIdx+1)*10000, int64(stageIdx+1)*10000, domainchar.CurrencyAnniConsume, (stageIdx+1)*10)
	return c, 1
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

	st := s.loadState(ctx, charID)
	if stringFromMap(st, "feastGiftDay") == s.todayKey() {
		return nil, false
	}
	st["feastGiftDay"] = s.todayKey()
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, awardItemID, 1)
	c := s.grantRewards(ctx, charID, 15000, 15000, 0, 0)
	return c, true
}

func (s *Service) GetActAwardInfo(ctx context.Context, charID int64, actType int) map[string]interface{} {
	st := s.loadState(ctx, charID)
	act := mapFromState(st, "actAward")
	taken := mapFromState(act, "taken_"+itoa(actType))
	now := s.nowFn().Unix()
	rows := map[string]interface{}{}
	for i := 0; i < 4; i++ {
		k := itoa(i)
		isTaken := boolFromMap(taken, k, false)
		rows[k] = map[string]interface{}{
			"limit":    100 * (i + 1),
			"value":    (i + 1) * 100,
			"key":      k,
			"remain":   1,
			"total":    1,
			"end":      now + 86400*7,
			"goldbind": 0,
			"isTaken":  isTaken,
			"canTake":  !isTaken,
			"award": []interface{}{
				map[string]interface{}{"itemId": 4724 + i, "itemType": 29, "stackNum": i + 1, "iconCode": 0},
			},
		}
	}
	rankTaken := boolFromMap(act, "rankTaken_"+itoa(actType), false)
	return map[string]interface{}{
		"type": actType,
		"myInfo": map[string]interface{}{
			"rank":      1,
			"showRank":  true,
			"label":     "Điểm Hoạt Động",
			"point":     1000,
			"startTime": now - 86400,
			"endTime":   now + 86400*7,
			"awardTime": now,
			"closeTime": now + 86400*8,
			"isTaken":   rankTaken,
			"canTake":   !rankTaken,
		},
		"actInfo": rows,
	}
}

func (s *Service) TakeActRankAward(ctx context.Context, charID int64, actType int) (*domainchar.Character, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	act := mapFromState(st, "actAward")
	rankKey := "rankTaken_" + itoa(actType)
	if boolFromMap(act, rankKey, false) {
		return nil, s.GetActAwardInfo(ctx, charID, actType)
	}
	act[rankKey] = true
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4753, 2)
	c := s.grantRewards(ctx, charID, 50000, 30000, 0, 0)
	return c, s.GetActAwardInfo(ctx, charID, actType)
}

func (s *Service) TakeSectionAward(ctx context.Context, charID int64, actType, sectionIdx int) (*domainchar.Character, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	act := mapFromState(st, "actAward")
	taken := mapFromState(act, "taken_"+itoa(actType))
	idxKey := itoa(sectionIdx)
	if boolFromMap(taken, idxKey, false) {
		return nil, s.GetActAwardInfo(ctx, charID, actType)
	}
	taken[idxKey] = true
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4724+sectionIdx, sectionIdx+1)
	c := s.grantRewards(ctx, charID, 15000, 15000, 0, 0)
	return c, s.GetActAwardInfo(ctx, charID, actType)
}

func (s *Service) GetGameGift(ctx context.Context, charID int64, giftMap map[string]interface{}) (*domainchar.Character, map[string]interface{}) {
	claimed := map[string]interface{}{}
	for k := range giftMap {
		claimed[k] = true
		s.grantItem(ctx, charID, 4724, 1)
	}
	c := s.grantRewards(ctx, charID, int64(len(claimed))*10000, 0, 0, 0)
	return c, claimed
}

func (s *Service) GetRedEnvelope(ctx context.Context, charID int64, v interface{}, reType int) (*domainchar.Character, map[string]interface{}) {
	c := s.loadChar(ctx, charID)
	charName := ""
	if c != nil {
		charName = c.Name
	}
	st := s.loadState(ctx, charID)
	re := mapFromState(st, "redEnvelope")
	cash := 0
	code := 1
	if stringFromMap(re, "dayKey") != s.todayKey() {
		re["dayKey"] = s.todayKey()
		s.saveState(ctx, charID, st)
		cash = 50
		if c != nil {
			_, _ = c.AddBasicCurrency(domainchar.BasicCurrencyGoldBind, int64(cash))
			_ = s.charRepo.Update(ctx, c)
		}
		code = 3
	}
	return c, map[string]interface{}{
		"code": code,
		"data": map[string]interface{}{
			"v": v,
			"type": reType,
			"d": s.todayKey(),
			"c": 10,
			"g": 500,
			"clist": map[string]interface{}{
				itoa(int(charID)): map[string]interface{}{"cname": charName, "cash": cash},
			},
		},
	}
}

func (s *Service) GetReturnGift(ctx context.Context, charID int64, role string) (*domainchar.Character, int) {
	st := s.loadState(ctx, charID)
	ret := mapFromState(st, "return_"+role)
	if boolFromMap(ret, "giftClaimed", false) {
		return nil, 0
	}
	ret["giftClaimed"] = true
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4753, 1)
	c := s.grantRewards(ctx, charID, 30000, 30000, 0, 0)
	return c, 1
}

func (s *Service) GetReturnReward(ctx context.Context, charID int64, role string) (*domainchar.Character, int) {
	st := s.loadState(ctx, charID)
	ret := mapFromState(st, "return_"+role)
	if boolFromMap(ret, "rewardClaimed", false) {
		return nil, 0
	}
	ret["rewardClaimed"] = true
	s.saveState(ctx, charID, st)
	c := s.grantRewards(ctx, charID, 50000, 50000, 0, 0)
	return c, 100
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
	st := s.loadState(ctx, charID)
	stg := s.ensureStoneToGold(st)
	left := intFromMap(stg, "left", 5)
	if left <= 0 {
		return nil, s.stoneToGoldPayload(stg)
	}
	char, paid := s.deductGold(ctx, charID, stoneToGoldCost)
	if !paid {
		return char, s.stoneToGoldPayload(stg)
	}
	stg["left"] = left - 1
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4724, 1)
	char = s.grantRewards(ctx, charID, 25000, 0, 0, 0)
	return char, s.stoneToGoldPayload(stg)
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
	st := s.loadState(ctx, charID)
	pp := mapFromState(st, "ppches")
	var char *domainchar.Character
	if !boolFromMap(pp, "bought_"+itoa(itemID), false) {
		cost := int64(100)
		if itemID == 2 {
			cost = 300
		}
		var paid bool
		char, paid = s.deductGold(ctx, charID, cost)
		if paid {
			pp["bought_"+itoa(itemID)] = true
			pp["claimed_"+itoa(itemID)] = true
			s.saveState(ctx, charID, st)
			s.grantItem(ctx, charID, 4753, itemID)
		}
	}
	return char, s.InitPPCHESData(ctx, charID)
}

func (s *Service) AddDragonBallNum(ctx context.Context, charID int64, count int, _ int64) (*domainchar.Character, int) {
	if count <= 0 || count > 20 {
		st := s.loadState(ctx, charID)
		return nil, intFromMap(st, "dragonBallBought", 0)
	}
	st := s.loadState(ctx, charID)
	today := s.todayKey()
	if stringFromMap(st, "dragonBallDay") != today {
		st["dragonBallDay"] = today
		st["dragonBallBought"] = 0
	}
	bought := intFromMap(st, "dragonBallBought", 0)
	if bought+count > 50 {
		return nil, bought
	}
	goldCost := int64(count) * 50
	char, paid := s.deductGold(ctx, charID, goldCost)
	if paid {
		bought += count
		st["dragonBallBought"] = bought
		s.saveState(ctx, charID, st)
		s.grantItem(ctx, charID, 4724, count)
	}
	return char, bought
}

func (s *Service) OnAddNeedDragonBall(ctx context.Context, charID int64, _ int64) (*domainchar.Character, bool) {
	const goldCost = int64(50)
	char, paid := s.deductGold(ctx, charID, goldCost)
	if paid {
		s.grantItem(ctx, charID, 4724, 1)
	}
	return char, paid
}
