// Attaches the pet profile to a skill and fixes the targets of rows whose target_type does not say which side they are for.
//
// A gem skill ("Bảo Thạch*…") describes only what the gem improves, so everything it leaves out comes from the skill the
// gem was set on, and its damage is at least a tenth above that skill's.
package combat

import (
	"strings"

	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	gamedatamodels "mcgame-server/internal/gamedata/models"
)

func attachPetProfile(manager *gamedata.Manager, info *combat.SkillInfo, tpl *gamedatamodels.SkillTemplate) {
	if info == nil || !isPetSkill(tpl) {
		return
	}
	info.Pet = buildPetSkillProfile(manager, tpl)
	if source := manager.GetSkill(int(tpl.RestoreStoneSid)); source != nil && int(tpl.RestoreStoneSid) > 0 && source.ID != tpl.ID {
		inheritStoneProfile(info.Pet, buildPetSkillProfile(manager, source))
	}
	target := info.CombatTarget
	switch int(tpl.TargetType) {
	case gamedataTargetAny:
		target = combat.TargetTeam
		if info.Pet.Class == combat.PetSkillDamage || petBuffHarms(info.Pet) {
			target = combat.TargetEnemy
		} else if info.Pet.Class == combat.PetSkillCleanse {
			target = combat.TargetAll
		}
	case gamedataTargetAlly:
		target = combat.TargetTeam
	case gamedataTargetFoe:
		target = combat.TargetEnemy
	}
	info.Pet.Target = target
	info.Pet.Area = info.AreaType
	if int(tpl.AreaAttack) <= 0 && int(tpl.TargetNum) > 1 && !strings.Contains(cleanSkillText(tpl.Description), "1 mục tiêu") {
		info.Pet.Area = combat.AreaRandom
	}
}

func petBuffHarms(profile *combat.PetSkillProfile) bool {
	return len(profile.Buffs) > 0 && profile.Buffs[0].Harmful
}

func inheritStoneProfile(stone, source *combat.PetSkillProfile) {
	if stone.Class != source.Class {
		return
	}
	stone.Multiplier = max(stone.Multiplier, source.Multiplier*1.1)
	if len(stone.LowHP) == 0 {
		stone.LowHP = source.LowHP
	}
	stone.Fixed = stone.Fixed || source.Fixed
	stone.NoBoss = stone.NoBoss || source.NoBoss
	stone.ExecuteWounded = stone.ExecuteWounded || source.ExecuteWounded
	stone.DispelAll = stone.DispelAll || source.DispelAll
	stone.MaxMarks = max(stone.MaxMarks, source.MaxMarks)
	if stone.SelfStun == combat.SelfStunNever {
		stone.SelfStun = source.SelfStun
	}
	if len(stone.Buffs) == 0 {
		stone.Buffs, stone.PickOneBuff, stone.BuffOnCaster = source.Buffs, source.PickOneBuff, source.BuffOnCaster
		stone.BuffRate, stone.BuffRounds = max(stone.BuffRate, source.BuffRate), max(stone.BuffRounds, source.BuffRounds)
	}
	for _, field := range []struct{ own, base *float64 }{
		{&stone.TargetMaxHPPct, &source.TargetMaxHPPct}, {&stone.TargetCurHPPct, &source.TargetCurHPPct},
		{&stone.TargetDefensePct, &source.TargetDefensePct}, {&stone.SelfMaxHPPct, &source.SelfMaxHPPct},
		{&stone.BonusAttackMult, &source.BonusAttackMult}, {&stone.BonusChance, &source.BonusChance},
		{&stone.ExecuteChance, &source.ExecuteChance}, {&stone.LifestealPct, &source.LifestealPct},
		{&stone.KillHealLostPct, &source.KillHealLostPct}, {&stone.SelfHealMaxPct, &source.SelfHealMaxPct},
		{&stone.HealTargetMaxPct, &source.HealTargetMaxPct}, {&stone.HealCasterMPPct, &source.HealCasterMPPct},
		{&stone.DrainMPPct, &source.DrainMPPct}, {&stone.CleanseChance, &source.CleanseChance},
		{&stone.DispelChance, &source.DispelChance}, {&stone.RepeatChance, &source.RepeatChance},
	} {
		*field.own = max(*field.own, *field.base)
	}
}
