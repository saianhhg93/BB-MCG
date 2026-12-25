// What the worn artifacts do in a battle besides the character stats; one skill counts once.
package magicweapon

import (
	"context"

	domainmw "mcgame-server/internal/domain/magicweapon"

	"go.uber.org/zap"
)

func (g *SkillGranter) BattleEffects(ctx context.Context, charID int64) domainmw.BattleEffects {
	var effects domainmw.BattleEffects
	if g == nil || g.items == nil || g.gameData == nil {
		return effects
	}
	skills, err := g.wornSkills(ctx, charID)
	if err != nil {
		g.logger.Warn("Divine artifact battle effects not counted", zap.Int64("char_id", charID), zap.Error(err))
		return effects
	}
	for _, id := range skills {
		tpl := g.gameData.GetSkill(id)
		if int(tpl.Kind) != domainmw.SkillPassive {
			continue
		}
		effects.AddSkill(id)
		if buff := g.gameData.GetBuff(int(tpl.BuffID)); buff != nil {
			effects.AddProp(int(buff.Prop1), buff.PropNum1)
		}
	}
	return effects
}
