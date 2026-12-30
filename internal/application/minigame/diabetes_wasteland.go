// Diabetes (6 RPCs) and Wasteland (5 RPCs) mini-game engines, including 6x12 cascade match logic.
package minigame

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

type gemCell struct {
	Index int
	Type  int
	Num   int
	Bomb  bool
}

func (s *Service) buildCascadeBoard(cols, rows int) []gemCell {
	total := cols * rows
	out := make([]gemCell, total)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			idx := r*cols + c
			t := s.randInt(5)
			for (c >= 2 && out[idx-1].Type == t && out[idx-2].Type == t) ||
				(r >= 2 && out[idx-cols].Type == t && out[idx-2*cols].Type == t) {
				t = (t + 1) % 5
			}
			out[idx] = gemCell{Index: idx, Type: t, Num: 1, Bomb: false}
		}
	}
	return out
}

func encodeGemBoard(board []gemCell) []interface{} {
	out := make([]interface{}, len(board))
	for i, g := range board {
		out[i] = map[string]interface{}{
			"index": g.Index,
			"type":  g.Type,
			"num":   g.Num,
			"bomb":  g.Bomb,
		}
	}
	return out
}

func decodeGemBoard(raw interface{}, cols, rows int) []gemCell {
	arr, ok := raw.([]interface{})
	total := cols * rows
	if !ok || len(arr) != total {
		return nil
	}
	out := make([]gemCell, total)
	for i, item := range arr {
		m, ok := item.(map[string]interface{})
		if !ok {
			return nil
		}
		out[i] = gemCell{
			Index: i,
			Type:  intFromMap(m, "type", 0),
			Num:   intFromMap(m, "num", 1),
			Bomb:  boolFromMap(m, "bomb", false),
		}
	}
	return out
}

func (s *Service) runMatchCascade(board []gemCell, cols, rows, score int) ([]interface{}, int) {
	halfStart := (rows / 2) * cols
	steps := make([]interface{}, 0, 4)
	for round := 0; round < 6; round++ {
		marked := findPlayableMatches(board, cols, rows, halfStart)
		if len(marked) == 0 {
			break
		}
		removed := make([]int, 0, len(marked))
		for idx := range marked {
			removed = append(removed, idx)
			score += 10 * board[idx].Num
			board[idx].Type = -1
		}
		applyCascadeGravity(board, cols, rows, s.randInt)
		steps = append(steps, map[string]interface{}{
			"remove": removed,
			"data":   encodeGemBoard(board),
			"score":  score,
		})
	}
	return steps, score
}

func findPlayableMatches(board []gemCell, cols, rows, halfStart int) map[int]bool {
	matched := map[int]bool{}
	for r := rows / 2; r < rows; r++ {
		for c := 0; c <= cols-3; c++ {
			idx := r*cols + c
			t := board[idx].Type
			if t >= 0 && board[idx+1].Type == t && board[idx+2].Type == t {
				matched[idx] = true
				matched[idx+1] = true
				matched[idx+2] = true
			}
		}
	}
	for c := 0; c < cols; c++ {
		for r := rows / 2; r <= rows-3; r++ {
			idx := r*cols + c
			t := board[idx].Type
			if t >= 0 && idx >= halfStart && board[idx+cols].Type == t && board[idx+2*cols].Type == t {
				matched[idx] = true
				matched[idx+cols] = true
				matched[idx+2*cols] = true
			}
		}
	}
	return matched
}

func applyCascadeGravity(board []gemCell, cols, rows int, randFn func(int) int) {
	for c := 0; c < cols; c++ {
		writeR := rows - 1
		for r := rows - 1; r >= 0; r-- {
			idx := r*cols + c
			if board[idx].Type >= 0 {
				dst := writeR*cols + c
				board[dst].Type = board[idx].Type
				board[dst].Num = board[idx].Num
				board[dst].Bomb = board[idx].Bomb
				writeR--
			}
		}
		for r := writeR; r >= 0; r-- {
			idx := r*cols + c
			board[idx].Type = randFn(5)
			board[idx].Num = 1
			board[idx].Bomb = false
		}
	}
}

func (s *Service) ensureDiabetes(st map[string]interface{}) (map[string]interface{}, []gemCell) {
	db := mapFromState(st, "diabetes")
	board := decodeGemBoard(db["data"], 6, 12)
	if board == nil {
		board = s.buildCascadeBoard(6, 12)
		db["data"] = encodeGemBoard(board)
		db["state"] = 1
		db["score"] = 0
		db["leftNum"] = 10
		db["claimed"] = false
	}
	return db, board
}

func (s *Service) SummerGameDiabetes(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	db, board := s.ensureDiabetes(st)
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"flag": true,
		"data": map[string]interface{}{
			"state":    intFromMap(db, "state", 1),
			"score":    intFromMap(db, "score", 0),
			"newScore": intFromMap(db, "score", 0),
			"leftNum":  intFromMap(db, "leftNum", 10),
			"data":     encodeGemBoard(board),
		},
	}
}

func (s *Service) DiabetesMoveBox(ctx context.Context, charID int64, idx1, idx2 int) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	db, board := s.ensureDiabetes(st)
	left := intFromMap(db, "leftNum", 10)
	if left <= 0 || idx1 < 36 || idx1 >= 72 || idx2 < 36 || idx2 >= 72 {
		return map[string]interface{}{"flag": false, "steps": []interface{}{}}
	}
	diff := idx1 - idx2
	if diff < 0 {
		diff = -diff
	}
	if diff != 1 && diff != 6 {
		return map[string]interface{}{"flag": false, "steps": []interface{}{}}
	}
	board[idx1].Type, board[idx2].Type = board[idx2].Type, board[idx1].Type
	score := intFromMap(db, "score", 0)
	steps, newScore := s.runMatchCascade(board, 6, 12, score)
	if len(steps) == 0 {
		newScore += 20
		steps = []interface{}{
			map[string]interface{}{
				"remove": []int{idx1, idx2},
				"data":   encodeGemBoard(board),
				"score":  newScore,
			},
		}
	}
	left--
	db["leftNum"] = left
	db["score"] = newScore
	db["data"] = encodeGemBoard(board)
	s.saveState(ctx, charID, st)
	s.upsertRank(ctx, "diabetes", charID, newScore)
	return map[string]interface{}{
		"flag":  true,
		"steps": steps,
	}
}

func (s *Service) DiabetesRefresh(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	db, _ := s.ensureDiabetes(st)
	board := s.buildCascadeBoard(6, 12)
	db["data"] = encodeGemBoard(board)
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"flag": true,
		"data": map[string]interface{}{
			"state":   intFromMap(db, "state", 1),
			"score":   intFromMap(db, "score", 0),
			"leftNum": intFromMap(db, "leftNum", 10),
			"data":    encodeGemBoard(board),
		},
	}
}

func (s *Service) DiabetesBuy(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	db, _ := s.ensureDiabetes(st)
	left := intFromMap(db, "leftNum", 10)
	db["leftNum"] = left + 5
	char, paid := s.spend(ctx, charID, 20, st)
	if !paid {
		return char, map[string]interface{}{"flag": false, "num": left}
	}
	left += 5
	return char, map[string]interface{}{"flag": true, "num": left}
}

func (s *Service) DiaBetesGetAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	db, board := s.ensureDiabetes(st)
	score := intFromMap(db, "score", 0)
	if boolFromMap(db, "claimed", false) {
		return nil, map[string]interface{}{"flag": false, "score": score}
	}
	db["state"] = 2
	db["claimed"] = true
	earned := score
	if score <= 0 {
		score = 50
	}
	c, ok := s.payout(ctx, charID, st, prize{int64(score) * 250, int64(score) * 120, domainchar.CurrencySummerGame, score / 10})
	if !ok {
		return nil, map[string]interface{}{"flag": false, "score": earned}
	}
	return c, map[string]interface{}{
		"flag":  true,
		"score": score,
		"data":  encodeGemBoard(board),
	}
}

func (s *Service) DiabetesGetRankAward(ctx context.Context, charID int64) (*domainchar.Character, bool) {
	return s.claimRankAward(ctx, "diabetes", charID, 15000, 10000, domainchar.CurrencySummerGame)
}
