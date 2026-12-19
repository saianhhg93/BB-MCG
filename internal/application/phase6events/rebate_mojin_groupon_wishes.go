// RebateEveryday (2 RPCs), MoJin (3 RPCs), Groupon (2 RPCs), and Qx/VDAY Wishes (4 RPCs) logic.
package phase6events

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

type rebateCatalogEntry struct {
	ItemID int
	Qty    int
	Cost   int
}

var rebateEverydayCatalog = map[int]rebateCatalogEntry{
	4724: {ItemID: 4724, Qty: 1, Cost: 100},
	4725: {ItemID: 4725, Qty: 1, Cost: 200},
	4753: {ItemID: 4753, Qty: 1, Cost: 300},
	4674: {ItemID: 4674, Qty: 2, Cost: 150},
}

func (s *Service) GetRebateEveryday(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	rb := mapFromState(st, "rebate")
	if rb["dayKey"] != s.todayKey() {
		rb["dayKey"] = s.todayKey()
		rb["flag"] = 0
		s.saveState(ctx, charID, st)
	}
	c := s.loadChar(ctx, charID)
	exp := 0
	if c != nil {
		exp, _ = c.GetGameCurrencyTotal(domainchar.CurrencyRebatePoint)
	}
	return map[string]interface{}{
		"data": map[string]interface{}{
			"flag": intFromMap(rb, "flag", 0),
			"day":  s.todayKey(),
		},
		"exp": exp,
	}
}

func (s *Service) BuyRebateEverydayItem(ctx context.Context, charID int64, iid int) (*domainchar.Character, int, bool) {
	entry, ok := rebateEverydayCatalog[iid]
	if !ok {
		c := s.loadChar(ctx, charID)
		exp := 0
		if c != nil {
			exp, _ = c.GetGameCurrencyTotal(domainchar.CurrencyRebatePoint)
		}
		return c, exp, false
	}
	c := s.loadChar(ctx, charID)
	if c == nil {
		return nil, 0, false
	}
	if err := c.DeductCurrency(domainchar.CurrencyRebatePoint, entry.Cost); err != nil {
		exp, _ := c.GetGameCurrencyTotal(domainchar.CurrencyRebatePoint)
		return c, exp, false
	}
	if err := s.charRepo.Update(ctx, c); err != nil {
		exp, _ := c.GetGameCurrencyTotal(domainchar.CurrencyRebatePoint)
		return c, exp, false
	}
	st := s.loadState(ctx, charID)
	rb := mapFromState(st, "rebate")
	rb["flag"] = 1
	rb["dayKey"] = s.todayKey()
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, entry.ItemID, entry.Qty)
	exp, _ := c.GetGameCurrencyTotal(domainchar.CurrencyRebatePoint)
	return c, exp, true
}

func (s *Service) ensureMoJin(st map[string]interface{}) map[string]interface{} {
	mj := mapFromState(st, "mojin")
	if mj["init"] == nil {
		mj["init"] = true
		mj["itemA"] = []interface{}{0, 0}
		mj["itemB"] = []interface{}{0, 0, 0}
		mj["itemC"] = []interface{}{0, 0, 0, 0}
		mj["interNum"] = 300
	}
	return mj
}

func (s *Service) mojinStatePayload(mj map[string]interface{}) map[string]interface{} {
	now := s.nowFn().UnixMilli()
	return map[string]interface{}{
		"conf": map[string]interface{}{
			"luckybox":  []int{100, 200, 300},
			"numA":      []int{50, 50},
			"numB":      []int{80, 80, 80},
			"numC":      []int{100, 100, 100, 100},
			"numXH":     150,
			"numXXF":    200,
			"numMLXT":   300,
			"payNumOne": 100,
			"start":     now - 86400000,
			"end":       now + 86400000*14,
		},
		"data": map[string]interface{}{
			"itemA":    mj["itemA"],
			"itemB":    mj["itemB"],
			"itemC":    mj["itemC"],
			"interNum": intFromMap(mj, "interNum", 0),
		},
	}
}

func decArraySlot(raw interface{}, idx int) ([]interface{}, bool) {
	arr, _ := raw.([]interface{})
	if idx < 0 || idx >= len(arr) || intFromAny(arr[idx], 0) < 1 {
		return arr, false
	}
	arr[idx] = intFromAny(arr[idx], 0) - 1
	return arr, true
}

func incArraySlot(raw interface{}, idx, delta int) []interface{} {
	arr, _ := raw.([]interface{})
	if idx < 0 || idx >= len(arr) {
		return arr
	}
	arr[idx] = intFromAny(arr[idx], 0) + delta
	return arr
}

func decAllArraySlots(raw interface{}) ([]interface{}, bool) {
	arr, _ := raw.([]interface{})
	if len(arr) == 0 {
		return arr, false
	}
	for _, v := range arr {
		if intFromAny(v, 0) < 1 {
			return arr, false
		}
	}
	for i := range arr {
		arr[i] = intFromAny(arr[i], 0) - 1
	}
	return arr, true
}

var (
	mojinChipGoldA = []int{50, 50}
	mojinChipGoldB = []int{80, 80, 80}
	mojinChipGoldC = []int{100, 100, 100, 100}
)

func (s *Service) ExchangeMoJinChip(ctx context.Context, charID int64, reqType int) (*domainchar.Character, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	mj := s.ensureMoJin(st)
	set := reqType / 10
	idx := reqType % 10
	var ok bool
	goldGain := 0
	switch set {
	case 0:
		if idx >= 0 && idx < len(mojinChipGoldA) {
			mj["itemA"], ok = decArraySlot(mj["itemA"], idx)
			goldGain = mojinChipGoldA[idx]
		}
	case 1:
		if idx >= 0 && idx < len(mojinChipGoldB) {
			mj["itemB"], ok = decArraySlot(mj["itemB"], idx)
			goldGain = mojinChipGoldB[idx]
		}
	case 2:
		if idx >= 0 && idx < len(mojinChipGoldC) {
			mj["itemC"], ok = decArraySlot(mj["itemC"], idx)
			goldGain = mojinChipGoldC[idx]
		}
	}
	var char *domainchar.Character
	if ok && goldGain > 0 {
		s.saveState(ctx, charID, st)
		char = s.grantGold(ctx, charID, int64(goldGain))
	}
	return char, s.mojinStatePayload(mj)
}

func (s *Service) ExchangeMoJinChipGroup(ctx context.Context, charID int64, groupType int) (*domainchar.Character, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	mj := s.ensureMoJin(st)
	var ok bool
	goldGain := 0
	switch groupType {
	case 0:
		mj["itemA"], ok = decAllArraySlots(mj["itemA"])
		goldGain = 150
	case 1:
		mj["itemB"], ok = decAllArraySlots(mj["itemB"])
		goldGain = 200
	case 2:
		mj["itemC"], ok = decAllArraySlots(mj["itemC"])
		goldGain = 300
	}
	var char *domainchar.Character
	if ok {
		s.saveState(ctx, charID, st)
		char = s.grantGold(ctx, charID, int64(goldGain))
	}
	return char, s.mojinStatePayload(mj)
}

func (s *Service) GetMoJinLuckyBox(ctx context.Context, charID int64, boxType int) (*domainchar.Character, map[string]interface{}) {
	if boxType < 0 || boxType > 2 {
		boxType = 0
	}
	costs := [3]int{100, 200, 300}
	cost := costs[boxType]
	st := s.loadState(ctx, charID)
	mj := s.ensureMoJin(st)
	interNum := intFromMap(mj, "interNum", 0)
	if interNum >= cost {
		mj["interNum"] = interNum - cost
		switch boxType {
		case 0:
			mj["itemA"] = incArraySlot(mj["itemA"], s.randInt(2), 1)
		case 1:
			mj["itemB"] = incArraySlot(mj["itemB"], s.randInt(3), 1)
		case 2:
			mj["itemC"] = incArraySlot(mj["itemC"], s.randInt(4), 1)
		}
		s.saveState(ctx, charID, st)
	}
	return s.loadChar(ctx, charID), s.mojinStatePayload(mj)
}

var grouponCatalog = map[int]struct {
	ItemID int
	Price  int64
}{
	1: {ItemID: 4724, Price: 100},
	2: {ItemID: 4725, Price: 200},
	3: {ItemID: 4753, Price: 300},
}

func (s *Service) grouponCountMap() map[string]interface{} {
	s.memMu.Lock()
	defer s.memMu.Unlock()
	out := map[string]interface{}{}
	for _, id := range []int{1, 2, 3} {
		out[itoa(id)] = s.grouponCounts[id]
	}
	return out
}

func (s *Service) BuyGroupon(ctx context.Context, charID int64, pkgID int) (*domainchar.Character, map[string]interface{}, bool) {
	spec, ok := grouponCatalog[pkgID]
	if !ok {
		return nil, s.grouponCountMap(), false
	}
	char, paid := s.deductGold(ctx, charID, spec.Price)
	if !paid {
		return char, s.grouponCountMap(), false
	}
	st := s.loadState(ctx, charID)
	gp := mapFromState(st, "groupon")
	bought := mapFromState(gp, "bought")
	bought[itoa(pkgID)] = intFromMap(bought, itoa(pkgID), 0) + 1
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, spec.ItemID, 1)
	s.memMu.Lock()
	if s.grouponCounts == nil {
		s.grouponCounts = make(map[int]int)
	}
	s.grouponCounts[pkgID]++
	s.memMu.Unlock()
	return char, s.grouponCountMap(), true
}

func (s *Service) GetAllGrouponGift(ctx context.Context, charID int64) (*domainchar.Character, string) {
	st := s.loadState(ctx, charID)
	gp := mapFromState(st, "groupon")
	if stringFromMap(gp, "giftDay") == s.todayKey() {
		return nil, "Bạn đã nhận gói quà Đoàn Mua hôm nay rồi."
	}
	gp["giftDay"] = s.todayKey()
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4724, 1)
	c := s.grantRewards(ctx, charID, 25000, 15000, 0, 0)
	return c, "Nhận quà Đoàn Mua thành công!"
}

func (s *Service) GetGrouponMoney(ctx context.Context, charID int64) (*domainchar.Character, string) {
	st := s.loadState(ctx, charID)
	gp := mapFromState(st, "groupon")
	if stringFromMap(gp, "moneyDay") == s.todayKey() {
		return nil, "Bạn đã nhận hoàn trả Đoàn Mua hôm nay rồi."
	}
	gp["moneyDay"] = s.todayKey()
	s.saveState(ctx, charID, st)
	c := s.grantRewards(ctx, charID, 40000, 0, 0, 0)
	return c, "Đã nhận hoàn trả Bạc khóa Đoàn Mua!"
}

func (s *Service) AddQxWish(ctx context.Context, charID int64, wishType int, sname, rname, words string, color int64) map[string]interface{} {
	if len(rname) > 24 {
		rname = rname[:24]
	}
	if len(words) > 120 {
		words = words[:120]
	}
	if s.eventRepo != nil && charID > 0 {
		_, _ = s.eventRepo.AddEventWish(ctx, "qx", charID, sname, rname, words, color)
	}
	return map[string]interface{}{
		"type":  wishType,
		"words": words,
		"sname": sname,
		"rname": rname,
		"color": color,
		"flag":  true,
	}
}

func (s *Service) CheckEmptyBagNumWhenQxWish(_ context.Context, wishType int) map[string]interface{} {
	return map[string]interface{}{
		"f":    true,
		"type": wishType,
	}
}

func (s *Service) GetQxWishes(ctx context.Context) []interface{} {
	out := []interface{}{}
	if s.eventRepo == nil {
		return out
	}
	rows, err := s.eventRepo.ListEventWishes(ctx, "qx", 50)
	if err != nil {
		return out
	}
	for _, r := range rows {
		out = append(out, map[string]interface{}{
			"type":  1,
			"words": r.Words,
			"sname": r.SName,
			"rname": r.RName,
			"color": r.Color,
			"flag":  true,
		})
	}
	return out
}

func (s *Service) GetVDAYWishes(ctx context.Context) []interface{} {
	out := []interface{}{}
	if s.eventRepo == nil {
		return out
	}
	rows, err := s.eventRepo.ListEventWishes(ctx, "vday", 50)
	if err != nil {
		return out
	}
	for _, r := range rows {
		out = append(out, map[string]interface{}{
			"cid":        r.CharacterID,
			"name":       r.SName,
			"targetName": r.RName,
			"wish":       r.Words,
			"type":       1,
		})
	}
	return out
}
