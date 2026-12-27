// Enemy formations of battles that have no rows in the database: names and looks of dungeon creatures, stats of the M40 table.
package dungeonrun

import (
	"fmt"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/gamedata/models"
)

type CreatureSource interface {
	GetCreature(id int) *models.CreatureTemplate
}

func BuildRankedFormation(src CreatureSource, spec DungeonSpec, rule BattleRule, difficulty int) ([]appcombat.NPCTemplateData, error) {
	scale, ok := M40Ranks[rule.Rank]
	if !ok {
		return nil, fmt.Errorf("npc %d has no rank", rule.NPCID)
	}
	model := src.GetCreature(M40ModelCreatureID)
	if model == nil {
		return nil, fmt.Errorf("model creature %d is missing", M40ModelCreatureID)
	}
	base := appcombat.CalculateCreatureStats(model, spec.EnemyLevel)
	stat := spec.DifficultyAt(difficulty).StatPct
	lead := base
	lead.Life = scaleStat(base.Life, scale.HP) * stat / FullPercent
	lead.Attack = scaleStat(base.Attack, scale.Atk) * stat / FullPercent
	lead.MagicAttack = scaleStat(base.MagicAttack, scale.Atk) * stat / FullPercent
	lead.Defense = scaleStat(base.Defense, scale.Def)
	lead.MagicDefense = scaleStat(base.MagicDefense, scale.Def)
	follower := lead
	follower.Life = scaleStat(lead.Life, M40FollowerHPPct)
	follower.Attack = scaleStat(lead.Attack, M40FollowerAtkPct)
	follower.MagicAttack = scaleStat(lead.MagicAttack, M40FollowerAtkPct)

	out := make([]appcombat.NPCTemplateData, 0, 1+len(rule.Followers))
	for i, creatureID := range append([]int{rule.CreatureID}, rule.Followers...) {
		creature := src.GetCreature(creatureID)
		if creature == nil {
			return nil, fmt.Errorf("npc %d: creature %d is missing", rule.NPCID, creatureID)
		}
		stats, flag := lead, 1
		if i > 0 {
			stats, flag = follower, 2
		}
		look := appcombat.CalculateCreatureStats(creature, spec.EnemyLevel)
		look.Life, look.Attack, look.MagicAttack = stats.Life, stats.Attack, stats.MagicAttack
		look.Defense, look.MagicDefense = stats.Defense, stats.MagicDefense
		look.Speed, look.Hit, look.Dodge, look.Critical = stats.Speed, stats.Hit, stats.Dodge, stats.Critical
		look.BossFlag = flag
		out = append(out, look)
	}
	return out, nil
}
