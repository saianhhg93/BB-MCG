// Dungeon-flagged encounter level scaling to the highest-level fighter in the battle roster.
package combat

import (
	"context"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/gamedata/models"
)

func (h *Handler) encounterScaledLevel(ctx context.Context, mapID int, roster []int64, fallbackLevel int) (int, bool) {
	spec, ok := dungeonrun.SpecByMap(mapID)
	if !ok || !spec.ScaleEnemyToMaxLevel {
		return 0, false
	}
	maxLv := fallbackLevel
	if h.charService != nil {
		for _, cid := range roster {
			if ch, err := h.charService.GetByID(ctx, cid); err == nil && ch != nil && ch.Level > maxLv {
				maxLv = ch.Level
			}
		}
	}
	if maxLv <= 0 {
		maxLv = 1
	}
	return maxLv, true
}

func buildEncounterTemplate(creature *models.CreatureTemplate, mc *models.MapCreatureTemplate, mapLevel, initiatorLevel, scaledLevel int, useScaled bool) appcombat.NPCTemplateData {
	if useScaled {
		template := appcombat.CalculateCreatureStats(creature, scaledLevel)
		template.Exp = int(mc.Exp)
		template.ExpMulti = mc.ExpMulti
		template.BossFlag = int(mc.BossFlag)
		template.WithCloud = int(mc.WithCloud)
		template.SkipEncounterNormalize = true
		return template
	}
	level := int(mc.Level)
	if level <= 0 {
		level = int(creature.UseLv)
	}
	if level <= 0 && mapLevel > 0 {
		level = mapLevel
	}
	if level <= 0 {
		level = 10
	}
	template := appcombat.CalculateCreatureStats(creature, level)
	template = appcombat.NormalizeEncounterTemplateForPlayer(template, initiatorLevel)
	template.Exp = int(mc.Exp)
	template.ExpMulti = mc.ExpMulti
	template.BossFlag = int(mc.BossFlag)
	template.WithCloud = int(mc.WithCloud)
	return template
}
