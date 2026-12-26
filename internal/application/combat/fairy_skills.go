// Active skills of the guarding fairy for a battle: the fairy service names the skill of each of the five places and
// this file reads what it does from TBL_SKILL and TBL_BUFF (code names buff_elf_1 to buff_elf_16).
//
// Buffs 2, 3, 4, 5, 7 and 11 state their numbers in the prop columns, 13 and 14 in effect_num. The rest state them in the
// description only, and those numbers are the table below, by skill level. Where the row of the target's debuff states
// another number than the skill (Bí Diệm: 10/15/20 against 5/8/13), the skill's own text counts, because that is what the
// player reads when learning it. Chi Ngụy gives no chance ("có tỉ lệ"), so it always works.
package combat

import (
	"context"
	"strconv"
	"strings"

	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
)

const (
	fairyBuffPrefix   = "buff_elf_"
	fairyDebuffRounds = 2
	classHealer       = 3
	healerResistTimes = 1.3

	propDebuffAccuracyID = 32
	propDebuffResistID   = 58

	buffDefenseCut = 2777
	buffPoison     = 2774
	buffManaBurn   = 2780
	buffSilence    = 2783
)

type FairySkillProvider interface {
	BattleSkills(ctx context.Context, charID int64) []int
}

func (s *Service) SetFairySkillProvider(p FairySkillProvider) {
	s.fairySkills = p
}

func (s *Service) applyFairySkills(ctx context.Context, player *domaincombat.Participant, charID int64, classID int) {
	manager := s.getGameDataManager()
	if s.fairySkills == nil || manager == nil || player == nil {
		return
	}
	places := s.fairySkills.BattleSkills(ctx, charID)
	if len(places) == 0 {
		return
	}
	player.FairySkills = make([]*domaincombat.FairySkill, len(places))
	for place, skillID := range places {
		player.FairySkills[place] = fairySkill(manager, player, skillID, classID)
	}
}

func fairySkill(manager *gamedata.Manager, owner *domaincombat.Participant, skillID, classID int) *domaincombat.FairySkill {
	tpl := manager.GetSkill(skillID)
	if skillID <= 0 || tpl == nil {
		return nil
	}
	row := manager.GetBuff(int(tpl.BuffID))
	if row == nil || !strings.HasPrefix(row.CodeName, fairyBuffPrefix) {
		return nil
	}
	family, err := strconv.Atoi(strings.TrimPrefix(row.CodeName, fairyBuffPrefix))
	if err != nil {
		return nil
	}
	level := min(max(int(tpl.Level), 1), 3) - 1
	spec := buildBuffSpec(row, level+1)
	describeFairyBuff(manager, spec, owner, family, level, classID)
	return &domaincombat.FairySkill{
		SkillID: skillID, Buff: spec, Rounds: max(int(tpl.BuffRound), 1), Chance: tpl.BuffRate,
	}
}

func describeFairyBuff(manager *gamedata.Manager, spec *domaincombat.BuffSpec, owner *domaincombat.Participant, family, level, classID int) {
	pick := func(values ...float64) float64 { return values[level] }
	points := func(id int, value float64) {
		spec.Percent, spec.Props = false, []domaincombat.BuffProp{{ID: id, Value: value}}
	}
	debuff := func(id int) *domaincombat.BuffSpec {
		row := manager.GetBuff(id + level)
		if row == nil {
			return nil
		}
		return buildBuffSpec(row, level+1)
	}
	hit := func(chance float64, buff *domaincombat.BuffSpec) *domaincombat.OnHitEffect {
		return &domaincombat.OnHitEffect{Chance: chance, Buff: buff, Rounds: fairyDebuffRounds}
	}
	switch family {
	case 1:
		clearFairyNumbers(spec)
		if owner.MagicAttack > owner.Attack {
			spec.TickMagicMult = pick(10, 20, 30) / 100
		} else {
			spec.TickAttackMult = pick(10, 20, 30) / 100
		}
	case 6:
		clearFairyNumbers(spec)
		resist := pick(5, 7, 12)
		if classID == classHealer {
			resist *= healerResistTimes
		}
		points(propDebuffResistID, resist)
	case 7:
		clearFairyNumbers(spec)
		spec.OnHit = hit(pick(60, 70, 80), debuff(buffDefenseCut))
	case 8:
		clearFairyNumbers(spec)
		poison := debuff(buffPoison)
		if poison != nil {
			clearFairyNumbers(poison)
			poison.Status, poison.Harmful = domaincombat.StatusPoison, true
		}
		spec.OnHit = hit(pick(70, 80, 90), poison)
		spec.OnHit.DamageTick = pick(10, 15, 20)
	case 9:
		clearFairyNumbers(spec)
		burn := debuff(buffManaBurn)
		if burn != nil {
			clearFairyNumbers(burn)
			burn.TickCurMPPct, burn.Harmful = -pick(5, 8, 13), true
		}
		spec.OnHit = hit(pick(10, 20, 30), burn)
	case 10:
		clearFairyNumbers(spec)
		points(propDebuffAccuracyID, pick(5, 7, 12))
	case 12:
		clearFairyNumbers(spec)
		spec.LostHPStep, spec.AttackPerLostHP = 20, pick(2, 3, 5)
	case 15:
		clearFairyNumbers(spec)
		spec.OnHit = hit(pick(3, 5, 7), debuff(buffSilence))
	case 16:
		clearFairyNumbers(spec)
		spec.OnHit = &domaincombat.OnHitEffect{Chance: 100, LifestealPct: pick(10, 20, 30)}
	}
}

func clearFairyNumbers(spec *domaincombat.BuffSpec) {
	*spec = domaincombat.BuffSpec{
		ID: spec.ID, Name: spec.Name, HasIcon: spec.HasIcon, TickEffID: spec.TickEffID,
	}
}
