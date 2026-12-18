// Round-by-round Pet PVE battle simulation and bounded replay cache for replayPetPVEFight.
package pet

import (
	"fmt"

	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	domainpetarena "mcgame-server/internal/domain/petarena"
)

const ppveMaxCachedReplays = 500

type PPVEReplayData struct {
	BattleStart map[string]interface{}
	Rounds      []interface{}
}

func (s *PPVEService) storeReplay(replayID string, data *PPVEReplayData) {
	if s == nil || replayID == "" || data == nil {
		return
	}
	s.replayMu.Lock()
	defer s.replayMu.Unlock()
	if s.replays == nil {
		s.replays = make(map[string]*PPVEReplayData)
	}
	if _, exists := s.replays[replayID]; !exists && len(s.replays) >= ppveMaxCachedReplays {
		if len(s.replayOrder) > 0 {
			oldest := s.replayOrder[0]
			s.replayOrder = s.replayOrder[1:]
			delete(s.replays, oldest)
		}
	}
	s.replays[replayID] = data
	s.replayOrder = append(s.replayOrder, replayID)
}

func (s *PPVEService) GetReplay(replayID string) (map[string]interface{}, []interface{}, bool) {
	if s == nil || replayID == "" {
		return nil, nil, false
	}
	s.replayMu.RLock()
	defer s.replayMu.RUnlock()
	if len(s.replays) == 0 {
		return nil, nil, false
	}
	rec := s.replays[replayID]
	if rec == nil {
		return nil, nil, false
	}
	return rec.BattleStart, rec.Rounds, true
}

func petCreatureCode(p *domainpet.Pet, key string) int64 {
	if p == nil || p.CreatureData == nil {
		return 0
	}
	switch v := p.CreatureData[key].(type) {
	case int:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	default:
		return 0
	}
}

func simulatePPVEReplay(charID int64, floor int, pets []*domainpet.Pet, replayID string) (*domainpetarena.BattleResult, *PPVEReplayData) {
	attacker := pickPrimaryPPVEAttacker(charID, pets)
	defender := buildPPVEDefenderPet(floor)
	sim := domainpetarena.NewBattleSimulator()
	res := sim.SimulateBattle(attacker, defender, 1000+floor*10, 1000+floor*10)

	cList := map[string]interface{}{
		"15": map[string]interface{}{
			"id":        attacker.ID,
			"name":      attacker.Name,
			"side":      int(domaincombat.SidePlayer),
			"type":      int(domaincombat.ParticipantTypePet),
			"level":     attacker.Level,
			"hp":        attacker.MaxHP,
			"maxHp":     attacker.MaxHP,
			"mp":        attacker.MaxMP,
			"maxMp":     attacker.MaxMP,
			"pos":       15,
			"resCode":   petCreatureCode(attacker, "resCode"),
			"iconCode":  petCreatureCode(attacker, "iconCode"),
			"colorCode": petCreatureCode(attacker, "colorCode"),
		},
		"5": map[string]interface{}{
			"id":        defender.ID,
			"name":      defender.Name,
			"side":      int(domaincombat.SideEnemy),
			"type":      int(domaincombat.ParticipantTypePet),
			"level":     defender.Level,
			"hp":        defender.MaxHP,
			"maxHp":     defender.MaxHP,
			"mp":        defender.MaxMP,
			"maxMp":     defender.MaxMP,
			"pos":       5,
			"resCode":   int64(0),
			"iconCode":  int64(0),
			"colorCode": int64(0),
		},
	}

	battleStart := map[string]interface{}{
		"battleFieldId": replayID,
		"cList":         cList,
		"guest":         false,
		"sneakFlag":     0,
		"bossFlag":      false,
		"airBattle":     false,
		"battleType":    int(domaincombat.BattleTypePVE),
		"mapId":         9,
	}

	frames := make([]interface{}, 0, len(res.Rounds))
	for _, r := range res.Rounds {
		group := make([]interface{}, 0, 2)
		if r.AttackerDamage > 0 {
			group = append(group, map[string]interface{}{
				"sid":    fmt.Sprintf("%d", attacker.ID),
				"tid":    fmt.Sprintf("%d", defender.ID),
				"bid":    int(domaincombat.ActionTypeAttack),
				"result": r.AttackerDamage,
				"sSObj":  map[string]interface{}{"hp": r.AttackerHP},
				"tSObj":  map[string]interface{}{"hp": r.DefenderHP},
				"delay":  350,
				"end":    false,
			})
		}
		if r.DefenderDamage > 0 {
			group = append(group, map[string]interface{}{
				"sid":    fmt.Sprintf("%d", defender.ID),
				"tid":    fmt.Sprintf("%d", attacker.ID),
				"bid":    int(domaincombat.ActionTypeAttack),
				"result": r.DefenderDamage,
				"sSObj":  map[string]interface{}{"hp": r.DefenderHP},
				"tSObj":  map[string]interface{}{"hp": r.AttackerHP},
				"delay":  350,
				"end":    false,
			})
		}
		if len(group) > 0 {
			frames = append(frames, group)
		}
	}
	return res, &PPVEReplayData{
		BattleStart: battleStart,
		Rounds:      frames,
	}
}

func pickPrimaryPPVEAttacker(charID int64, pets []*domainpet.Pet) *domainpet.Pet {
	var best *domainpet.Pet
	for _, p := range pets {
		if p != nil && (best == nil || p.Level > best.Level) {
			best = p
		}
	}
	if best == nil {
		best = &domainpet.Pet{
			ID:              charID*100 + 1,
			Name:            "Pet",
			Level:           30,
			GrowRate:        1.2,
			AptStrength:     1200,
			AptStamina:      1000,
			AptAgility:      1000,
			AptIntelligence: 800,
			AptEnergy:       800,
		}
	}
	clone := *best
	if clone.ID <= 0 {
		clone.ID = charID*100 + 1
	}
	if clone.Level <= 0 {
		clone.Level = 1
	}
	if clone.Name == "" {
		clone.Name = "Pet"
	}
	if clone.GrowRate <= 0 {
		clone.GrowRate = 1.0
	}
	baseApt := clone.AptStrength
	if baseApt < 600 {
		baseApt = 600
	}
	if clone.AptStrength <= 0 {
		clone.AptStrength = baseApt
	}
	if clone.AptStamina <= 0 {
		clone.AptStamina = baseApt
	}
	if clone.AptAgility <= 0 {
		clone.AptAgility = baseApt
	}
	if clone.AptIntelligence <= 0 {
		clone.AptIntelligence = baseApt
	}
	if clone.AptEnergy <= 0 {
		clone.AptEnergy = baseApt
	}
	if len(clone.CreatureData) == 0 {
		clone.CreatureData = map[string]interface{}{
			"id":              1,
			"attStrength":     10,
			"attAgility":      10,
			"attStamina":      10,
			"attIntelligence": 10,
			"attEnergy":       10,
		}
	}
	clone.RecalculateStats()
	if clone.MaxHP <= 0 {
		clone.MaxHP = 500 + clone.Level*60 + clone.AptStamina/2
	}
	if clone.MaxMP <= 0 {
		clone.MaxMP = 200 + clone.Level*20
	}
	return &clone
}

func buildPPVEDefenderPet(floor int) *domainpet.Pet {
	if floor < 1 {
		floor = 1
	}
	baseStat := 4 + floor
	p := &domainpet.Pet{
		ID:              int64(900000 + floor),
		Name:            fmt.Sprintf("Tháp Tầng %d", floor),
		Level:           floor,
		GrowRate:        1.0,
		AptStrength:     200 + floor*20,
		AptStamina:      200 + floor*20,
		AptAgility:      150 + floor*12,
		AptIntelligence: 150 + floor*12,
		AptEnergy:       150 + floor*12,
		CreatureData: map[string]interface{}{
			"id":              1,
			"attStrength":     baseStat,
			"attAgility":      baseStat,
			"attStamina":      baseStat,
			"attIntelligence": baseStat,
			"attEnergy":       baseStat,
		},
	}
	p.RecalculateStats()
	if p.MaxHP <= 0 {
		p.MaxHP = 200 + floor*25
	}
	return p
}
