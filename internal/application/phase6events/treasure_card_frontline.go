// TreasureBowl (3 RPCs), ExtractCard (2 RPCs), plus 3 infra stub replacements.
package phase6events

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

const (
	treasureBowlFirstItem = 4724
	treasureBowlOffers    = 6
	treasureBowlGold      = 20
)

func (s *Service) TreasureOffer(idx int) (int, int64, bool) {
	if idx < 0 || idx >= treasureBowlOffers {
		return 0, 0, false
	}
	return treasureBowlFirstItem + idx, treasureBowlGold, true
}

func (s *Service) InitTreasureBowlWithList(_ context.Context) map[string]interface{} {
	now := s.nowFn().UnixMilli()
	rconf := map[string]interface{}{}
	tconf := map[string]interface{}{}
	for i := 0; i < treasureBowlOffers; i++ {
		rconf[itoa(i)] = map[string]interface{}{"idx": itoa(i), "tid": 29, "iid": treasureBowlFirstItem + i}
		tconf[itoa(i)] = map[string]interface{}{
			"i": itoa(i), "tid": 29, "iid": treasureBowlFirstItem + i, "p": 0, "g": treasureBowlGold, "r": 10, "sq": i + 1, "b": 1, "q": 3,
		}
	}
	return map[string]interface{}{
		"uTime": now,
		"rft":   now + 3600000,
		"fm":    20,
		"ft":    5,
		"fmt":   "g",
		"cf":    1,
		"rconf": rconf,
		"tconf": tconf,
	}
}

func (s *Service) FreshCharTreasureBowl(ctx context.Context, charID int64, _ int64) (*domainchar.Character, map[string]interface{}) {
	o := s.open(ctx, charID)
	if !o.pay(20) || !o.commit() {
		return o.char, map[string]interface{}{
			"type": 0,
			"info": map[string]interface{}{},
		}
	}
	full := s.InitTreasureBowlWithList(ctx)
	return o.char, map[string]interface{}{
		"type": 1,
		"info": full["rconf"],
	}
}

func (s *Service) InitTreasureBowlMsgArr(ctx context.Context) []interface{} {
	out := []interface{}{}
	if s.eventRepo == nil {
		return out
	}
	rows, err := s.eventRepo.ListEventBroadcasts(ctx, "treasurebowl", 10)
	if err != nil {
		return out
	}
	for _, r := range rows {
		out = append(out, map[string]interface{}{
			"c":    r.CharacterID,
			"name": r.CharName,
			"ti":   r.TI,
			"ii":   r.II,
			"cl":   r.CL,
		})
	}
	return out
}

func (s *Service) BuyTreasureBowl(ctx context.Context, charID int64, idx int) (*domainchar.Character, map[string]interface{}) {
	itemID, gold, ok := s.TreasureOffer(idx)
	if !ok {
		return nil, map[string]interface{}{"type": 0, "iid": 0}
	}
	o := s.open(ctx, charID)
	o.give(itemID, 1)
	if !o.pay(gold) || !o.commit() {
		return o.char, map[string]interface{}{"type": 0, "iid": 0}
	}
	if s.eventRepo != nil {
		_, _ = s.eventRepo.AddEventBroadcast(ctx, "treasurebowl", charID, o.char.Name, 29, itemID, 1, 3, 20, 3)
	}
	return o.char, map[string]interface{}{"type": 1, "idx": idx, "iid": itemID}
}

var extractCardRule = map[string]interface{}{
	"1":  "Phúc",
	"2":  "Lộc",
	"3":  "Thọ",
	"4":  "Khang",
	"5":  "Ninh",
	"6":  "An",
	"7":  "Hòa",
	"8":  "Thịnh",
	"9":  "Tân",
	"10": "Xuân",
	"11": "Đắc",
	"12": "Ý",
	"13": "Vạn",
	"14": "Sự",
	"15": "Như",
	"16": "Tâm",
	"17": "Đại",
	"18": "Cát",
}

type extractCardAwardSpec struct {
	ItemID int
	Qty    int
	Limit  int
	Tips   string
}

var extractCardAwardCatalog = map[int]map[int]extractCardAwardSpec{
	0: {
		1: {ItemID: 4724, Qty: 1, Limit: 3, Tips: "Quà Lật Chữ bậc 1"},
		2: {ItemID: 4725, Qty: 1, Limit: 3, Tips: "Quà Lật Chữ bậc 1"},
	},
	1: {
		1: {ItemID: 4753, Qty: 1, Limit: 2, Tips: "Quà Lật Chữ bậc 2"},
	},
	2: {
		1: {ItemID: 4726, Qty: 1, Limit: 2, Tips: "Quà Lật Chữ bậc 3"},
	},
	3: {
		1: {ItemID: 5262, Qty: 1, Limit: 1, Tips: "Quà Đại Cát Lật Chữ"},
	},
}

func (s *Service) ensureExtractCard(st map[string]interface{}) map[string]interface{} {
	ec := mapFromState(st, "extractCard")
	today := s.todayKey()
	if stringFromMap(ec, "dayKey") != today {
		ec["dayKey"] = today
		ec["left"] = 10
		ec["drawn"] = 0
		ec["freeUsed"] = 0
		ec["chars"] = map[string]interface{}{}
		ec["awardClaimed"] = map[string]interface{}{}
		ec["awardCounts"] = map[string]interface{}{}
	}
	if _, ok := ec["chars"].(map[string]interface{}); !ok {
		ec["chars"] = map[string]interface{}{}
	}
	if _, ok := ec["awardCounts"].(map[string]interface{}); !ok {
		ec["awardCounts"] = map[string]interface{}{}
	}
	return ec
}

func (s *Service) buildExtractCardFlag(ec map[string]interface{}) map[string]interface{} {
	today := s.todayKey()
	return map[string]interface{}{
		"free": map[string]interface{}{
			"day": today,
			"num": intFromMap(ec, "freeUsed", 0),
		},
		"data": mapFromState(ec, "chars"),
	}
}

func (s *Service) buildExtractCardAwardMap(ec map[string]interface{}) map[string]interface{} {
	today := s.todayKey()
	counts := mapFromState(ec, "awardCounts")
	out := map[string]interface{}{}
	for lvl := 0; lvl <= 3; lvl++ {
		tier := extractCardAwardCatalog[lvl]
		tierOut := map[string]interface{}{}
		for aid, spec := range tier {
			key := itoa(lvl) + "_" + itoa(aid)
			tierOut[itoa(aid)] = map[string]interface{}{
				"award":    spec.ItemID,
				"awardNum": spec.Qty,
				"limit":    spec.Limit,
				"dbuy":     intFromMap(counts, key, 0),
				"date":     today,
				"tips":     spec.Tips,
			}
		}
		out[itoa(lvl)] = tierOut
	}
	return out
}

func (s *Service) buildExtractCardConfig() map[string]interface{} {
	return map[string]interface{}{
		"key":       "1",
		"str_up":    []interface{}{1, 2, 3, 4},
		"str_down":  []interface{}{5, 6, 7, 8},
		"str_left":  []interface{}{9, 10, 11, 12, 13},
		"str_right": []interface{}{14, 15, 16, 17, 18},
	}
}

func (s *Service) ExtractCardActivityExtract(ctx context.Context, charID int64, index int) (*domainchar.Character, map[string]interface{}) {
	if index < 0 {
		index = 0
	}
	o := s.open(ctx, charID)
	ec := s.ensureExtractCard(o.state)
	left := intFromMap(ec, "left", 10)
	if left <= 0 {
		return nil, map[string]interface{}{
			"gid":   0,
			"type":  0,
			"left":  0,
			"index": index,
		}
	}
	refused := map[string]interface{}{
		"gid":   0,
		"type":  0,
		"left":  left,
		"index": index,
	}
	freeUsed := intFromMap(ec, "freeUsed", 0)
	if freeUsed < 1 {
		ec["freeUsed"] = freeUsed + 1
	} else if !o.pay(20) {
		return o.char, refused
	}
	gid := (index % 18) + 1
	chars := mapFromState(ec, "chars")
	gidKey := itoa(gid)
	chars[gidKey] = intFromMap(chars, gidKey, 0) + 1
	left--
	ec["left"] = left
	ec["drawn"] = intFromMap(ec, "drawn", 0) + 1
	if !o.commit() {
		return o.char, refused
	}
	return o.who(), map[string]interface{}{
		"gid":   gid,
		"type":  1,
		"left":  left,
		"index": index,
		"flag":  s.buildExtractCardFlag(ec),
	}
}

func (s *Service) ExtractCardActivityGetAward(ctx context.Context, charID int64, lvl, awardID int) (*domainchar.Character, map[string]interface{}) {
	o := s.open(ctx, charID)
	ec := s.ensureExtractCard(o.state)
	flagObj := s.buildExtractCardFlag(ec)
	awardMap := s.buildExtractCardAwardMap(ec)
	tier, ok := extractCardAwardCatalog[lvl]
	if !ok {
		return nil, map[string]interface{}{"type": 0, "flag": false, "data": flagObj, "award": awardMap}
	}
	spec, ok := tier[awardID]
	if !ok {
		return nil, map[string]interface{}{"type": 0, "flag": false, "data": flagObj, "award": awardMap}
	}
	if intFromMap(ec, "drawn", 0) < lvl {
		return nil, map[string]interface{}{"type": 0, "flag": false, "data": flagObj, "award": awardMap}
	}
	counts := mapFromState(ec, "awardCounts")
	key := itoa(lvl) + "_" + itoa(awardID)
	cur := intFromMap(counts, key, 0)
	if cur >= spec.Limit {
		return nil, map[string]interface{}{"type": 0, "flag": false, "data": flagObj, "award": awardMap}
	}
	counts[key] = cur + 1
	o.give(spec.ItemID, spec.Qty)
	o.earn(20000, 15000, 0, 0)
	if !o.commit() {
		ec = s.ensureExtractCard(o.state)
		return o.char, map[string]interface{}{"type": 0, "flag": false, "data": s.buildExtractCardFlag(ec), "award": s.buildExtractCardAwardMap(ec)}
	}
	return o.char, map[string]interface{}{
		"flag":  true,
		"data":  s.buildExtractCardFlag(ec),
		"award": s.buildExtractCardAwardMap(ec),
	}
}

func (s *Service) GetDailyOnlineAct(ctx context.Context, charID int64) int {
	st := s.loadState(ctx, charID)
	if stringFromMap(st, "onlineActDay") != s.todayKey() {
		return 15
	}
	return 0
}

func (s *Service) GetActivityInfo(ctx context.Context) []interface{} {
	if s.activityList != nil {
		if list, err := s.activityList.BuildStartedActList(ctx); err == nil && len(list) > 0 {
			return list
		}
	}
	return []interface{}{}
}

func (s *Service) Product(_ context.Context) bool {
	return false
}
