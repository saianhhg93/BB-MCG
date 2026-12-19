// HappyFrontLine bingo board initialization, line/grand prize rewards, and 6-mode play logic.
package phase6events

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

var happyFrontLineGrandPool = []int{4753, 4725, 4726, 5262}

var happyFrontLineLineRewards = map[string]int{
	"1": 4724, "2": 4724, "3": 4725, "4": 4725, "5": 4726,
	"6": 4724, "7": 4724, "8": 4725, "9": 4725, "10": 4753,
}

func (s *Service) resetHappyFrontLineBoard(hfl map[string]interface{}) {
	nums := make([]int, 100)
	for i := 0; i < 100; i++ {
		nums[i] = i
	}
	for i := 99; i > 0; i-- {
		j := s.randInt(i + 1)
		nums[i], nums[j] = nums[j], nums[i]
	}
	grid := map[string]interface{}{}
	for pos := 1; pos <= 25; pos++ {
		grid[itoa(pos)] = nums[pos-1]
	}
	hfl["init"] = true
	hfl["allGrid"] = grid
	hfl["lit"] = map[string]interface{}{}
	hfl["claimedLines"] = map[string]interface{}{}
	hfl["claimedAll"] = false
	hfl["hadGridNum"] = 0
	hfl["lastNum"] = -1
	if intFromMap(hfl, "lltItem", 0) <= 0 {
		hfl["lltItem"] = happyFrontLineGrandPool[0]
	}
}

func (s *Service) ensureHappyFrontLine(st map[string]interface{}) map[string]interface{} {
	hfl := mapFromState(st, "happyFrontLine")
	grid := mapFromState(hfl, "allGrid")
	if hfl["init"] == nil || len(grid) < 25 {
		s.resetHappyFrontLineBoard(hfl)
	}
	return hfl
}

func happyFrontLineUnlitPools(hfl map[string]interface{}) (map[string]interface{}, map[string]interface{}) {
	grid := mapFromState(hfl, "allGrid")
	lit := mapFromState(hfl, "lit")
	odds := map[string]interface{}{}
	evens := map[string]interface{}{}
	for pos := 1; pos <= 25; pos++ {
		k := itoa(pos)
		if boolFromMap(lit, k, false) {
			continue
		}
		val := intFromMap(grid, k, 0)
		if val%2 == 1 {
			odds[k] = pos
		} else {
			evens[k] = pos
		}
	}
	return odds, evens
}

func (s *Service) happyFrontLineDataObj(hfl map[string]interface{}) map[string]interface{} {
	odds, evens := happyFrontLineUnlitPools(hfl)
	lit := mapFromState(hfl, "lit")
	return map[string]interface{}{
		"hadGridNum":      len(lit),
		"lastNum":         intFromMap(hfl, "lastNum", -1),
		"lltItem":         intFromMap(hfl, "lltItem", happyFrontLineGrandPool[0]),
		"allGrid":         mapFromState(hfl, "allGrid"),
		"hadNotJiShuGrid": odds,
		"hadNotOuShuGrid": evens,
	}
}

func (s *Service) happyFrontLinePayload(hfl map[string]interface{}) map[string]interface{} {
	nowMs := s.nowFn().UnixMilli()
	jqPrices := make([]int, 25)
	for i := 0; i < 25; i++ {
		jqPrices[i] = 20 + i
	}
	oneItem := map[string]interface{}{}
	for k, iid := range happyFrontLineLineRewards {
		oneItem[k] = map[string]interface{}{"iid": iid}
	}
	return map[string]interface{}{
		"conf": map[string]interface{}{
			"start":         nowMs - 86400000,
			"end":           nowMs + 86400000*14,
			"suijiprice":    15,
			"jishuprice":    25,
			"oushuprice":    25,
			"chongzhiprice": 10,
			"freshprice":    10,
			"jingqueprice":  jqPrices,
			"iInfo": map[string]interface{}{
				"0": map[string]interface{}{"inc": 2, "iid": 4724},
				"1": map[string]interface{}{"inc": 2, "iid": 4725},
				"2": map[string]interface{}{"inc": 2, "iid": 4726},
				"3": map[string]interface{}{"inc": 3, "iid": 4753},
			},
		},
		"data":    s.happyFrontLineDataObj(hfl),
		"oneitem": oneItem,
	}
}

func (s *Service) grantCompletedBingoLines(ctx context.Context, charID int64, hfl map[string]interface{}) {
	lit := mapFromState(hfl, "lit")
	claimed := mapFromState(hfl, "claimedLines")
	for row := 0; row < 5; row++ {
		allLit := true
		for col := 0; col < 5; col++ {
			if !boolFromMap(lit, itoa(row*5+col+1), false) {
				allLit = false
				break
			}
		}
		lineKey := itoa(row + 1)
		if allLit && !boolFromMap(claimed, lineKey, false) {
			claimed[lineKey] = true
			if iid := happyFrontLineLineRewards[lineKey]; iid > 0 {
				s.grantItem(ctx, charID, iid, 1)
			}
		}
	}
	for col := 0; col < 5; col++ {
		allLit := true
		for row := 0; row < 5; row++ {
			if !boolFromMap(lit, itoa(row*5+col+1), false) {
				allLit = false
				break
			}
		}
		lineKey := itoa(6 + col)
		if allLit && !boolFromMap(claimed, lineKey, false) {
			claimed[lineKey] = true
			if iid := happyFrontLineLineRewards[lineKey]; iid > 0 {
				s.grantItem(ctx, charID, iid, 1)
			}
		}
	}
	if len(lit) == 25 && !boolFromMap(hfl, "claimedAll", false) {
		hfl["claimedAll"] = true
		if llt := intFromMap(hfl, "lltItem", 0); llt > 0 {
			s.grantItem(ctx, charID, llt, 1)
		}
	}
}

func (s *Service) PlayHappyFrontLine(ctx context.Context, charID int64, typeNum int) (*domainchar.Character, string, []interface{}) {
	st := s.loadState(ctx, charID)
	hfl := s.ensureHappyFrontLine(st)
	lit := mapFromState(hfl, "lit")

	switch typeNum {
	case 5:
		char, paid := s.deductGold(ctx, charID, 10)
		if !paid {
			return char, "onSystemMidMsg", []interface{}{"Không đủ Vàng."}
		}
		s.resetHappyFrontLineBoard(hfl)
		s.saveState(ctx, charID, st)
		return char, "CZHappyFrontLineNum", []interface{}{s.happyFrontLineDataObj(hfl)}
	case 6:
		char, paid := s.deductGold(ctx, charID, 10)
		if !paid {
			return char, "onSystemMidMsg", []interface{}{"Không đủ Vàng."}
		}
		cur := intFromMap(hfl, "lltItem", happyFrontLineGrandPool[0])
		next := happyFrontLineGrandPool[0]
		for i, itemID := range happyFrontLineGrandPool {
			if itemID == cur {
				next = happyFrontLineGrandPool[(i+1)%len(happyFrontLineGrandPool)]
				break
			}
		}
		hfl["lltItem"] = next
		s.saveState(ctx, charID, st)
		return char, "onHappyFrontLineFresh", []interface{}{next}
	}

	odds, evens := happyFrontLineUnlitPools(hfl)
	if typeNum == 3 && len(odds) == 0 {
		return nil, "onHappyFrontLineNoThisNum", []interface{}{1}
	}
	if typeNum == 4 && len(evens) == 0 {
		return nil, "onHappyFrontLineNoThisNum", []interface{}{2}
	}
	if len(odds)+len(evens) == 0 {
		return nil, "onSystemMidMsg", []interface{}{"Tất cả ô đã được thắp sáng."}
	}

	cost := int64(15)
	switch typeNum {
	case 2:
		cost = int64(20 + len(lit))
	case 3, 4:
		cost = 25
	}
	char, paid := s.deductGold(ctx, charID, cost)
	if !paid {
		return char, "onSystemMidMsg", []interface{}{"Không đủ Vàng."}
	}

	grid := mapFromState(hfl, "allGrid")
	var drawn int
	switch typeNum {
	case 2:
		unlitPos := make([]int, 0, 25)
		for pos := 1; pos <= 25; pos++ {
			if !boolFromMap(lit, itoa(pos), false) {
				unlitPos = append(unlitPos, pos)
			}
		}
		chosen := unlitPos[s.randInt(len(unlitPos))]
		drawn = intFromMap(grid, itoa(chosen), 0)
	case 3:
		drawn = s.randInt(50)*2 + 1
	case 4:
		drawn = s.randInt(50) * 2
	default:
		drawn = s.randInt(100)
	}

	matchedPos := 0
	for pos := 1; pos <= 25; pos++ {
		k := itoa(pos)
		if !boolFromMap(lit, k, false) && intFromMap(grid, k, -1) == drawn {
			lit[k] = true
			matchedPos = pos
			break
		}
	}
	hfl["lastNum"] = drawn
	hfl["hadGridNum"] = len(lit)
	if matchedPos > 0 {
		s.grantCompletedBingoLines(ctx, charID, hfl)
	}
	s.saveState(ctx, charID, st)
	return char, "freshHappyFrontLineNum", []interface{}{matchedPos, drawn, len(lit)}
}
