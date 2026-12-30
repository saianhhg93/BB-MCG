// JuHuaSuan (3 RPCs) and ManagePlan (2 RPCs) commercial event logic.
package phase6events

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

var jhsItemCatalog = []int{4724, 4725, 4726, 4753}

func (s *Service) BuyJuHuaSuanAll(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	o := s.open(ctx, charID)
	if o.pay(400) {
		jhs := mapFromState(o.state, "jhs")
		bt := s.nowFn().UnixMilli()
		today := s.todayKey()
		for _, iid := range jhsItemCatalog {
			jhs[itoa(iid)] = map[string]interface{}{"bt": bt, "ht": today}
			o.give(iid, 1)
		}
		o.commit()
	}
	return o.char, mapFromState(o.state, "jhs")
}

func isJHSCatalogItem(iid int) bool {
	for _, allowed := range jhsItemCatalog {
		if allowed == iid {
			return true
		}
	}
	return false
}

func (s *Service) BuyJuHuaSuanOne(ctx context.Context, charID int64, iid int) (*domainchar.Character, int64, string, bool) {
	if !isJHSCatalogItem(iid) {
		return nil, 0, "0", false
	}
	o := s.open(ctx, charID)
	if !o.pay(120) {
		return o.char, 0, "0", false
	}
	bt := s.nowFn().UnixMilli()
	mapFromState(o.state, "jhs")[itoa(iid)] = map[string]interface{}{"bt": bt, "ht": "0"}
	o.give(iid, 1)
	if !o.commit() {
		return o.char, 0, "0", false
	}
	return o.char, bt, "0", true
}

func (s *Service) GetJuHuaSuanOne(ctx context.Context, charID int64, iid int) (int64, string, bool) {
	if !isJHSCatalogItem(iid) {
		return 0, "0", false
	}
	o := s.open(ctx, charID)
	entry := mapFromState(mapFromState(o.state, "jhs"), itoa(iid))
	today := s.todayKey()
	bought := int64(intFromMap(entry, "bt", 0))
	last := stringFromMap(entry, "ht")
	if bought <= 0 {
		return 0, "0", false
	}
	if last == today {
		return bought, today, false
	}
	bt := s.nowFn().UnixMilli()
	entry["bt"] = bt
	entry["ht"] = today
	o.give(iid, 1)
	if !o.commit() {
		return bought, last, false
	}
	return bt, today, true
}

func planCostAndName(planType string) (int64, string) {
	switch planType {
	case "gold":
		return 300, "Kế Hoạch Vàng"
	case "crystal":
		return 600, "Kế Hoạch Pha Lê"
	case "diamond":
		return 1000, "Kế Hoạch Kim Cương"
	default:
		return 100, "Kế Hoạch Bạc"
	}
}

func (s *Service) buildManagePlanInfo(st map[string]interface{}, planType string) map[string]interface{} {
	mp := mapFromState(st, "managePlan")
	p := mapFromState(mp, planType)
	needPoint, typeName := planCostAndName(planType)
	now := s.nowFn().Unix()
	buyAt := int64(intFromMap(p, "buyAt", 0))
	if buyAt <= 0 {
		buyAt = now
	}
	take1 := buyAt
	take2 := buyAt + 86400
	take3 := buyAt + 172800
	leftSec := func(target int64) int64 {
		if target > now {
			return target - now
		}
		return 0
	}
	awards := func(n int) []interface{} {
		return []interface{}{map[string]interface{}{"itemId": 4724 + n, "stackNum": n + 1, "quality": 3}}
	}
	return map[string]interface{}{
		"type":        planType,
		"typeName":    typeName,
		"needPoint":   needPoint,
		"isBuy":       boolFromMap(p, "isBuy", false),
		"num":         intFromMap(p, "num", 0),
		"openFlag":    1,
		"startTime":   now - 86400,
		"endTime":     now + 86400*30,
		"takeEndTime": now + 86400*35,
		"awardPoint":  int(needPoint),
		"award0":      awards(0),
		"award1":      awards(1),
		"award2":      awards(2),
		"award3":      awards(3),
		"takeTime1":   take1,
		"takeTime2":   take2,
		"takeTime3":   take3,
		"leftTime1":   leftSec(take1),
		"leftTime2":   leftSec(take2),
		"leftTime3":   leftSec(take3),
		"take1":       boolFromMap(p, "take1", false),
		"take2":       boolFromMap(p, "take2", false),
		"take3":       boolFromMap(p, "take3", false),
	}
}

func (s *Service) GetManagePlanInfo(ctx context.Context, charID int64, planType string) map[string]interface{} {
	st := s.loadState(ctx, charID)
	return s.buildManagePlanInfo(st, planType)
}

func (s *Service) BuyManagePlan(ctx context.Context, charID int64, planType string, count int) (*domainchar.Character, map[string]interface{}) {
	if count <= 0 || count > 3 {
		count = 1
	}
	unitCost, _ := planCostAndName(planType)
	o := s.open(ctx, charID)
	if o.pay(unitCost * int64(count)) {
		p := mapFromState(mapFromState(o.state, "managePlan"), planType)
		p["isBuy"] = true
		p["num"] = min(3, intFromMap(p, "num", 0)+count)
		if intFromMap(p, "buyAt", 0) == 0 {
			p["buyAt"] = s.nowFn().Unix()
		}
		o.commit()
	}
	return o.char, s.buildManagePlanInfo(o.state, planType)
}

func (s *Service) TakeManagePlanAward(ctx context.Context, charID int64, planType string, index int) (*domainchar.Character, map[string]interface{}) {
	o := s.open(ctx, charID)
	st := o.state
	mp := mapFromState(st, "managePlan")
	if planType == "all" {
		hasBoughtAny := false
		for _, pt := range []string{"silver", "gold", "crystal", "diamond"} {
			if sub, ok := mp[pt].(map[string]interface{}); ok && boolFromMap(sub, "isBuy", false) {
				hasBoughtAny = true
				break
			}
		}
		all := mapFromState(mp, "all")
		if !hasBoughtAny || boolFromMap(all, "take0", false) {
			return nil, map[string]interface{}{"type": "all", "overTake": boolFromMap(all, "take0", false)}
		}
		all["take0"] = true
		o.earn(50000, 50000, domainchar.CurrencyGenericPoint, 100)
		if !o.commit() {
			return o.char, map[string]interface{}{"type": "all", "overTake": false}
		}
		return o.char, map[string]interface{}{
			"type":     "all",
			"num":      1,
			"take0":    true,
			"overTake": true,
			"award":    []interface{}{map[string]interface{}{"itemId": 4753, "stackNum": 5, "quality": 4}},
		}
	}
	if index < 1 || index > 3 {
		index = 1
	}
	p := mapFromState(mp, planType)
	takeKey := "take" + itoa(index)
	if !boolFromMap(p, "isBuy", false) || boolFromMap(p, takeKey, false) {
		return nil, s.buildManagePlanInfo(st, planType)
	}
	buyAt := int64(intFromMap(p, "buyAt", 0))
	if buyAt > 0 && index >= 2 && s.nowFn().Unix() < buyAt+int64(index-1)*86400 {
		return nil, s.buildManagePlanInfo(st, planType)
	}
	p[takeKey] = true
	o.give(4724+index, index+1)
	o.earn(int64(index)*20000, int64(index)*25000, 0, 0)
	o.commit()
	return o.char, s.buildManagePlanInfo(o.state, planType)
}
