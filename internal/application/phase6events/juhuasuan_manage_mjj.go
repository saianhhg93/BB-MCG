// JuHuaSuan (3 RPCs), ManagePlan (2 RPCs), and ManJiuJian (4 RPCs) commercial event logic.
package phase6events

import (
	"context"
	"strconv"
	"strings"

	domainchar "mcgame-server/internal/domain/character"
)

var jhsItemCatalog = []int{4724, 4725, 4726, 4753}

func (s *Service) BuyJuHuaSuanAll(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	char, paid := s.deductGold(ctx, charID, 400)
	st := s.loadState(ctx, charID)
	jhs := mapFromState(st, "jhs")
	if !paid {
		return char, jhs
	}
	bt := s.nowFn().UnixMilli()
	today := s.todayKey()
	for _, iid := range jhsItemCatalog {
		jhs[itoa(iid)] = map[string]interface{}{"bt": bt, "ht": today}
		s.grantItem(ctx, charID, iid, 1)
	}
	s.saveState(ctx, charID, st)
	return char, jhs
}

func (s *Service) BuyJuHuaSuanOne(ctx context.Context, charID int64, iid int) (*domainchar.Character, int64, string, bool) {
	if iid <= 0 {
		iid = jhsItemCatalog[0]
	}
	char, paid := s.deductGold(ctx, charID, 120)
	if !paid {
		return char, 0, "0", false
	}
	st := s.loadState(ctx, charID)
	jhs := mapFromState(st, "jhs")
	bt := s.nowFn().UnixMilli()
	jhs[itoa(iid)] = map[string]interface{}{"bt": bt, "ht": "0"}
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, iid, 1)
	return char, bt, "0", true
}

func (s *Service) GetJuHuaSuanOne(ctx context.Context, charID int64, iid int) (int64, string, bool) {
	if iid <= 0 {
		iid = jhsItemCatalog[0]
	}
	st := s.loadState(ctx, charID)
	jhs := mapFromState(st, "jhs")
	today := s.todayKey()
	entry := mapFromState(jhs, itoa(iid))
	if stringFromMap(entry, "ht") == today {
		return int64(intFromMap(entry, "bt", 0)), today, false
	}
	bt := s.nowFn().UnixMilli()
	entry["bt"] = bt
	entry["ht"] = today
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, iid, 1)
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
		"takeTime1":   now,
		"takeTime2":   now + 86400,
		"takeTime3":   now + 172800,
		"leftTime1":   0,
		"leftTime2":   0,
		"leftTime3":   0,
		"take1":       boolFromMap(p, "take1", false),
		"take2":       boolFromMap(p, "take2", false),
		"take3":       boolFromMap(p, "take3", false),
	}
}

func (s *Service) BuyManagePlan(ctx context.Context, charID int64, planType string, count int) (*domainchar.Character, map[string]interface{}) {
	if count <= 0 || count > 3 {
		count = 1
	}
	unitCost, _ := planCostAndName(planType)
	char, paid := s.deductGold(ctx, charID, unitCost*int64(count))
	st := s.loadState(ctx, charID)
	if !paid {
		return char, s.buildManagePlanInfo(st, planType)
	}
	mp := mapFromState(st, "managePlan")
	p := mapFromState(mp, planType)
	cur := intFromMap(p, "num", 0) + count
	if cur > 3 {
		cur = 3
	}
	p["isBuy"] = true
	p["num"] = cur
	s.saveState(ctx, charID, st)
	return char, s.buildManagePlanInfo(st, planType)
}

func (s *Service) TakeManagePlanAward(ctx context.Context, charID int64, planType string, index int) (*domainchar.Character, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	if planType == "all" {
		mp := mapFromState(st, "managePlan")
		all := mapFromState(mp, "all")
		all["take0"] = true
		s.saveState(ctx, charID, st)
		c := s.grantRewards(ctx, charID, 50000, 50000, domainchar.CurrencyGenericPoint, 100)
		return c, map[string]interface{}{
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
	mp := mapFromState(st, "managePlan")
	p := mapFromState(mp, planType)
	p["take"+itoa(index)] = true
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4724+index, index+1)
	c := s.grantRewards(ctx, charID, int64(index)*20000, int64(index)*25000, 0, 0)
	return c, s.buildManagePlanInfo(st, planType)
}

func (s *Service) BuyManJiuJianItem(ctx context.Context, charID int64, itemStr, cpStr string) (*domainchar.Character, map[string]interface{}, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	mjj := mapFromState(st, "manjiujian")
	ltMap := mapFromState(mjj, "lt")
	cpMap := mapFromState(mjj, "cp")

	totalGold := int64(0)
	var boughtItems [][2]int
	for _, pair := range strings.Split(itemStr, "|") {
		parts := strings.Split(strings.TrimSpace(pair), "-")
		if len(parts) != 2 {
			continue
		}
		iid, err1 := strconv.Atoi(parts[0])
		qty, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil || iid <= 0 || qty <= 0 || qty > 99 {
			continue
		}
		totalGold += int64(qty) * 50
		boughtItems = append(boughtItems, [2]int{iid, qty})
	}
	char, paid := s.deductGold(ctx, charID, totalGold)
	if !paid {
		return char, ltMap, cpMap
	}
	for _, pair := range boughtItems {
		ltMap[itoa(pair[0])] = intFromMap(ltMap, itoa(pair[0]), 0) + pair[1]
		s.grantItem(ctx, charID, pair[0], pair[1])
	}
	for _, pair := range strings.Split(cpStr, "|") {
		parts := strings.Split(strings.TrimSpace(pair), "-")
		if len(parts) == 2 {
			cpMap[parts[0]] = intFromMap(cpMap, parts[0], 0) + intFromAny(parts[1], 0)
		}
	}
	s.saveState(ctx, charID, st)
	return char, ltMap, cpMap
}

func (s *Service) BuyManJiuJianSpecialItem(ctx context.Context, charID int64) (*domainchar.Character, int, int) {
	const specialIID = 4753
	char, paid := s.deductGold(ctx, charID, 100)
	st := s.loadState(ctx, charID)
	mjj := mapFromState(st, "manjiujian")
	ltMap := mapFromState(mjj, "lt")
	count := intFromMap(ltMap, itoa(specialIID), 0)
	if !paid {
		return char, specialIID, count
	}
	count++
	ltMap[itoa(specialIID)] = count
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, specialIID, 1)
	return char, specialIID, count
}

func (s *Service) PlayManJiuJianTurnTable(ctx context.Context, charID int64, spins int) (*domainchar.Character, int, map[string]interface{}, int, []interface{}) {
	if spins <= 0 {
		spins = 1
	}
	char, paid := s.deductGold(ctx, charID, int64(spins)*30)
	st := s.loadState(ctx, charID)
	mjj := mapFromState(st, "manjiujian")
	cpMap := mapFromState(mjj, "cp")
	ft := intFromMap(mjj, "ft", 10)
	if !paid {
		return char, 1, cpMap, ft, []interface{}{}
	}
	lastCP := 1
	for i := 0; i < spins; i++ {
		lastCP = s.randInt(10) + 1
		cpMap[itoa(lastCP)] = intFromMap(cpMap, itoa(lastCP), 0) + 1
	}
	if ft >= spins {
		ft -= spins
	} else {
		ft = 0
	}
	mjj["ft"] = ft
	s.saveState(ctx, charID, st)
	charName := ""
	if char != nil {
		charName = char.Name
	}
	msgs := []interface{}{map[string]interface{}{"n": charName, "cp": lastCP}}
	return char, lastCP, cpMap, ft, msgs
}
