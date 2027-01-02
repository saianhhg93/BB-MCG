// Enemy formations of battles that have no stats in the database: names and looks of dungeon creatures, stats of a percent table.
package dungeonrun

import (
	"fmt"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/gamedata/models"
)

type CreatureSource interface {
	GetCreature(id int) *models.CreatureTemplate
}

type Fighter struct {
	CreatureID int
	Lead       bool
	HPPct      int
	AtkPct     int
	DefPct     int
}

func BuildRankedFormation(src CreatureSource, spec DungeonSpec, rule BattleRule, difficulty int) ([]appcombat.NPCTemplateData, error) {
	scale, ok := M40Ranks[rule.Rank]
	if !ok {
		return nil, fmt.Errorf("npc %d has no rank", rule.NPCID)
	}
	stat := spec.DifficultyAt(difficulty).StatPct
	fighters := make([]Fighter, 0, 1+len(rule.Followers))
	for i, creatureID := range append([]int{rule.CreatureID}, rule.Followers...) {
		fighters = append(fighters, Fighter{CreatureID: creatureID, Lead: i == 0, HPPct: stat, AtkPct: stat, DefPct: FullPercent})
	}
	out, err := BuildFormation(src, spec.EnemyLevel, scale, fighters)
	if err != nil {
		return nil, fmt.Errorf("npc %d: %w", rule.NPCID, err)
	}
	return out, nil
}

func BuildFormation(src CreatureSource, level int, scale StatScale, fighters []Fighter) ([]appcombat.NPCTemplateData, error) {
	model := src.GetCreature(M40ModelCreatureID)
	if model == nil {
		return nil, fmt.Errorf("model creature %d is missing", M40ModelCreatureID)
	}
	base := appcombat.CalculateCreatureStats(model, level)
	out := make([]appcombat.NPCTemplateData, 0, len(fighters))
	for _, f := range fighters {
		creature := src.GetCreature(f.CreatureID)
		if creature == nil {
			return nil, fmt.Errorf("creature %d is missing", f.CreatureID)
		}
		look := appcombat.CalculateCreatureStats(creature, level)
		look.Life = scaleStat(base.Life, scale.HP) * f.HPPct / FullPercent
		look.Attack = scaleStat(base.Attack, scale.Atk) * f.AtkPct / FullPercent
		look.MagicAttack = scaleStat(base.MagicAttack, scale.Atk) * f.AtkPct / FullPercent
		look.RawDefense, look.Defense = appcombat.ScaleRawDefenseForLevel(base.RawDefenseOrDefense(), level, scale.Def, f.DefPct)
		look.RawMagicDefense, look.MagicDefense = appcombat.ScaleRawDefenseForLevel(base.RawMagicDefenseOrDefense(), level, scale.Def, f.DefPct)
		look.Speed, look.Hit, look.Dodge, look.Critical = base.Speed, base.Hit, base.Dodge, base.Critical
		look.BossFlag = 1
		if !f.Lead {
			look.BossFlag = 2
			look.Life = scaleStat(look.Life, M40FollowerHPPct)
			look.Attack = scaleStat(look.Attack, M40FollowerAtkPct)
			look.MagicAttack = scaleStat(look.MagicAttack, M40FollowerAtkPct)
		}
		out = append(out, look)
	}
	return out, nil
}
