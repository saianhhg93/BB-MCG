// Simulated MCZD battle rounds and bounded FIFO replay cache for replayMCZDFight (ID 83).
package phase6events

import (
	"fmt"
	"sync"

	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	domainpetarena "mcgame-server/internal/domain/petarena"
)

const mczdMaxCachedReplays = 200

type mczdReplayRecord struct {
	BattleStart map[string]interface{}
	Rounds      []interface{}
}

var (
	mczdReplayMu    sync.RWMutex
	mczdReplayStore = make(map[string]*mczdReplayRecord)
	mczdReplayOrder []string
)

func buildSyntheticMCZDPet(id int64, name string, level, apt int) *domainpet.Pet {
	p := &domainpet.Pet{
		ID:              id,
		Name:            name,
		Level:           level,
		GrowRate:        1.1,
		AptStrength:     apt,
		AptStamina:      apt,
		AptAgility:      apt,
		AptIntelligence: apt,
		AptEnergy:       apt,
		CreatureData: map[string]interface{}{
			"id":              1,
			"attStrength":     10,
			"attAgility":      10,
			"attStamina":      10,
			"attIntelligence": 10,
			"attEnergy":       10,
		},
	}
	p.RecalculateStats()
	if p.MaxHP <= 0 {
		p.MaxHP = 500 + level*40
	}
	return p
}

func simulateMCZDRound(bid string, charID int64, pos int, charLevel int) bool {
	if charLevel < 1 {
		charLevel = 50
	}
	atk := buildSyntheticMCZDPet(charID*10+int64(pos), fmt.Sprintf("Chiến Thú %d", pos), charLevel, 1000+pos*20)
	def := buildSyntheticMCZDPet(900000+int64(pos), fmt.Sprintf("Đối Thủ %d", pos), max(1, charLevel-2), 800+pos*15)
	sim := domainpetarena.NewBattleSimulator()
	res := sim.SimulateBattle(atk, def, 1200, 1200)

	battleStart := map[string]interface{}{
		"battleFieldId": bid,
		"cList": map[string]interface{}{
			"15": map[string]interface{}{
				"id": atk.ID, "name": atk.Name, "side": int(domaincombat.SidePlayer),
				"type": int(domaincombat.ParticipantTypePet), "level": atk.Level,
				"hp": atk.MaxHP, "maxHp": atk.MaxHP, "mp": atk.MaxMP, "maxMp": atk.MaxMP, "pos": 15,
			},
			"5": map[string]interface{}{
				"id": def.ID, "name": def.Name, "side": int(domaincombat.SideEnemy),
				"type": int(domaincombat.ParticipantTypePet), "level": def.Level,
				"hp": def.MaxHP, "maxHp": def.MaxHP, "mp": def.MaxMP, "maxMp": def.MaxMP, "pos": 5,
			},
		},
		"guest":      false,
		"sneakFlag":  0,
		"bossFlag":   false,
		"airBattle":  false,
		"battleType": int(domaincombat.BattleTypePVE),
		"mapId":      9,
	}

	frames := make([]interface{}, 0, len(res.Rounds))
	for _, r := range res.Rounds {
		group := make([]interface{}, 0, 2)
		if r.AttackerDamage > 0 {
			group = append(group, map[string]interface{}{
				"sid": fmt.Sprintf("%d", atk.ID), "tid": fmt.Sprintf("%d", def.ID),
				"bid": int(domaincombat.ActionTypeAttack), "result": r.AttackerDamage,
				"sSObj": map[string]interface{}{"hp": r.AttackerHP},
				"tSObj": map[string]interface{}{"hp": r.DefenderHP},
				"delay": 350, "end": false,
			})
		}
		if r.DefenderDamage > 0 {
			group = append(group, map[string]interface{}{
				"sid": fmt.Sprintf("%d", def.ID), "tid": fmt.Sprintf("%d", atk.ID),
				"bid": int(domaincombat.ActionTypeAttack), "result": r.DefenderDamage,
				"sSObj": map[string]interface{}{"hp": r.DefenderHP},
				"tSObj": map[string]interface{}{"hp": r.AttackerHP},
				"delay": 350, "end": false,
			})
		}
		if len(group) > 0 {
			frames = append(frames, group)
		}
	}

	mczdReplayMu.Lock()
	if _, exists := mczdReplayStore[bid]; !exists && len(mczdReplayStore) >= mczdMaxCachedReplays {
		if len(mczdReplayOrder) > 0 {
			oldest := mczdReplayOrder[0]
			mczdReplayOrder = mczdReplayOrder[1:]
			delete(mczdReplayStore, oldest)
		}
	}
	mczdReplayStore[bid] = &mczdReplayRecord{BattleStart: battleStart, Rounds: frames}
	mczdReplayOrder = append(mczdReplayOrder, bid)
	mczdReplayMu.Unlock()
	return res.AttackerWon
}

func (s *Service) GetMCZDReplay(bid string) (map[string]interface{}, []interface{}, bool) {
	if bid == "" {
		return nil, nil, false
	}
	mczdReplayMu.RLock()
	rec := mczdReplayStore[bid]
	mczdReplayMu.RUnlock()
	if rec == nil {
		return nil, nil, false
	}
	return rec.BattleStart, rec.Rounds, true
}
