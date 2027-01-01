// FIX_111-4: enemies cast in turn by seat, heal the weakest ally, and knock out, poison or heal by the effect of their skill.
package combat

import (
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

func TestEnemiesCastInTurnBySeat(t *testing.T) {
	rules := &BattleRules{EnemySkills: map[int][]int{5: {900, 0, 0}, 6: {0, 901}}, HealSkills: []int{901}}
	b, _ := ruledBattle(rules, foe("a", 5, 100, 2), foe("b", 5, 100, 2), foe("c", 6, 100, 2))
	a, second, healer := b.GetParticipant("a"), b.GetParticipant("b"), b.GetParticipant("c")
	for round, want := range map[int][2]int{1: {900, 0}, 2: {0, 0}, 3: {0, 900}, 4: {900, 0}} {
		b.CurrentRound = round
		for i, npc := range []*Participant{a, second} {
			got := 0
			if cmd := b.ruledCommand(npc); cmd != nil {
				got = cmd.SkillID
			}
			if got != want[i] {
				t.Fatalf("round %d seat %d casts %d, want %d", round, i, got, want[i])
			}
		}
	}
	b.CurrentRound = 2
	if cmd := b.ruledCommand(healer); cmd != nil {
		t.Fatal("nobody is wounded, the healer attacks")
	}
	a.CurrentHP, second.CurrentHP = 60, 30
	if cmd := b.ruledCommand(healer); cmd == nil || cmd.TargetID != "b" || cmd.SkillID != 901 {
		t.Fatalf("the healer must pick the weakest ally, got %+v", cmd)
	}
}

func TestCreatureSkillEffects(t *testing.T) {
	skills := &fakeSkillGetter{infos: map[int]*SkillInfo{
		900: {Template: &domainskill.SkillTemplate{ID: 900, SkillType: domainskill.SkillTypePhysical, Multiplier: 1, Range: 1}, CombatTarget: TargetEnemy, BuffID: 90015, BuffRate: 1, BuffDuration: 2,
			CreatureDebuff: &BuffSpec{ID: 90015, Status: StatusPoison, Harmful: true, TickCurHPPct: -20}},
		901: {Template: &domainskill.SkillTemplate{ID: 901, SkillType: domainskill.SkillTypeHeal, Multiplier: 1}, CombatTarget: TargetSelf, HealMaxHPPct: 30},
	}}
	b, hero := ruledBattle(nil, foe("a", 5, 1000, 1))
	hero.MaxHP, hero.CurrentHP = 100_000, 100_000
	npc := b.GetParticipant("a")
	tp := NewTurnProcessor(b, skills)
	for range 50 {
		tp.executeSkill(npc, &BattleCommand{ActorID: "a", TargetID: hero.ID, ActionType: ClientActionSkill, SkillID: 900})
	}
	poisoned := false
	for _, effect := range b.StatusManager.effects[hero.ID] {
		poisoned = poisoned || (effect.Buff != nil && effect.Buff.TickCurHPPct == -20)
	}
	if !poisoned {
		t.Fatal("a damage skill of a creature must leave its own poison")
	}
	npc.CurrentHP = 100
	tp.executeSkill(npc, &BattleCommand{ActorID: "a", TargetID: "a", ActionType: ClientActionSkill, SkillID: 901})
	if npc.CurrentHP != 400 {
		t.Fatalf("healed to %d, want 30%% of maximum", npc.CurrentHP)
	}
}
