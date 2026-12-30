// ManJiuJian (4 RPCs): items, coupons and the coupon wheel of the spend-and-save event.
package phase6events

import (
	"context"
	"strconv"
	"strings"

	domainchar "mcgame-server/internal/domain/character"
)

func isMJJCatalogItem(iid int) bool {
	switch iid {
	case 4724, 4725, 4726, 4753, 5262, 5357:
		return true
	default:
		return false
	}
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
	o := s.open(ctx, charID)
	mjj := s.ensureManJiuJian(o.state)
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

	if !o.pay(finalGold) {
		return o.char, ltMap, cpMap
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
		o.give(pair[0], pair[1])
	}
	o.commit()
	mjj = s.ensureManJiuJian(o.state)
	return o.char, mapFromState(mjj, "lt"), mapFromState(mjj, "cp")
}

func (s *Service) BuyManJiuJianSpecialItem(ctx context.Context, charID int64) (*domainchar.Character, int, int) {
	const specialIID = 4753
	o := s.open(ctx, charID)
	bought := func() map[string]interface{} { return mapFromState(s.ensureManJiuJian(o.state), "lt") }
	if o.pay(100) {
		lt := bought()
		lt[itoa(specialIID)] = intFromMap(lt, itoa(specialIID), 0) + 1
		o.give(specialIID, 1)
		o.commit()
	}
	return o.char, specialIID, intFromMap(bought(), itoa(specialIID), 0)
}

func (s *Service) PlayManJiuJianTurnTable(ctx context.Context, charID int64, spins int) (*domainchar.Character, int, map[string]interface{}, int, []interface{}) {
	o := s.open(ctx, charID)
	mjj := s.ensureManJiuJian(o.state)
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
	if !o.pay(int64(spins) * 30) {
		return o.char, 1, cpMap, ft, []interface{}{}
	}
	lastCP := 1
	for i := 0; i < spins; i++ {
		lastCP = s.randInt(10) + 1
		cpMap[itoa(lastCP)] = intFromMap(cpMap, itoa(lastCP), 0) + 1
	}
	ft -= spins
	mjj["ft"] = ft
	if !o.commit() {
		mjj = s.ensureManJiuJian(o.state)
		return o.char, 1, mapFromState(mjj, "cp"), intFromMap(mjj, "ft", 10), []interface{}{}
	}
	msgs := []interface{}{map[string]interface{}{"n": o.char.Name, "cp": lastCP}}
	return o.char, lastCP, cpMap, ft, msgs
}
