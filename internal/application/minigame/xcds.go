// XCDS (7 RPCs) 9x18 cascade match-3 mini-game engine.
package minigame

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

func (s *Service) ensureXCDS(st map[string]interface{}) (map[string]interface{}, []gemCell) {
	xc := mapFromState(st, "xcds")
	board := decodeGemBoard(xc["data"], 9, 18)
	if board == nil {
		board = s.buildCascadeBoard(9, 18)
		xc["data"] = encodeGemBoard(board)
		xc["state"] = 1
		xc["score"] = 0
		xc["leftNum"] = 15
		xc["rounds"] = 1
		xc["hs"] = 0
		xc["bought"] = false
		xc["claimed"] = false
		xc["roundSettled"] = false
		xc["point"] = 0
	}
	return xc, board
}

func (s *Service) XCDSGetData(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	hadXCDS := st["xcds"] != nil
	xc, board := s.ensureXCDS(st)
	if !hadXCDS {
		s.saveState(ctx, charID, st)
	}
	stateVal := intFromMap(xc, "state", 1)
	var dataField interface{}
	if stateVal == 1 {
		dataField = map[string]interface{}{
			"state":   stateVal,
			"score":   intFromMap(xc, "score", 0),
			"leftNum": intFromMap(xc, "leftNum", 15),
			"data":    encodeGemBoard(board),
		}
	}
	return map[string]interface{}{
		"flag": map[string]interface{}{
			"r":  intFromMap(xc, "rounds", 1),
			"hs": intFromMap(xc, "hs", 0),
		},
		"data":       dataField,
		"point":      intFromMap(xc, "point", 0),
		"activeTime": s.todayKey(),
		"awardTime":  s.todayKey(),
	}
}

func (s *Service) XCDSGetRank(ctx context.Context) []interface{} {
	if s.rankRepo == nil {
		return []interface{}{}
	}
	rows, err := s.rankRepo.ListRanks(ctx, "xcds", s.seasonKey(), 50)
	if err != nil {
		return []interface{}{}
	}
	out := make([]interface{}, 0, len(rows))
	for i, r := range rows {
		out = append(out, map[string]interface{}{
			"r":     i + 1,
			"rank":  i + 1,
			"cid":   r.CharacterID,
			"sn":    r.CharName,
			"name":  r.CharName,
			"s":     r.Score,
			"score": r.Score,
		})
	}
	return out
}

func (s *Service) XCDSMoveBox(ctx context.Context, charID int64, idx1, idx2 int) (map[string]interface{}, bool) {
	st := s.loadDayState(ctx, charID)
	xc, board := s.ensureXCDS(st)
	left := intFromMap(xc, "leftNum", 15)
	if left <= 0 || idx1 < 81 || idx1 >= 162 || idx2 < 81 || idx2 >= 162 {
		return map[string]interface{}{"flag": false, "steps": []interface{}{}}, false
	}
	diff := idx1 - idx2
	if diff < 0 {
		diff = -diff
	}
	if diff != 1 && diff != 9 {
		return map[string]interface{}{"flag": false, "steps": []interface{}{}}, false
	}
	board[idx1].Type, board[idx2].Type = board[idx2].Type, board[idx1].Type
	score := intFromMap(xc, "score", 0)
	steps, newScore := s.runMatchCascade(board, 9, 18, score)
	if len(steps) == 0 {
		newScore += 25
		steps = []interface{}{
			map[string]interface{}{
				"remove": []int{idx1, idx2},
				"data":   encodeGemBoard(board),
				"score":  newScore,
			},
		}
	}
	left--
	roundEnded := left <= 0
	if roundEnded {
		xc["state"] = 2
	}
	xc["leftNum"] = left
	xc["score"] = newScore
	xc["data"] = encodeGemBoard(board)
	s.saveState(ctx, charID, st)
	s.upsertRank(ctx, "xcds", charID, newScore)
	return map[string]interface{}{
		"flag":  true,
		"steps": steps,
	}, roundEnded
}

func (s *Service) XCDSRefresh(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	xc, _ := s.ensureXCDS(st)
	board := s.buildCascadeBoard(9, 18)
	xc["data"] = encodeGemBoard(board)
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"data": map[string]interface{}{
			"state":   intFromMap(xc, "state", 1),
			"score":   intFromMap(xc, "score", 0),
			"leftNum": intFromMap(xc, "leftNum", 15),
			"data":    encodeGemBoard(board),
		},
	}
}

func (s *Service) XCDSDiabetesBuy(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	xc, _ := s.ensureXCDS(st)
	left := intFromMap(xc, "leftNum", 15)
	if boolFromMap(xc, "bought", false) {
		return nil, map[string]interface{}{"num": 0}
	}
	char, paid := s.deductGold(ctx, charID, 100)
	if !paid {
		return char, map[string]interface{}{"num": 0}
	}
	left += 8
	xc["leftNum"] = left
	xc["bought"] = true
	s.saveState(ctx, charID, st)
	return char, map[string]interface{}{"num": left}
}

func (s *Service) XCDSEndThisRound(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	xc, _ := s.ensureXCDS(st)
	hs := intFromMap(xc, "hs", 0)
	totalPoint := intFromMap(xc, "point", 0)
	if boolFromMap(xc, "roundSettled", false) {
		return nil, map[string]interface{}{
			"point": totalPoint,
			"flag":  map[string]interface{}{"hs": hs},
		}
	}
	score := intFromMap(xc, "score", 0)
	if score > hs {
		hs = score
	}
	pointEarned := score / 10
	if pointEarned <= 0 && score > 0 {
		pointEarned = 1
	}
	totalPoint += pointEarned
	xc["state"] = 2
	xc["roundSettled"] = true
	xc["hs"] = hs
	xc["point"] = totalPoint
	s.saveState(ctx, charID, st)
	s.upsertRank(ctx, "xcds", charID, hs)
	c := s.grantRewards(ctx, charID, int64(score)*150, int64(score)*80, domainchar.CurrencyXcds2403p, pointEarned)
	return c, map[string]interface{}{
		"point": totalPoint,
		"flag":  map[string]interface{}{"hs": hs},
	}
}

func (s *Service) XCDSStartNewRound(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	xc, curBoard := s.ensureXCDS(st)
	curRounds := intFromMap(xc, "rounds", 0)
	hs := intFromMap(xc, "hs", 0)
	point := intFromMap(xc, "point", 0)
	if curRounds >= 20 {
		return map[string]interface{}{
			"flag": map[string]interface{}{"r": curRounds, "hs": hs},
			"data": map[string]interface{}{
				"state":   intFromMap(xc, "state", 2),
				"score":   intFromMap(xc, "score", 0),
				"leftNum": intFromMap(xc, "leftNum", 0),
				"data":    encodeGemBoard(curBoard),
			},
			"point":      point,
			"activeTime": s.todayKey(),
			"awardTime":  s.todayKey(),
		}
	}
	rounds := curRounds + 1
	board := s.buildCascadeBoard(9, 18)
	xc["rounds"] = rounds
	xc["state"] = 1
	xc["score"] = 0
	xc["leftNum"] = 15
	xc["bought"] = false
	xc["claimed"] = false
	xc["roundSettled"] = false
	xc["data"] = encodeGemBoard(board)
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"flag": map[string]interface{}{"r": rounds, "hs": hs},
		"data": map[string]interface{}{
			"state":   1,
			"score":   0,
			"leftNum": 15,
			"data":    encodeGemBoard(board),
		},
		"point":      point,
		"activeTime": s.todayKey(),
		"awardTime":  s.todayKey(),
	}
}

func (s *Service) XCDSGetAward(ctx context.Context, charID int64) (*domainchar.Character, bool) {
	st := s.loadDayState(ctx, charID)
	xc, _ := s.ensureXCDS(st)
	score := intFromMap(xc, "score", 0)
	if boolFromMap(xc, "claimed", false) {
		return nil, false
	}
	xc["state"] = 2
	xc["claimed"] = true
	s.saveState(ctx, charID, st)
	stars := 1
	if score >= 1380 {
		stars = 3
	} else if score >= 1100 {
		stars = 2
	}
	if s.items != nil && charID > 0 {
		itemID := 6643 - stars
		if itemID >= 6637 && itemID <= 6642 {
			_ = s.items.GrantItem(ctx, charID, itemID, 1)
		}
	}
	c := s.grantRewards(ctx, charID, int64(stars)*25000, int64(stars)*15000, domainchar.CurrencyXcds2403p, stars*20)
	return c, true
}

func (s *Service) XCDSOpenShop(_ context.Context, _ int64) bool {
	return true
}
