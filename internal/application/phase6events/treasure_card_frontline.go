// TreasureBowl (3 RPCs), ExtractCard (2 RPCs), plus 3 infra stub replacements.
package phase6events

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

func (s *Service) InitTreasureBowlWithList(_ context.Context) map[string]interface{} {
	now := s.nowFn().UnixMilli()
	rconf := map[string]interface{}{}
	tconf := map[string]interface{}{}
	for i := 0; i < 6; i++ {
		rconf[itoa(i)] = map[string]interface{}{"idx": itoa(i), "tid": 29, "iid": 4724 + i}
		tconf[itoa(i)] = map[string]interface{}{
			"i": itoa(i), "tid": 29, "iid": 4724 + i, "p": 100, "g": 20, "r": 10, "sq": i + 1, "b": 1, "q": 3,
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
	char, paid := s.deductGold(ctx, charID, 20)
	if !paid {
		return char, map[string]interface{}{
			"type": 0,
			"info": map[string]interface{}{},
		}
	}
	full := s.InitTreasureBowlWithList(ctx)
	return char, map[string]interface{}{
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
	if idx < 0 || idx > 5 {
		return nil, map[string]interface{}{"type": 0, "iid": 0}
	}
	char, paid := s.deductGold(ctx, charID, 20)
	if !paid {
		return char, map[string]interface{}{"type": 0, "iid": 0}
	}
	itemID := 4724 + idx
	s.grantItem(ctx, charID, itemID, 1)
	if s.eventRepo != nil && char != nil {
		_, _ = s.eventRepo.AddEventBroadcast(ctx, "treasurebowl", charID, char.Name, 29, itemID, 1, 3, 20, 3)
	}
	return char, map[string]interface{}{"type": 1, "idx": idx, "iid": itemID}
}

func (s *Service) ensureExtractCard(st map[string]interface{}) map[string]interface{} {
	ec := mapFromState(st, "extractCard")
	today := s.todayKey()
	if stringFromMap(ec, "dayKey") != today {
		ec["dayKey"] = today
		ec["left"] = 10
		ec["drawn"] = 0
		ec["awardClaimed"] = map[string]interface{}{}
	}
	return ec
}

func (s *Service) ExtractCardActivityExtract(ctx context.Context, charID int64, index int) (*domainchar.Character, map[string]interface{}) {
	if index < 0 {
		index = 0
	}
	st := s.loadState(ctx, charID)
	ec := s.ensureExtractCard(st)
	left := intFromMap(ec, "left", 10)
	if left <= 0 {
		return nil, map[string]interface{}{
			"gid":   0,
			"type":  0,
			"left":  0,
			"index": index,
		}
	}
	char, paid := s.deductGold(ctx, charID, 20)
	if !paid {
		return char, map[string]interface{}{
			"gid":   0,
			"type":  0,
			"left":  left,
			"index": index,
		}
	}
	left--
	ec["left"] = left
	ec["drawn"] = intFromMap(ec, "drawn", 0) + 1
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4724+(index%5), 1)
	return char, map[string]interface{}{
		"gid":   4724 + (index % 5),
		"type":  1,
		"left":  left,
		"index": index,
	}
}

func (s *Service) ExtractCardActivityGetAward(ctx context.Context, charID int64, lvl, awardID int) (*domainchar.Character, map[string]interface{}) {
	if lvl < 1 || lvl > 10 || awardID < 1 || awardID > 10 {
		return nil, map[string]interface{}{"type": 0, "award": map[string]interface{}{}}
	}
	st := s.loadState(ctx, charID)
	ec := s.ensureExtractCard(st)
	if intFromMap(ec, "drawn", 0) < lvl {
		return nil, map[string]interface{}{"type": 0, "flag": false, "award": map[string]interface{}{}}
	}
	claimed := mapFromState(ec, "awardClaimed")
	key := itoa(lvl) + "_" + itoa(awardID)
	if boolFromMap(claimed, key, false) {
		return nil, map[string]interface{}{"type": 1, "award": map[string]interface{}{}}
	}
	claimed[key] = true
	s.saveState(ctx, charID, st)
	s.grantItem(ctx, charID, 4753, 1)
	c := s.grantRewards(ctx, charID, 20000, 15000, 0, 0)
	return c, map[string]interface{}{
		"flag":  true,
		"data":  ec,
		"award": map[string]interface{}{"itemId": 4753, "num": 1},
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
