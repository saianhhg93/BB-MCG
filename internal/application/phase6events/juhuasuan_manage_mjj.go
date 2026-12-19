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

func isJHSCatalogItem(iid int) bool {
	for _, allowed := range jhsItemCatalog {
		if allowed == iid {
			return true
		}
	}
	return false
}

func isMJJCatalogItem(iid int) bool {
	switch iid {
	case 4724, 4725, 4726, 4753, 5262, 5357:
		return true
	default:
		return false
	}
}

func (s *Service) BuyJuHuaSuanOne(ctx context.Context, charID int64, iid int) (*domainchar.Character, int64, string, bool) {
	if !isJHSCatalogItem(iid) {
		return nil, 0, "0", false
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
	if !isJHSCatalogItem(iid) {
		return 0, "0", false
	}
	st := s.loadState(ctx, charID)
	jhs := mapFromState(st, "jhs")
	today := s.todayKey()
	entry := mapFromState(jhs, itoa(iid))
	btExisting := int64(intFromMap(entry, "bt", 0))
	if btExisting <= 0 {
		return 0, "0", false
	}
	if stringFromMap(entry, "ht") == today {
		return btExisting, today, false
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
	if intFromMap(p, "buyAt", 0) == 0 {
		p["buyAt"] = s.nowFn().Unix()
	}
	s.saveState(ctx, charID, st)
	return char, s.buildManagePlanInfo(st, planType)
}

func (s *Service) TakeManagePlanAward(ctx context.Context, charID int64, planType string, index int) (*domainchar.Character, map[string]interface{}) {
	st := s.loadState(ctx, charID)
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
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4724+index, index+1)
	c := s.grantRewards(ctx, charID, int64(index)*20000, int64(index)*25000, 0, 0)
	return c, s.buildManagePlanInfo(st, planType)
}

var mjjCatalogItems = []int{4724, 4725, 4726, 5262, 5357}

func (s *Service) ensureManJiuJian(st map[string]interface{}) map[string]interface{} {
	mjj := mapFromState(st, "manjiujian")
	if mjj["init"] == nil {
		mjj["init"] = true
		mjj["ft"] = 10
		mapFromState(mjj, "cp")
		mapFromState(mjj, "lt")
	}
	return mjj
}

func (s *Service) manJiuJianPayload(mjj map[string]interface{}) map[string]interface{} {
	cpMap := mapFromState(mjj, "cp")
	ltMap := mapFromState(mjj, "lt")
	iInfo := map[string]interface{}{}
	for i, iid := range mjjCatalogItems {
		iInfo[itoa(i)] = map[string]interface{}{
			"tid": 29,
			"iid": iid,
			"pt":  50,
			"lt":  10,
		}
	}
	conf := map[string]interface{}{
		"ver":   1,
		"sver":  1,
		"des":   "Giảm giá Mãn Ngạch theo mốc tiêu phí",
		"sdes":  "Vật phẩm đặc biệt Mãn Ngạch",
		"sid":   4753,
		"sp":    100,
		"iInfo": iInfo,
	}
	for k := 1; k <= 10; k++ {
		conf["cp"+itoa(k)] = k
		conf["res"+itoa(k)] = 0
		conf["s"+itoa(k)] = k * 100
		conf["p"+itoa(k)] = k
	}
	return map[string]interface{}{
		"mjjArr": []interface{}{},
		"mjjData": map[string]interface{}{
			"ft": intFromMap(mjj, "ft", 10),
			"cp": cpMap,
			"lt": ltMap,
		},
		"mjjConf": conf,
	}
}

func parseMJJCoupons(cpStr string) (map[int]int, int, bool) {
	parsed := map[int]int{}
	couponSum := 0
	if strings.TrimSpace(cpStr) == "" {
		return parsed, 0, true
	}
	for _, pair := range strings.Split(cpStr, "|") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		parts := strings.Split(pair, "-")
		if len(parts) != 2 {
			return nil, 0, false
		}
		cpVal, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		qty, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err1 != nil || err2 != nil || cpVal < 1 || cpVal > 10 || qty <= 0 {
			return nil, 0, false
		}
		parsed[cpVal] += qty
		couponSum += cpVal * qty
	}
	return parsed, couponSum, true
}

func mjjMaxDiscountPoints(totalGold int64) int {
	maxPts := 0
	for k := 1; k <= 10; k++ {
		if totalGold >= int64(k*100) {
			maxPts = k
		}
	}
	return maxPts
}

func (s *Service) BuyManJiuJianItem(ctx context.Context, charID int64, itemStr, cpStr string) (*domainchar.Character, map[string]interface{}, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	mjj := s.ensureManJiuJian(st)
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
		if err1 != nil || err2 != nil || !isMJJCatalogItem(iid) || qty <= 0 || qty > 99 {
			return nil, ltMap, cpMap
		}
		totalGold += int64(qty) * 50
		boughtItems = append(boughtItems, [2]int{iid, qty})
	}
	if len(boughtItems) == 0 || totalGold <= 0 {
		return nil, ltMap, cpMap
	}

	usedCoupons, couponSum, ok := parseMJJCoupons(cpStr)
	if !ok {
		return nil, ltMap, cpMap
	}
	for cpVal, needQty := range usedCoupons {
		if intFromMap(cpMap, itoa(cpVal), 0) < needQty {
			return nil, ltMap, cpMap
		}
	}
	maxPts := mjjMaxDiscountPoints(totalGold)
	if couponSum > maxPts {
		couponSum = maxPts
	}
	finalGold := totalGold - int64(couponSum)*10
	if finalGold < 0 {
		finalGold = 0
	}

	char, paid := s.deductGold(ctx, charID, finalGold)
	if !paid {
		return char, ltMap, cpMap
	}
	for cpVal, needQty := range usedCoupons {
		rem := intFromMap(cpMap, itoa(cpVal), 0) - needQty
		if rem <= 0 {
			delete(cpMap, itoa(cpVal))
		} else {
			cpMap[itoa(cpVal)] = rem
		}
	}
	for _, pair := range boughtItems {
		ltMap[itoa(pair[0])] = intFromMap(ltMap, itoa(pair[0]), 0) + pair[1]
		s.grantItem(ctx, charID, pair[0], pair[1])
	}
	s.saveState(ctx, charID, st)
	return char, ltMap, cpMap
}

func (s *Service) BuyManJiuJianSpecialItem(ctx context.Context, charID int64) (*domainchar.Character, int, int) {
	const specialIID = 4753
	char, paid := s.deductGold(ctx, charID, 100)
	st := s.loadState(ctx, charID)
	mjj := s.ensureManJiuJian(st)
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
	st := s.loadState(ctx, charID)
	mjj := s.ensureManJiuJian(st)
	cpMap := mapFromState(mjj, "cp")
	ft := intFromMap(mjj, "ft", 10)
	if ft <= 0 {
		return s.loadChar(ctx, charID), 1, cpMap, 0, []interface{}{}
	}
	if spins <= 0 {
		spins = ft
	}
	if spins > ft {
		spins = ft
	}
	char, paid := s.deductGold(ctx, charID, int64(spins)*30)
	if !paid {
		return char, 1, cpMap, ft, []interface{}{}
	}
	lastCP := 1
	for i := 0; i < spins; i++ {
		lastCP = s.randInt(10) + 1
		cpMap[itoa(lastCP)] = intFromMap(cpMap, itoa(lastCP), 0) + 1
	}
	ft -= spins
	mjj["ft"] = ft
	s.saveState(ctx, charID, st)
	charName := ""
	if char != nil {
		charName = char.Name
	}
	msgs := []interface{}{map[string]interface{}{"n": charName, "cp": lastCP}}
	return char, lastCP, cpMap, ft, msgs
}
