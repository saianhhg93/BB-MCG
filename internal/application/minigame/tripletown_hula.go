// TripleTown (4 RPCs) and Hula (1 RPC) plaza mini-game engines.
package minigame

import (
	"context"

	domainchar "mcgame-server/internal/domain/character"
)

const (
	TripleTownMapID = 87
	HulaMapID       = 76
)

func buildTripleStandArray(rows, cols, baseInst int) []interface{} {
	out := make([]interface{}, rows)
	for r := 0; r < rows; r++ {
		row := make([]interface{}, cols)
		for c := 0; c < cols; c++ {
			id := baseInst + r*cols + c
			row[c] = map[string]interface{}{
				"instId":    id,
				"npcId":     2331,
				"index":     r*cols + c,
				"xpos":      c,
				"ypos":      r,
				"specType":  0,
				"isStandBy": true,
				"isLockUp":  false,
			}
		}
		out[r] = row
	}
	return out
}

func (s *Service) ensureTripleTown(st map[string]interface{}, charID int64, charName string) map[string]interface{} {
	tt := mapFromState(st, "tripletown")
	if intFromMap(tt, "plazaId", 0) == 0 {
		tt["plazaId"] = int(charID%100000) + 1
		tt["isLockUp"] = false
		tt["score"] = 0
		tt["leaderId"] = charID
		tt["leaderName"] = charName
		tt["memberNum"] = 1
		tt["npcDir"] = 1
		tt["hasTurnNpc"] = false
		tt["turnTime"] = 60
		tt["turnType"] = 1
		tt["turnAfter"] = 5
		tt["turnChance"] = 3
		tt["killCombo"] = 0
		tt["muitiBy"] = 1
		tt["claimed"] = false
	}
	return tt
}

func (s *Service) TripleTownEnter(ctx context.Context, charID int64) map[string]interface{} {
	char := s.loadChar(ctx, charID)
	charName := ""
	if char != nil {
		charName = char.Name
	}
	st := s.loadDayState(ctx, charID)
	tt := s.ensureTripleTown(st, charID, charName)
	s.saveState(ctx, charID, st)
	instDict := map[string]interface{}{}
	for i := 0; i < 12; i++ {
		instDict[itoaInt(i+1)] = map[string]interface{}{
			"instId":    i + 1,
			"npcId":     2331,
			"index":     i,
			"xpos":      i % 6,
			"ypos":      i / 6,
			"specType":  i % 4,
			"isStandBy": false,
			"isLockUp":  false,
		}
	}
	plaza := map[string]interface{}{
		"plazaId":    intFromMap(tt, "plazaId", 1),
		"isLockUp":   boolFromMap(tt, "isLockUp", false),
		"score":      intFromMap(tt, "score", 0),
		"leaderId":   charID,
		"leaderName": charName,
		"memberNum":  1,
		"npcDir":     intFromMap(tt, "npcDir", 1),
		"hasTurnNpc": boolFromMap(tt, "hasTurnNpc", false),
		"turnTime":   intFromMap(tt, "turnTime", 60),
		"turnType":   intFromMap(tt, "turnType", 1),
		"turnAfter":  intFromMap(tt, "turnAfter", 5),
		"turnChance": intFromMap(tt, "turnChance", 3),
		"killCombo":  intFromMap(tt, "killCombo", 0),
		"muitiBy":    intFromMap(tt, "muitiBy", 1),
		"instDict":   instDict,
		"topDict":    buildTripleStandArray(2, 6, 100),
		"bottomDict": buildTripleStandArray(2, 6, 200),
		"leftDict":   buildTripleStandArray(6, 2, 300),
		"rightDict":  buildTripleStandArray(6, 2, 400),
	}
	return map[string]interface{}{
		"plaza":  plaza,
		"config": map[string]interface{}{"npcLen": 6, "standLen": 2},
	}
}

func (s *Service) TripleTownChangeTurn(ctx context.Context, charID int64, turnCode int) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	tt := s.ensureTripleTown(st, charID, "")
	dir := intFromMap(tt, "npcDir", 1)
	chance := intFromMap(tt, "turnChance", 3)
	if chance <= 0 {
		return s.TripleTownSyncTurnInfo(ctx, charID)
	}
	chance--
	switch turnCode {
	case 1:
		dir = ((dir + 2 - 1) % 8) + 1
	case 2:
		dir = ((dir + 4 - 1) % 8) + 1
	case 3:
		dir = ((dir + 6 - 1) % 8) + 1
	case 4:
		tt["turnTime"] = 10
	}
	tt["npcDir"] = dir
	tt["turnType"] = turnCode
	tt["turnChance"] = chance
	tt["score"] = intFromMap(tt, "score", 0) + 10
	s.saveState(ctx, charID, st)
	return s.TripleTownSyncTurnInfo(ctx, charID)
}

func (s *Service) TripleTownSyncTurnInfo(ctx context.Context, charID int64) map[string]interface{} {
	st := s.loadDayState(ctx, charID)
	tt := s.ensureTripleTown(st, charID, "")
	return map[string]interface{}{
		"npcDir":     intFromMap(tt, "npcDir", 1),
		"turnType":   intFromMap(tt, "turnType", 1),
		"turnTime":   intFromMap(tt, "turnTime", 60),
		"turnAfter":  intFromMap(tt, "turnAfter", 5),
		"turnChance": intFromMap(tt, "turnChance", 3),
		"hasTurnNpc": boolFromMap(tt, "hasTurnNpc", false),
	}
}

func (s *Service) TripleTownTakeAward(ctx context.Context, charID int64) (*domainchar.Character, bool) {
	st := s.loadDayState(ctx, charID)
	tt := s.ensureTripleTown(st, charID, "")
	if boolFromMap(tt, "claimed", false) {
		return nil, false
	}
	score := intFromMap(tt, "score", 0)
	if score < 50 {
		score = 50
	}
	tt["claimed"] = true
	s.saveState(ctx, charID, st)
	s.upsertRank(ctx, "tripletown", charID, score)
	c := s.grantRewards(ctx, charID, int64(score)*200, int64(score)*120, domainchar.CurrencySummerGame, score/10)
	return c, true
}

func (s *Service) HulaEntraHole(ctx context.Context, charID int64) map[string]interface{} {
	char := s.loadChar(ctx, charID)
	charName := ""
	if char != nil {
		charName = char.Name
	}
	st := s.loadDayState(ctx, charID)
	hl := mapFromState(st, "hula")
	if intFromMap(hl, "state", 0) == 0 {
		hl["state"] = 1
		hl["score"] = 0
		hl["battleScore"] = 0
		hl["comboScore"] = 0
		hl["maxComboNum"] = 0
	}
	s.saveState(ctx, charID, st)

	queue := make([]interface{}, 12)
	for i := 0; i < 12; i++ {
		queue[i] = map[string]interface{}{
			"index":  i,
			"npcId":  2092 + (i % 6),
			"sortId": i + 1,
			"isDead": false,
		}
	}
	pre := make([]interface{}, 3)
	for i := 0; i < 3; i++ {
		pre[i] = map[string]interface{}{
			"index":  i,
			"npcId":  2092 + (i % 6),
			"sortId": 100 + i,
			"isPre":  true,
		}
	}
	ranks := []interface{}{}
	if s.rankRepo != nil {
		if rows, err := s.rankRepo.ListRanks(ctx, "hula", s.seasonKey(), 20); err == nil {
			for _, r := range rows {
				ranks = append(ranks, map[string]interface{}{
					"cid":   r.CharacterID,
					"cName": r.CharName,
					"score": r.Score,
				})
			}
		}
	}
	tData := map[string]interface{}{
		"state":       intFromMap(hl, "state", 1),
		"score":       intFromMap(hl, "score", 0),
		"battleScore": intFromMap(hl, "battleScore", 0),
		"comboScore":  intFromMap(hl, "comboScore", 0),
		"maxComboNum": intFromMap(hl, "maxComboNum", 0),
		"leaderId":    charID,
		"membersArr":  []interface{}{map[string]interface{}{"cid": charID, "name": charName}},
		"hulaData":    map[string]interface{}{"pre": pre, "queue": queue},
	}
	return map[string]interface{}{
		"tData": tData,
		"rank":  ranks,
	}
}
