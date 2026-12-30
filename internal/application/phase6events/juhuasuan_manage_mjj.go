// JuHuaSuan (3 RPCs) and ManagePlan (2 RPCs) commercial event logic.
package phase6events

import (
	"context"
	"slices"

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

var managePlanTypes = []string{"silver", "gold", "crystal", "diamond"}

const (
	managePlanMax        = 3
	managePlanAllGiftID  = 4753
	managePlanAllGiftQty = 5
)

func managePlanKey(planType string) string {
	if planType == "sliver" {
		return "silver"
	}
	return planType
}

func managePlansBought(mp map[string]interface{}) int {
	n := 0
	for _, planType := range managePlanTypes {
		if sub, ok := mp[planType].(map[string]interface{}); ok && boolFromMap(sub, "isBuy", false) {
			n++
		}
	}
	return n
}

func (s *Service) managePlanState(st map[string]interface{}) map[string]interface{} {
	mp := mapFromState(st, "managePlan")
	if old, ok := mp["sliver"].(map[string]interface{}); ok {
		if cur, _ := mp["silver"].(map[string]interface{}); !boolFromMap(cur, "isBuy", false) {
			mp["silver"] = old
		}
		delete(mp, "sliver")
	}
	return mp
}

func (s *Service) managePlanTotal(st map[string]interface{}) map[string]interface{} {
	mp := s.managePlanState(st)
	all, _ := mp["all"].(map[string]interface{})
	return map[string]interface{}{
		"type":     "all",
		"num":      managePlansBought(mp),
		"take0":    boolFromMap(all, "take0", false),
		"overTake": false,
		"award":    []interface{}{map[string]interface{}{"itemId": managePlanAllGiftID, "stackNum": managePlanAllGiftQty, "quality": 4}},
	}
}

func (s *Service) GetManagePlanTotal(ctx context.Context, charID int64) map[string]interface{} {
	return s.managePlanTotal(s.loadState(ctx, charID))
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
	p := mapFromState(s.managePlanState(st), managePlanKey(planType))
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
	p := mapFromState(s.managePlanState(o.state), managePlanKey(planType))
	count = min(count, managePlanMax-intFromMap(p, "num", 0))
	if slices.Contains(managePlanTypes, managePlanKey(planType)) && count > 0 && o.pay(unitCost*int64(count)) {
		p["isBuy"] = true
		p["num"] = intFromMap(p, "num", 0) + count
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
	mp := s.managePlanState(st)
	if planType == "all" {
		all := mapFromState(mp, "all")
		if managePlansBought(mp) < len(managePlanTypes) || boolFromMap(all, "take0", false) {
			return nil, s.managePlanTotal(st)
		}
		all["take0"] = true
		o.give(managePlanAllGiftID, managePlanAllGiftQty)
		o.earn(50000, 50000, domainchar.CurrencyGenericPoint, 100)
		o.commit()
		return o.char, s.managePlanTotal(o.state)
	}
	if index < 1 || index > 3 {
		index = 1
	}
	p := mapFromState(mp, managePlanKey(planType))
	takeKey := "take" + itoa(index)
	if !boolFromMap(p, "isBuy", false) || boolFromMap(p, takeKey, false) {
		return nil, s.buildManagePlanInfo(st, planType)
	}
	buyAt := int64(intFromMap(p, "buyAt", 0))
	if buyAt > 0 && index >= 2 && s.nowFn().Unix() < buyAt+int64(index-1)*86400 {
		return nil, s.buildManagePlanInfo(st, planType)
	}
	p[takeKey] = true
	bought := max(1, intFromMap(p, "num", 1))
	o.give(4724+index, (index+1)*bought)
	o.earn(int64(index*bought)*20000, int64(index*bought)*25000, 0, 0)
	o.commit()
	return o.char, s.buildManagePlanInfo(o.state, planType)
}
