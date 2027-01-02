// Formation builder applying K1a, K1b, and K2 scaling tables from gamedata templates.
package stagerun

import (
	"fmt"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

func BuildFormation(gm *gamedata.Manager, stageKey string, floor int, maxPlayerLevel int, logger *zap.Logger) ([]appcombat.NPCTemplateData, int, error) {
	if logger == nil {
		logger = zap.NewNop()
	}
	if gm == nil {
		return nil, 0, fmt.Errorf("stage %s floor %d: gamedata manager is nil", stageKey, floor)
	}
	cfg, ok := StageBalanceConfigs[stageKey]
	if !ok {
		return nil, 0, fmt.Errorf("unknown stage key %q", stageKey)
	}
	if floor < 1 || floor > len(cfg.FloorPcts) {
		return nil, 0, fmt.Errorf("stage %s invalid floor %d", stageKey, floor)
	}

	tplCre := gm.GetCreature(cfg.TemplateCreatureID)
	if tplCre == nil {
		logger.Error("stage formation missing template creature", zap.String("stage", stageKey), zap.Int("floor", floor), zap.Int("template_cid", cfg.TemplateCreatureID))
		return nil, 0, fmt.Errorf("stage %s floor %d: missing template creature %d", stageKey, floor, cfg.TemplateCreatureID)
	}

	bossLevel := maxPlayerLevel
	if bossLevel < cfg.MinLevel {
		bossLevel = cfg.MinLevel
	}
	if bossLevel < 1 {
		bossLevel = 1
	}
	minionLevel := bossLevel - MinionLevelDelta
	if minionLevel < 1 {
		minionLevel = 1
	}

	bossBase := appcombat.CalculateCreatureStats(tplCre, bossLevel)
	minionBase := appcombat.CalculateCreatureStats(tplCre, minionLevel)
	floorPct := cfg.FloorPcts[floor-1]
	floorBossHP := scalePct(bossBase.Life, floorPct)
	floorBossAtk := scalePct(bossBase.Attack, floorPct)
	floorBossMAtk := scalePct(bossBase.MagicAttack, floorPct)

	type rawMember struct {
		cid      int
		exp      int
		expMulti float64
	}
	var bossNPCID int
	var bosses []rawMember
	var minions []rawMember

	switch stageKey {
	case StageNineFloor:
		spec, exists := NineFloorFormations[floor]
		if !exists {
			return nil, 0, fmt.Errorf("nine_floor missing formation for floor %d", floor)
		}
		bossNPCID = spec.NPCID
		for _, cid := range spec.BossIDs {
			bosses = append(bosses, rawMember{cid: cid})
		}
		for _, cid := range spec.MinionIDs {
			minions = append(minions, rawMember{cid: cid})
		}
	case StageTrials:
		spec, exists := TrialsFormations[floor]
		if !exists {
			return nil, 0, fmt.Errorf("trials missing formation for floor %d", floor)
		}
		bossNPCID = spec.NPCID
		for _, cid := range spec.BossIDs {
			bosses = append(bosses, rawMember{cid: cid})
		}
		for _, cid := range spec.MinionIDs {
			minions = append(minions, rawMember{cid: cid})
		}
	case StageCorridor:
		bossNPCID = CorridorBossBase + floor
		rows := gm.GetNpcCreaturesByNid(bossNPCID)
		if len(rows) == 0 {
			logger.Error("corridor formation missing npc_creature rows", zap.Int("npc_id", bossNPCID), zap.Int("floor", floor))
			return nil, 0, fmt.Errorf("corridor floor %d: missing npc_creature rows for npc %d", floor, bossNPCID)
		}
		for _, row := range rows {
			m := rawMember{cid: int(row.Cid), exp: int(row.Exp), expMulti: row.ExpMulti}
			if int(row.BossFlag) == 1 {
				bosses = append(bosses, m)
			} else {
				minions = append(minions, m)
			}
		}
	default:
		return nil, 0, fmt.Errorf("unsupported stage key %q", stageKey)
	}

	if len(bosses) == 0 {
		return nil, 0, fmt.Errorf("stage %s floor %d: no boss configured", stageKey, floor)
	}

	dual := len(bosses) >= 2
	result := make([]appcombat.NPCTemplateData, 0, len(bosses)+len(minions))
	for _, b := range bosses {
		cre := gm.GetCreature(b.cid)
		if cre == nil {
			logger.Error("stage formation missing boss creature", zap.String("stage", stageKey), zap.Int("floor", floor), zap.Int("cid", b.cid))
			return nil, 0, fmt.Errorf("stage %s floor %d: missing boss creature %d", stageKey, floor, b.cid)
		}
		t := appcombat.CalculateCreatureStats(cre, bossLevel)
		hp, atk, matk := floorBossHP, floorBossAtk, floorBossMAtk
		if dual {
			hp = scalePct(bossBase.Life, floorPct*DualBossPct/100)
			atk = scalePct(bossBase.Attack, floorPct*DualBossPct/100)
			matk = scalePct(bossBase.MagicAttack, floorPct*DualBossPct/100)
			if hp < 1 {
				hp = scalePct(floorBossHP, DualBossPct)
			}
		}
		t.Life = hp
		t.Attack = atk
		t.MagicAttack = matk
		t.Defense = bossBase.Defense
		t.MagicDefense = bossBase.MagicDefense
		t.RawDefense = bossBase.RawDefense
		t.RawMagicDefense = bossBase.RawMagicDefense
		t.Speed = bossBase.Speed
		t.Hit = bossBase.Hit
		t.Dodge = bossBase.Dodge
		t.Critical = bossBase.Critical
		t.BossFlag = 1
		t.Exp = b.exp
		t.ExpMulti = b.expMulti
		result = append(result, t)
	}

	for _, m := range minions {
		cre := gm.GetCreature(m.cid)
		if cre == nil {
			logger.Error("stage formation missing minion creature", zap.String("stage", stageKey), zap.Int("floor", floor), zap.Int("cid", m.cid))
			return nil, 0, fmt.Errorf("stage %s floor %d: missing minion creature %d", stageKey, floor, m.cid)
		}
		t := appcombat.CalculateCreatureStats(cre, minionLevel)
		t.Life = scalePct(floorBossHP, MinionHPPct)
		t.Attack = scalePct(floorBossAtk, MinionAtkPct)
		t.MagicAttack = scalePct(floorBossMAtk, MinionAtkPct)
		t.Defense = minionBase.Defense
		t.MagicDefense = minionBase.MagicDefense
		t.RawDefense = minionBase.RawDefense
		t.RawMagicDefense = minionBase.RawMagicDefense
		t.Speed = minionBase.Speed
		t.Hit = minionBase.Hit
		t.Dodge = minionBase.Dodge
		t.Critical = minionBase.Critical
		t.BossFlag = 2
		t.Exp = m.exp
		t.ExpMulti = m.expMulti
		result = append(result, t)
	}

	return result, bossNPCID, nil
}

func scalePct(val, pct int) int {
	if val <= 0 || pct <= 0 {
		return 1
	}
	res := int(int64(val) * int64(pct) / 100)
	if res < 1 {
		return 1
	}
	return res
}
