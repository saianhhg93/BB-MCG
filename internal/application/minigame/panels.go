// Panel initialization and leaderboard snapshots for Phase 6B mini-games.
package minigame

import (
	"context"
)

func (s *Service) GetMonopolyPanelData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	mp := s.ensureMonopoly(st)
	return map[string]interface{}{
		"itemNum": intFromMap(mp, "itemNum", 10),
		"index":   intFromMap(mp, "index", 0),
		"score":   intFromMap(mp, "score", 0),
		"record":  mp["record"],
	}
}

func (s *Service) GetHorseRacePanelData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	hr := s.ensureHorseRace(st)
	return map[string]interface{}{
		"times": intFromMap(hr, "times", 0),
		"score": intFromMap(hr, "score", 0),
	}
}

func (s *Service) GetSmallGameStatus(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	sg := mapFromState(st, "smallgame")
	flag := 0
	if len(sg) > 0 {
		flag = 1
	}
	return map[string]interface{}{
		"flag": flag,
		"data": sg,
	}
}

func (s *Service) ListGameRanks(ctx context.Context, gameKey string) []interface{} {
	if s.rankRepo == nil {
		return []interface{}{}
	}
	rows, err := s.rankRepo.ListRanks(ctx, gameKey, s.seasonKey(), 20)
	if err != nil {
		return []interface{}{}
	}
	out := make([]interface{}, 0, len(rows))
	for i, r := range rows {
		out = append(out, map[string]interface{}{
			"rank":    i + 1,
			"cid":     r.CharacterID,
			"name":    r.CharName,
			"classId": r.ClassID,
			"score":   r.Score,
		})
	}
	return out
}
