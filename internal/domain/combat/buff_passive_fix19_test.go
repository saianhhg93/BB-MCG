// Regression tests verifying buff skills do not damage allies and passive skills cannot be cast.
package combat

import (
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

func TestTurnExecutor_BuffSkillDoesNotDamageSelfOrAllies(t *testing.T) {
	b := NewBattle(BattleTypePVE, 1)
	player := NewParticipant("1", "Hero", SidePlayer, false)
	player.EntityType = ParticipantTypeCharacter
	player.MaxHP, player.CurrentHP = 1000, 1000
	player.MaxMP, player.CurrentMP = 500, 500
	player.Attack = 500
	player.IsAlive = true
	b.AddParticipant(player)

	enemy := NewParticipant("5", "Mob", SideEnemy, true)
	enemy.EntityType = ParticipantTypeCreature
	enemy.MaxHP, enemy.CurrentHP = 1000, 1000
	enemy.IsAlive = true
	b.AddParticipant(enemy)

	fg := &fakeSkillGetter{
		infos: map[int]*SkillInfo{
			1001: {Template: domainskill.GetSkillTemplate(1001), Kind: 1},
			7059: {
				Template: &domainskill.SkillTemplate{
					ID:         7059,
					Name:       "Tường Thụy",
					SkillType:  domainskill.SkillTypeBuff,
					MPCost:     20,
					Multiplier: 1.0,
				},
				Kind:         1,
				CombatTarget: TargetSelf,
				BuffID:       3441,
				BuffEffect:   StatusDefence,
				BuffRate:     1.0,
				BuffDuration: 2,
			},
			9001: {
				Template: &domainskill.SkillTemplate{
					ID:        9001,
					Name:      "Passive Might",
					SkillType: domainskill.SkillTypePhysical,
				},
				Kind: 2,
			},
		},
	}

	tp := NewTurnProcessor(b, fg)
	actions := tp.executeSkill(player, &BattleCommand{
		ActorID:    player.ID,
		TargetID:   player.ID,
		ActionType: ClientActionSkill,
		SkillID:    7059,
	})
	if player.CurrentHP != 1000 {
		t.Fatalf("buff skill damaged caster: hp=%d, want 1000", player.CurrentHP)
	}
	if len(actions) == 0 || actions[0].Damage != 0 {
		t.Fatalf("expected non-damaging buff action, got %+v", actions)
	}
	if !tp.statusManager.HasEffect(player.ID, StatusDefence) {
		t.Fatalf("expected StatusDefence applied to player")
	}

	passiveActions := tp.executeSkill(player, &BattleCommand{
		ActorID:    player.ID,
		TargetID:   enemy.ID,
		ActionType: ClientActionSkill,
		SkillID:    9001,
	})
	for _, act := range passiveActions {
		if act.SkillID == 9001 {
			t.Fatalf("passive skill 9001 should never execute as a skill action: %+v", act)
		}
	}
}
