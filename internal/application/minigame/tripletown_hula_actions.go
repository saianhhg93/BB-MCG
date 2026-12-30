// TripleTown combat/swap and Hula bead-shoot/color/award minigame actions (IDs 41 and 55).
package minigame

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

func (s *Service) TripleTownNpcBattle(ctx context.Context, charID int64, instID, param int) (map[string]interface{}, map[string]interface{}, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	tt := s.ensureTripleTown(st, charID, "")
	combo := intFromMap(tt, "killCombo", 0) + 1
	tt["killCombo"] = combo
	gain := 20 + combo*5 + (param % 10)
	score := intFromMap(tt, "score", 0) + gain
	tt["score"] = score
	tt["hasTurnNpc"] = true
	s.saveState(ctx, charID, st)
	s.upsertRank(ctx, "tripletown", charID, score)

	killPayload := map[string]interface{}{
		"instId":    instID,
		"score":     score,
		"gain":      gain,
		"killCombo": combo,
	}
	endPayload := map[string]interface{}{
		"instId": instID,
		"score":  score,
		"win":    true,
	}
	return killPayload, s.TripleTownSyncTurnInfo(ctx, charID), endPayload
}

func (s *Service) TripleTownNpcSwap(ctx context.Context, charID int64, instID, targetInstID int) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	tt := s.ensureTripleTown(st, charID, "")
	score := intFromMap(tt, "score", 0) + 30
	tt["score"] = score
	tt["killCombo"] = intFromMap(tt, "killCombo", 0) + 1
	s.saveState(ctx, charID, st)
	s.upsertRank(ctx, "tripletown", charID, score)
	return map[string]interface{}{
		"instId":       instID,
		"targetInstId": targetInstID,
		"score":        score,
		"matched":      true,
	}
}

func ensureHulaQueue(hl map[string]interface{}) []interface{} {
	if arr, ok := hl["queue"].([]interface{}); ok && len(arr) > 0 {
		return arr
	}
	arr := make([]interface{}, 12)
	for i := 0; i < 12; i++ {
		arr[i] = map[string]interface{}{
			"index":  i,
			"npcId":  2092 + (i % 6),
			"sortId": i + 1,
			"isDead": false,
			"color":  i % 4,
		}
	}
	hl["queue"] = arr
	return arr
}

func (s *Service) HulaAskBattle(ctx context.Context, charID int64, index int) (map[string]interface{}, map[string]interface{}, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	hl := mapFromState(st, "hula")
	queue := ensureHulaQueue(hl)
	popped := 1
	if index >= 0 && index < len(queue) {
		targetColor := -1
		if m, ok := queue[index].(map[string]interface{}); ok {
			m["isDead"] = true
			targetColor = intFromAny(m["color"], -1)
		}
		if targetColor >= 0 {
			for i := index - 1; i >= 0; i-- {
				m, _ := queue[i].(map[string]interface{})
				if m == nil || intFromAny(m["color"], -2) != targetColor {
					break
				}
				m["isDead"] = true
				popped++
			}
			for i := index + 1; i < len(queue); i++ {
				m, _ := queue[i].(map[string]interface{})
				if m == nil || intFromAny(m["color"], -2) != targetColor {
					break
				}
				m["isDead"] = true
				popped++
			}
		}
	}
	gain := popped * 25
	battleScore := intFromMap(hl, "battleScore", 0) + gain
	score := intFromMap(hl, "score", 0) + gain
	maxCombo := intFromMap(hl, "maxComboNum", 0)
	if popped > maxCombo {
		maxCombo = popped
	}
	hl["battleScore"] = battleScore
	hl["score"] = score
	hl["comboScore"] = intFromMap(hl, "comboScore", 0) + popped*10
	hl["maxComboNum"] = maxCombo
	s.saveState(ctx, charID, st)
	s.upsertRank(ctx, "hula", charID, score)

	popPayload := map[string]interface{}{"index": index, "popCount": popped, "score": score}
	endPayload := map[string]interface{}{"index": index, "win": true, "score": score, "battleScore": battleScore}
	return popPayload, endPayload, s.HulaEntraHole(ctx, charID)
}

func (s *Service) HulaChangeColor(ctx context.Context, charID int64, index, colorCode int) map[string]interface{} {
	if colorCode < 0 || colorCode > 3 {
		colorCode = 0
	}
	st := s.loadDayState(ctx, charID)
	hl := mapFromState(st, "hula")
	queue := ensureHulaQueue(hl)
	if index >= 0 && index < len(queue) {
		if m, ok := queue[index].(map[string]interface{}); ok {
			m["color"] = colorCode
		}
	}
	s.saveState(ctx, charID, st)
	return map[string]interface{}{
		"index":     index,
		"colorCode": colorCode,
		"queue":     queue,
	}
}

func (s *Service) HulaNpcAward(ctx context.Context, charID int64, index int) (*domainchar.Character, map[string]interface{}) {
	st := s.loadDayState(ctx, charID)
	hl := mapFromState(st, "hula")
	claimed := mapFromState(hl, "npcAwards")
	if boolFromMap(claimed, itoaInt(index), false) {
		return nil, map[string]interface{}{"flag": false, "index": index}
	}
	claimed[itoaInt(index)] = true
	score := intFromMap(hl, "score", 50)
	if score < 50 {
		score = 50
	}
	c, ok := s.payout(ctx, charID, st, prize{int64(score) * 100, int64(score) * 80, domainchar.CurrencySummerGame, 5})
	if !ok {
		return nil, map[string]interface{}{"flag": false, "index": index}
	}
	return c, map[string]interface{}{"flag": true, "index": index, "score": score}
}
