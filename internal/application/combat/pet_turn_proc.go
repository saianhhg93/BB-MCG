// Tịnh Hồn Sam and Tịnh Hồn Sam Ma: the learned passive row holds no numbers. Its chance and its shield are in the
// kind 3 row "(Tịnh Hồn Sam)" of the same level and enhancement; no column links the two, so the pairs are listed here.
// The buff's type says which damage the shield takes (1 physical, 2 magic) and effect_num its share of maximum MP.
package combat

import (
	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

const magicShieldBuffType = 2

var turnProcSkills = map[int]int{
	5352: 5355, 5353: 5356, 5354: 5357,
	5564: 5567, 5565: 5568, 5566: 5569,
	5576: 5579, 5577: 5580, 5578: 5581,
	5379: 5376, 5378: 5375, 5377: 5374,
	5575: 5572, 5574: 5571, 5573: 5570,
	5587: 5584, 5586: 5583, 5585: 5582,
}

func petTurnProc(manager *gamedata.Manager, passive *gamedatamodels.SkillTemplate) *combat.TurnProc {
	proc := manager.GetSkill(turnProcSkills[int(passive.ID)])
	if proc == nil {
		return nil
	}
	row := manager.GetBuff(int(proc.BuffID))
	if row == nil || row.EffectNum <= 0 {
		return nil
	}
	spec := buildBuffSpec(row, int(proc.Level))
	spec.PoolMPPct, spec.PoolMagic, spec.Harmful = row.EffectNum, int(row.Type) == magicShieldBuffType, false
	return &combat.TurnProc{Chance: proc.BuffRate, Buff: spec}
}
