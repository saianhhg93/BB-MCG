// WorldCup seasonal event state, betting, free points, gold conversion, and rankings (ID 47).
//
// The balances live on the character, where the World Cup shop spends them: points (currency 29) and football tickets
// (currency 30, 1 gold = 1 ticket). Older saves kept points in the event state; they move over on the next action.
package phase6events

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

const maxTicketGold = 1000000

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
		"points":  worldCupPoints(wc, s.loadChar(ctx, charID)),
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

func (s *Service) worldCupAnswer(o *order) map[string]interface{} {
	wc := s.ensureWorldCup(o.state)
	return map[string]interface{}{
		"points":  worldCupPoints(wc, o.char),
		"freeDay": stringFromMap(wc, "freeDay"),
		"bets":    mapFromState(wc, "bets"),
	}
}

func worldCupPoints(wc map[string]interface{}, c *domainchar.Character) int {
	points := intFromMap(wc, "points", 0)
	if c != nil {
		points += c.WorldCupPoint
	}
	return points
}

func (s *Service) openWorldCup(ctx context.Context, charID int64) (*order, map[string]interface{}) {
	o := s.open(ctx, charID)
	wc := s.ensureWorldCup(o.state)
	if old := intFromMap(wc, "points", 0); old > 0 && o.who() != nil {
		wc["points"] = 0
		o.earn(0, 0, domainchar.CurrencyWorldCup, old)
	}
	o.who()
	return o, wc
}

func (s *Service) GetWorldCupFreePoint(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	o, wc := s.openWorldCup(ctx, charID)
	if today := s.todayKey(); stringFromMap(wc, "freeDay") != today {
		wc["freeDay"] = today
		o.earn(0, 0, domainchar.CurrencyWorldCup, 10)
		o.commit()
	}
	return o.char, s.worldCupAnswer(o)
}

func (s *Service) UpdateCharWorldCupData(ctx context.Context, charID int64, matchID int, amount int) (*domainchar.Character, map[string]interface{}) {
	if amount <= 0 {
		amount = 10
	}
	o, wc := s.openWorldCup(ctx, charID)
	if o.char != nil && o.char.DeductCurrency(domainchar.CurrencyWorldCup, amount) == nil {
		addWorldCupBet(wc, matchID, amount)
		o.commit()
	}
	return o.char, s.worldCupAnswer(o)
}

func addWorldCupBet(wc map[string]interface{}, matchID, amount int) {
	bets := mapFromState(wc, "bets")
	k := itoa(max(1, matchID))
	bets[k] = intFromMap(bets, k, 0) + amount
}

func (s *Service) UpdateCharWorldCupDataByGold(ctx context.Context, charID int64, matchID int, gold int64) (*domainchar.Character, map[string]interface{}) {
	gold = max(10, gold)
	o, wc := s.openWorldCup(ctx, charID)
	if o.pay(gold) {
		addWorldCupBet(wc, matchID, int(gold))
		o.commit()
	}
	return o.char, s.worldCupAnswer(o)
}

func (s *Service) AddWorldCupPointByGold(ctx context.Context, charID int64, gold int64) (*domainchar.Character, map[string]interface{}) {
	if gold <= 0 {
		return nil, map[string]interface{}{"points": 0}
	}
	o, _ := s.openWorldCup(ctx, charID)
	if gold <= maxTicketGold && o.pay(gold) {
		o.earn(0, 0, domainchar.CurrencyGoldWorldCup, int(gold))
		o.commit()
	}
	return o.char, s.worldCupAnswer(o)
}
