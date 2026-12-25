// Skills of the worn divine artifacts, main and sub alike. Sync makes the skill list hold exactly the skills of the worn,
// unbroken pieces: a skill shared by two pieces stays until the last one is taken off, and a piece made before its skills
// were rolled gets them the first time it is seen worn. The useEnv 5 skills come from artifacts only.
// AggregateCharacterStatBonuses adds the passives to the character panel and to battles; one skill counts once.
package magicweapon

import (
	"context"
	"slices"

	appitem "mcgame-server/internal/application/item"
	appskill "mcgame-server/internal/application/skill"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type SkillGranter struct {
	items    *appitem.Service
	skills   *appskill.Service
	gameData *gamedata.Manager
	logger   *zap.Logger
}

func NewSkillGranter(items *appitem.Service, skills *appskill.Service, gameData *gamedata.Manager, logger *zap.Logger) *SkillGranter {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &SkillGranter{items: items, skills: skills, gameData: gameData, logger: logger}
}

func (g *SkillGranter) Sync(ctx context.Context, charID int64) error {
	if g == nil || g.items == nil || g.skills == nil {
		return nil
	}
	if err := g.items.EnsureWornArtifactSkills(ctx, charID); err != nil {
		return err
	}
	wanted, err := g.wornSkills(ctx, charID)
	if err != nil {
		return err
	}
	known, err := g.skills.GetAllSkills(ctx, charID)
	if err != nil {
		return err
	}
	for _, entry := range known {
		if entry == nil || slices.Contains(wanted, entry.SkillID) {
			continue
		}
		if tpl := g.gameData.GetSkill(entry.SkillID); tpl == nil || int(tpl.UseEnv) != domainmw.SkillUseEnv {
			continue
		}
		if err := g.skills.RevokeSkillBySID(ctx, charID, entry.SkillID); err != nil {
			return err
		}
	}
	for _, skillID := range wanted {
		if _, err := g.skills.GrantSkillUnchecked(ctx, charID, skillID); err != nil {
			g.logger.Warn("Divine artifact skill not granted", zap.Int64("char_id", charID), zap.Int("skill_id", skillID), zap.Error(err))
		}
	}
	return nil
}

func (g *SkillGranter) wornSkills(ctx context.Context, charID int64) ([]int, error) {
	worn, err := g.items.WornArtifacts(ctx, charID)
	if err != nil {
		return nil, err
	}
	var out []int
	for _, piece := range worn {
		if domainmw.IsBroken(piece) {
			continue
		}
		for _, id := range domainmw.Skills(piece) {
			if tpl := g.gameData.GetSkill(id); tpl != nil && int(tpl.UseEnv) == domainmw.SkillUseEnv && !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
	}
	return out, nil
}

func (g *SkillGranter) AggregateCharacterStatBonuses(ctx context.Context, charID int64) domainchar.EquipmentStatBonuses {
	bonuses := domainchar.NewEquipmentStatBonuses()
	if g == nil || g.items == nil || g.gameData == nil {
		return bonuses
	}
	skills, err := g.wornSkills(ctx, charID)
	if err != nil {
		g.logger.Warn("Divine artifact passives not counted", zap.Int64("char_id", charID), zap.Error(err))
		return bonuses
	}
	for _, id := range skills {
		tpl := g.gameData.GetSkill(id)
		if int(tpl.Kind) != domainmw.SkillPassive {
			continue
		}
		if resist := domainmw.DebuffResistOf(id); resist > 0 {
			bonuses.AddFloat(domainchar.PropDebuffResist, resist)
			continue
		}
		appstatfeature.ApplyBuffTemplateBonus(&bonuses, g.gameData.GetBuff(int(tpl.BuffID)))
	}
	return bonuses
}
