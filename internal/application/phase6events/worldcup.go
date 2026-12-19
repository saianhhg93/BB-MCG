// WorldCup seasonal event state, betting, free points, gold conversion, and rankings (ID 47).
package phase6events

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

func (s *Service) ensureWorldCup(st map[string]interface{}) map[string]interface{} {
	wc := mapFromState(st, "worldCup")
	if wc["init"] == nil {
		wc["init"] = true
		wc["points"] = 0
		wc["freeDay"] = ""
		wc["bets"] = map[string]interface{}{}
		wc["score"] = map[string]interface{}{"8": 0, "9": 0}
	}
	return wc
}

func (s *Service) InitWorldCupPanelData(ctx context.Context, charID int64) (map[string]interface{}, map[string]interface{}, map[string]interface{}, map[string]interface{}, map[string]interface{}, map[string]interface{}, string, map[string]interface{}) {
	st := s.loadState(ctx, charID)
	wc := s.ensureWorldCup(st)
	timeGoldLimit := map[string]interface{}{"limit": 1000, "min": 10}
	odds := map[string]interface{}{"1": 2.0, "2": 2.5, "3": 1.8}
	matchList := map[string]interface{}{
		"1": map[string]interface{}{"id": 1, "teamA": "A1", "teamB": "A2", "state": 1},
		"2": map[string]interface{}{"id": 2, "teamA": "B1", "teamB": "B2", "state": 1},
	}
	scoreMap := mapFromState(wc, "score")
	groupObj := map[string]interface{}{
		"A": []interface{}{"A1", "A2"},
		"B": []interface{}{"B1", "B2"},
	}
	requireObj := map[string]interface{}{"minPoint": 10}
	flagObj := map[string]interface{}{
		"points":  intFromMap(wc, "points", 0),
		"freeDay": stringFromMap(wc, "freeDay"),
		"bets":    mapFromState(wc, "bets"),
	}
	return timeGoldLimit, odds, matchList, scoreMap, groupObj, requireObj, "1", flagObj
}

func (s *Service) GetWorldCupRank(ctx context.Context, _ int64) ([]interface{}, string) {
	out := []interface{}{}
	if s.rankingRepo != nil {
		if rows, err := s.rankingRepo.ListCharacterRankings(ctx, "level", 10); err == nil {
			for _, r := range rows {
				out = append(out, map[string]interface{}{
					"rank":  r.Rank,
					"cid":   r.CharacterID,
					"name":  r.Name,
					"score": r.Score,
				})
			}
		}
	}
	return out, "1"
}

func (s *Service) GetWorldCupFreePoint(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadState(ctx, charID)
	wc := s.ensureWorldCup(st)
	today := s.todayKey()
	if stringFromMap(wc, "freeDay") != today {
		wc["freeDay"] = today
		wc["points"] = intFromMap(wc, "points", 0) + 10
		s.saveState(ctx, charID, st)
	}
	return map[string]interface{}{
		"points":  intFromMap(wc, "points", 0),
		"freeDay": stringFromMap(wc, "freeDay"),
		"bets":    mapFromState(wc, "bets"),
	}
}

func (s *Service) UpdateCharWorldCupData(ctx context.Context, charID int64, matchID int, amount int) map[string]interface{} {
	if matchID <= 0 {
		matchID = 1
	}
	if amount <= 0 {
		amount = 10
	}
	st := s.loadState(ctx, charID)
	wc := s.ensureWorldCup(st)
	pts := intFromMap(wc, "points", 0)
	if pts >= amount {
		wc["points"] = pts - amount
		bets := mapFromState(wc, "bets")
		k := itoa(matchID)
		bets[k] = intFromMap(bets, k, 0) + amount
		s.saveState(ctx, charID, st)
	}
	return map[string]interface{}{
		"points":  intFromMap(wc, "points", 0),
		"freeDay": stringFromMap(wc, "freeDay"),
		"bets":    mapFromState(wc, "bets"),
	}
}

func (s *Service) UpdateCharWorldCupDataByGold(ctx context.Context, charID int64, matchID int, gold int64) (*domainchar.Character, map[string]interface{}) {
	if matchID <= 0 {
		matchID = 1
	}
	if gold < 10 {
		gold = 10
	}
	char, paid := s.deductGold(ctx, charID, gold)
	st := s.loadState(ctx, charID)
	wc := s.ensureWorldCup(st)
	if paid {
		bets := mapFromState(wc, "bets")
		k := itoa(matchID)
		bets[k] = intFromMap(bets, k, 0) + int(gold)
		s.saveState(ctx, charID, st)
	}
	return char, map[string]interface{}{
		"points":  intFromMap(wc, "points", 0),
		"freeDay": stringFromMap(wc, "freeDay"),
		"bets":    mapFromState(wc, "bets"),
	}
}

func (s *Service) AddWorldCupPointByGold(ctx context.Context, charID int64, gold int64) (*domainchar.Character, map[string]interface{}) {
	if gold <= 0 {
		return nil, map[string]interface{}{"points": 0}
	}
	char, paid := s.deductGold(ctx, charID, gold)
	st := s.loadState(ctx, charID)
	wc := s.ensureWorldCup(st)
	if paid {
		wc["points"] = intFromMap(wc, "points", 0) + int(gold)
		s.saveState(ctx, charID, st)
	}
	return char, map[string]interface{}{
		"points":  intFromMap(wc, "points", 0),
		"freeDay": stringFromMap(wc, "freeDay"),
		"bets":    mapFromState(wc, "bets"),
	}
}
