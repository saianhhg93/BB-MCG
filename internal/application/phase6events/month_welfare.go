// MonthWelfare (9 RPCs) shop, daily gain, welfare bag, and turntable logic.
package phase6events

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

var monthWelfarePool = []int{4724, 4725, 4726, 4753, 5262, 5357}

func (s *Service) ensureMonthWelfare(st map[string]interface{}) map[string]interface{} {
	mw := mapFromState(st, "monthWelfare")
	if mw["monthKey"] != s.monthKey() {
		mw["monthKey"] = s.monthKey()
		mw["zpnum"] = 5
		mw["keynum"] = 3
		mw["bag"] = []interface{}{}
		mw["xg"] = map[string]interface{}{}
		mw["gained"] = false
		mw["totalCost"] = 0
	}
	return mw
}

func decodeBag(raw interface{}) []interface{} {
	if arr, ok := raw.([]interface{}); ok {
		return arr
	}
	return []interface{}{}
}

func (s *Service) buildMonthWelfareZK(mw map[string]interface{}) map[string]interface{} {
	xgMap := mapFromState(mw, "xg")
	xgArr := make([]interface{}, 0, len(xgMap))
	for k, v := range xgMap {
		xgArr = append(xgArr, map[string]interface{}{"iid": intFromAny(k, 0), "num": intFromAny(v, 0)})
	}
	return map[string]interface{}{
		"zpnum":  intFromMap(mw, "zpnum", 5),
		"Keynum": intFromMap(mw, "keynum", 3),
		"zk":     map[string]interface{}{"XY": 8, "JP": 8, "CZ": 8},
		"xgnum":  xgArr,
	}
}

func isMonthWelfareItemValid(iid int) bool {
	for _, allowed := range monthWelfarePool {
		if allowed == iid {
			return true
		}
	}
	return false
}

func (s *Service) BuyMonthWelfareItem(ctx context.Context, charID int64, iid int) (*domainchar.Character, map[string]interface{}, int) {
	if !isMonthWelfareItemValid(iid) {
		return nil, map[string]interface{}{"iid": iid, "num": 0}, 0
	}
	o := s.open(ctx, charID)
	mw := s.ensureMonthWelfare(o.state)
	xg := mapFromState(mw, "xg")
	count := intFromMap(xg, itoa(iid), 0)
	if count >= 10 {
		return nil, map[string]interface{}{"iid": iid, "num": count}, 0
	}
	if !o.pay(80) {
		return o.char, map[string]interface{}{"iid": iid, "num": count}, 0
	}
	xg[itoa(iid)] = count + 1
	o.give(iid, 1)
	if !o.commit() {
		return o.char, map[string]interface{}{"iid": iid, "num": count}, 0
	}
	return o.char, map[string]interface{}{"iid": iid, "num": count + 1}, 1
}

func (s *Service) GainMonthlyWelfare(ctx context.Context, charID int64) (*domainchar.Character, int) {
	o := s.open(ctx, charID)
	mw := s.ensureMonthWelfare(o.state)
	if boolFromMap(mw, "gained", false) {
		return nil, 2
	}
	mw["gained"] = true
	o.earn(50000, 50000, 0, 0)
	if !o.commit() {
		return o.char, 1
	}
	return o.char, 0
}

func (s *Service) GetMonthWelfareBag(ctx context.Context, charID int64) []interface{} {
	st := s.loadState(ctx, charID)
	mw := s.ensureMonthWelfare(st)
	return decodeBag(mw["bag"])
}

func (s *Service) GetAllMonthWelfareItem(ctx context.Context, charID int64) []interface{} {
	o := s.open(ctx, charID)
	mw := s.ensureMonthWelfare(o.state)
	for _, entry := range decodeBag(mw["bag"]) {
		giveBagEntry(o, entry)
	}
	mw["bag"] = []interface{}{}
	o.commit()
	return decodeBag(s.ensureMonthWelfare(o.state)["bag"])
}

func giveBagEntry(o *order, entry interface{}) {
	if m, ok := entry.(map[string]interface{}); ok {
		o.give(intFromMap(mapFromState(m, "item"), "iid", 0), intFromMap(m, "n", 1))
	}
}

func (s *Service) GetSingleMonthWelfareItem(ctx context.Context, charID int64, slotIdx int) []interface{} {
	o := s.open(ctx, charID)
	mw := s.ensureMonthWelfare(o.state)
	bag := decodeBag(mw["bag"])
	if slotIdx < 0 || slotIdx >= len(bag) {
		return bag
	}
	giveBagEntry(o, bag[slotIdx])
	mw["bag"] = append(bag[:slotIdx], bag[slotIdx+1:]...)
	o.commit()
	return decodeBag(s.ensureMonthWelfare(o.state)["bag"])
}

func (s *Service) MonthWelfareBagSort(ctx context.Context, charID int64) []interface{} {
	st := s.loadState(ctx, charID)
	mw := s.ensureMonthWelfare(st)
	bag := decodeBag(mw["bag"])
	cleaned := make([]interface{}, 0, len(bag))
	for _, e := range bag {
		if e != nil {
			cleaned = append(cleaned, e)
		}
	}
	mw["bag"] = cleaned
	s.saveState(ctx, charID, st)
	return cleaned
}

func (s *Service) GetMonthWelfareZK(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	mw := s.ensureMonthWelfare(st)
	s.saveState(ctx, charID, st)
	return s.buildMonthWelfareZK(mw)
}

func (s *Service) PlayMonthWelfareTurnTable(ctx context.Context, charID int64, count int) (map[string]interface{}, map[string]interface{}, []interface{}, []interface{}) {
	if count <= 0 {
		count = 1
	}
	if count > 20 {
		count = 20
	}
	o := s.open(ctx, charID)
	mw := s.ensureMonthWelfare(o.state)
	spins := intFromMap(mw, "zpnum", 5)
	if spins < count {
		return nil, s.buildMonthWelfareZK(mw), nil, nil
	}
	bag := decodeBag(mw["bag"])
	lastIID := monthWelfarePool[0]
	bcast := make([]interface{}, 0, count)
	for i := 0; i < count; i++ {
		lastIID = monthWelfarePool[s.randInt(len(monthWelfarePool))]
		bag = append(bag, map[string]interface{}{
			"item": map[string]interface{}{"iid": lastIID, "b": 1},
			"n":    1,
			"iid":  lastIID,
		})
		bcast = append(bcast, map[string]interface{}{"haditem": map[string]interface{}{"iid": lastIID}})
	}
	mw["zpnum"] = spins - count
	mw["bag"] = bag
	if !o.commit() {
		return nil, s.buildMonthWelfareZK(s.ensureMonthWelfare(o.state)), nil, nil
	}
	return map[string]interface{}{"iid": lastIID}, s.buildMonthWelfareZK(mw), bcast, bag
}
