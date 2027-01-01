// Builds the enemies of each park fight from the M54 table, and the battle rules that make each stage different.
package skypark

import (
	"fmt"
	"maps"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
)

const (
	bossFlagTarget = 1
	bossFlagOther  = 2
	noSlot         = -1
)

type Fight struct {
	Host int
	Slot int
}

func (s *Service) Enemies(k *Park, f Fight, powerPct, fighters int) ([]appcombat.NPCTemplateData, error) {
	units, ok := formations[f.Host]
	if !ok {
		return nil, fmt.Errorf("npc %d has no park fight", f.Host)
	}
	life, attack := powerPct*teamLifePct[min(max(fighters, 1), TeamMax)-1]/100, powerPct
	if k.Easy {
		life, attack = life*(100-EasyCutPct)/100, attack*(100-EasyCutPct)/100
	}
	var line []dungeonrun.Fighter
	var targets []bool
	for _, u := range units {
		for range u.Count {
			line = append(line, dungeonrun.Fighter{
				CreatureID: u.CreatureID, Lead: true, HPPct: u.LifePct, AtkPct: u.AtkPct, DefPct: dungeonrun.FullPercent,
			})
			targets = append(targets, u.Target)
		}
	}
	out, err := dungeonrun.BuildFormation(s.data, k.Level, unitScale, line)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Life = max(out[i].Life*life/100, 1)
		out[i].Attack, out[i].MagicAttack = out[i].Attack*attack/100, out[i].MagicAttack*attack/100
		out[i].BossFlag = bossFlagOther
		if targets[i] {
			out[i].BossFlag = bossFlagTarget
		}
	}
	return out, nil
}

func (k *Park) BattleContext(runID int64, f Fight) *combatdomain.BossContext {
	rules := &combatdomain.BattleRules{EnemySkills: maps.Clone(enemySkills), HealSkills: healSkills}
	switch k.Stage {
	case StageSpeed:
		rules.MaxRounds = SpeedRounds
	case StageSniper:
		rules.CaptiveID = innocentID
	}
	return &combatdomain.BossContext{
		BossNID: f.Host, Source: "stage", StageKey: StageKey, StageFloor: k.Stage, InstanceRunID: runID, SpawnSlot: f.Slot, Rules: rules,
	}
}
