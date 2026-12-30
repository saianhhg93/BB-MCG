// Wasteland (5 RPCs) SummerGame pipe-connection mini-game logic.
package minigame

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

func (s *Service) newPipeQueue(n int) []int {
	q := make([]int, n)
	for i := range q {
		q[i] = s.randInt(11)
	}
	return q
}

func encodeWastelandBoxes(arr []int, covered []bool) []interface{} {
	out := make([]interface{}, 36)
	for i := 0; i < 36; i++ {
		t := -1
		if i < len(arr) {
			t = arr[i]
		}
		cov := false
		if i < len(covered) {
			cov = covered[i]
		}
		out[i] = map[string]interface{}{
			"index":   i,
			"type":    t,
			"covered": cov,
		}
	}
	return out
}

func (s *Service) ensureWasteland(st map[string]interface{}) (map[string]interface{}, []int, []int) {
	wl := mapFromState(st, "wasteland")
	boxes := intSliceFromMap(wl, "boxes")
	if len(boxes) != 36 {
		boxes = make([]int, 36)
		for i := range boxes {
			boxes[i] = -1
		}
		boxes[3] = 0
		wl["boxes"] = boxes
		wl["queue"] = s.newPipeQueue(4)
		wl["state"] = 1
		wl["score"] = 0
		wl["claimed"] = false
	}
	queue := intSliceFromMap(wl, "queue")
	if len(queue) == 0 {
		queue = s.newPipeQueue(4)
		wl["queue"] = queue
	}
	return wl, boxes, queue
}

func (s *Service) SummerGameWasteland(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	wl, boxes, queue := s.ensureWasteland(st)
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"flag": true,
		"data": map[string]interface{}{
			"state": intFromMap(wl, "state", 1),
			"score": intFromMap(wl, "score", 0),
			"queue": queue,
			"data":  encodeWastelandBoxes(boxes, nil),
		},
	}
}

func (s *Service) WastelandPlaceOrReplace(ctx context.Context, charID int64, index int, replace bool) (*domainchar.Character, map[string]interface{}) {
	if index < 0 || index >= 36 || index == 3 {
		return nil, map[string]interface{}{"flag": false}
	}
	st := s.loadDayState(ctx, charID)
	wl, boxes, queue := s.ensureWasteland(st)
	if replace == (boxes[index] == -1) {
		return nil, map[string]interface{}{"flag": false}
	}
	pipeType := queue[len(queue)-1]
	queue = append([]int{s.randInt(11)}, queue[:len(queue)-1]...)
	boxes[index] = pipeType
	score := intFromMap(wl, "score", 0) + 15
	wl["boxes"] = boxes
	wl["queue"] = queue
	wl["score"] = score
	var char *domainchar.Character
	if replace {
		var paid bool
		if char, paid = s.spend(ctx, charID, 20, st); !paid {
			return char, map[string]interface{}{"flag": false}
		}
	} else {
		s.saveState(ctx, charID, st)
	}
	s.upsertRank(ctx, "wasteland", charID, score)
	return char, map[string]interface{}{
		"flag":  true,
		"queue": queue,
		"index": index,
		"type":  pipeType,
	}
}

func (s *Service) WastelandGetAward(ctx context.Context, charID int64) (*domainchar.Character, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	wl, boxes, _ := s.ensureWasteland(st)
	score := intFromMap(wl, "score", 0)
	if boolFromMap(wl, "claimed", false) {
		return nil, map[string]interface{}{"flag": false, "score": score}
	}
	covered := make([]bool, 36)
	coveredCount := 0
	for i, b := range boxes {
		if b >= 0 {
			covered[i] = true
			coveredCount++
		}
	}
	score += coveredCount * 10
	wl["score"] = score
	wl["state"] = 2
	wl["claimed"] = true
	c, ok := s.payout(ctx, charID, st, prize{int64(score) * 220, int64(score) * 110, domainchar.CurrencySummerGame, score / 10})
	if !ok {
		return nil, map[string]interface{}{"flag": false, "score": score - coveredCount*10}
	}
	s.upsertRank(ctx, "wasteland", charID, score)
	return c, map[string]interface{}{
		"flag":  true,
		"score": score,
		"data":  encodeWastelandBoxes(boxes, covered),
	}
}

func (s *Service) WastelandGetRankAward(ctx context.Context, charID int64) (*domainchar.Character, bool) {
	return s.claimRankAward(ctx, "wasteland", charID, 15000, 10000, domainchar.CurrencySummerGame)
}
