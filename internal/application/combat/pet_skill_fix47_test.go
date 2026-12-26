// FIX_47 regression tests of the active pet skills, run on real skill and buff rows: every one of the 133 different
// battle effects must pay its cost, stay playable on both clients and change something a player can see. Hiệp Ước Tử Thần
// (3191) is the exception: its row has no buff, amount or description, so there is no effect to apply.
package combat

import (
	"fmt"
	"testing"

	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/testsupport/petseed"
)

const skillWithoutData = 3191

type fix47Fight struct {
	battle              *combat.Battle
	owner, pet, partner *combat.Participant
	foes                []*combat.Participant
	turn                *combat.TurnProcessor
}

func newFix47Fight(adapter combat.SkillGetter) *fix47Fight {
	f := &fix47Fight{battle: combat.NewBattle(combat.BattleTypePVE, 1)}
	f.battle.Start()
	add := func(id string, side combat.Side, kind combat.ParticipantType, position int) *combat.Participant {
		p := combat.NewParticipant(id, id, side, side == combat.SideEnemy)
		p.EntityType, p.EntityID, p.Position, p.Level = kind, int64(position+1), position, 100
		p.MaxHP, p.CurrentHP, p.MaxMP, p.CurrentMP = 100000, 50000, 10000, 5000
		p.Attack, p.MagicAttack, p.Defense, p.MagicDefense, p.Spirit = 2000, 2000, 100, 100, 2000
		p.Hit, p.Speed = 100000, 100-position
		f.battle.AddParticipant(p)
		return p
	}
	f.owner = add("1", combat.SidePlayer, combat.ParticipantTypeCharacter, 10)
	f.pet = add("pet_9", combat.SidePlayer, combat.ParticipantTypePet, 15)
	f.partner = add("pet_8", combat.SidePlayer, combat.ParticipantTypePet, 16)
	f.owner.EntityID, f.pet.OwnerID, f.partner.OwnerID, f.pet.Speed = 1, 1, 8, 9999
	for position := 0; position < 5; position++ {
		f.foes = append(f.foes, add("npc_"+string(rune('1'+position)), combat.SideEnemy, combat.ParticipantTypeCreature, position))
	}
	f.turn = combat.NewTurnProcessor(f.battle, adapter)
	return f
}

func (f *fix47Fight) curse(p *combat.Participant) {
	f.battle.StatusManager.AddEffect(p.ID, combat.NewStatusEffect(combat.StatusPoison, 3, 0, "npc_1"))
}

func (f *fix47Fight) all() []*combat.Participant {
	return append([]*combat.Participant{f.owner, f.pet, f.partner}, f.foes...)
}

type fix47State struct {
	hp, mp  int
	effects string
	alive   bool
}

func (f *fix47Fight) state() map[string]fix47State {
	out := map[string]fix47State{}
	for _, p := range f.all() {
		effects := ""
		for _, e := range f.battle.StatusManager.GetEffects(p.ID) {
			effects += fmt.Sprint(e.Type, e.Buff != nil, " ")
		}
		out[p.ID] = fix47State{p.CurrentHP, p.CurrentMP, effects, p.IsAlive}
	}
	return out
}

func (f *fix47Fight) cast(t *testing.T, skillID int, target string) []*combat.BattleAction {
	t.Helper()
	f.turn.SetCommand(&combat.BattleCommand{ActorID: f.pet.ID, TargetID: target, ActionType: combat.ClientActionSkill, SkillID: skillID})
	actions := f.turn.ProcessNextActor().Actions
	for _, step := range combat.BuildPlaybackRounds(actions) {
		for _, dto := range step {
			sSObj, _ := dto["sSObj"].(map[string]interface{})
			tSObj, _ := dto["tSObj"].(map[string]interface{})
			bid, _ := dto["bid"].(int)
			delay, _ := dto["delay"].(int)
			tid, _ := dto["tid"].(int)
			specials := 0
			hasBullet, hasGlobal := false, false
			for _, m := range []map[string]interface{}{sSObj, tSObj} {
				if v, ok := m["bullet"]; ok && v != nil {
					specials++
					hasBullet = true
				}
				if v, ok := m["gfe"]; ok && v != nil {
					specials++
					hasGlobal = true
				}
				if v, ok := m["gbe"]; ok && v != nil {
					specials++
					hasGlobal = true
				}
			}
			if bid != 11500 && specials != 0 {
				t.Fatalf("skill %d: bid=%d must not carry bullet/gfe/gbe: %v", skillID, bid, dto)
			}
			if bid == 11500 && (specials != 1 || (hasBullet && tid < 0) || (hasGlobal && delay <= 0)) {
				t.Fatalf("skill %d: action never ends on the client: %v", skillID, dto)
			}
		}
	}
	return actions
}

func castSkill(actions []*combat.BattleAction, skillID int) bool {
	for _, action := range actions {
		if action != nil && action.SkillID == skillID {
			return true
		}
	}
	return false
}

func fix47Target(f *fix47Fight, profile *combat.PetSkillProfile) string {
	switch profile.Target {
	case combat.TargetEnemy, combat.TargetEnemyPlayer, combat.TargetEnemyCreature, combat.TargetEnemyNoBoss:
		return f.foes[0].ID
	}
	return f.owner.ID
}

func TestFix47_EveryActivePetSkillEffectWorks(t *testing.T) {
	adapter := NewGamedataSkillAdapter(petseed.Manager(t))
	tested := 0
	for _, id := range petseed.SkillIDs(t) {
		info := adapter.GetSkillInfo(id)
		if info == nil || info.Pet == nil || info.Kind == 2 || id == skillWithoutData {
			continue
		}
		tested++
		seen, cast := false, false
		for try := 0; try < 150 && !(seen && cast); try++ {
			f := newFix47Fight(adapter)
			if info.Pet.Class == combat.PetSkillRevive {
				f.owner.CurrentHP, f.owner.IsAlive = 0, false
			}
			if info.Pet.Target == combat.TargetEnemyPlayer {
				f.foes[0].EntityType = combat.ParticipantTypeCharacter
			}
			f.pet.CurrentHP, f.pet.CurrentMP = 99000, 9900
			f.curse(f.owner)
			f.curse(f.pet)
			before := f.state()
			cast = castSkill(f.cast(t, id, fix47Target(f, info.Pet)), id) || cast
			for name, after := range f.state() {
				was := before[name]
				if name == f.pet.ID {
					after.mp, was.mp = 0, 0
					after.hp = max(after.hp, was.hp)
				}
				seen = seen || after != was
			}
		}
		if !cast || !seen {
			t.Errorf("skill %d %q: cast %v, visible effect %v (%+v)", id, info.Template.Name, cast, seen, info.Pet)
		}
	}
	if tested < 130 {
		t.Fatalf("only %d active skills in the fixture", tested)
	}
}

func TestFix47_PetSkillPaysAndNeedsItsMana(t *testing.T) {
	adapter := NewGamedataSkillAdapter(petseed.Manager(t))
	f := newFix47Fight(adapter)
	f.cast(t, 6903, f.foes[0].ID)
	if f.pet.CurrentMP != 4950 {
		t.Fatalf("mp = %d, want 5000 - 50", f.pet.CurrentMP)
	}
	f = newFix47Fight(adapter)
	f.pet.CurrentMP = 49
	if castSkill(f.cast(t, 6903, f.foes[0].ID), 6903) || f.pet.CurrentMP != 49 {
		t.Fatalf("a pet with 49 MP cast a skill of 50 MP (left %d)", f.pet.CurrentMP)
	}
}

func TestFix47_EnhancedSkillHitsHarder(t *testing.T) {
	adapter := NewGamedataSkillAdapter(petseed.Manager(t))
	last := 0
	for _, id := range []int{6903, 6904, 6905, 6906, 6907, 6908, 6909, 6910, 6911} {
		f := newFix47Fight(adapter)
		f.cast(t, id, f.foes[0].ID)
		hurt, dealt := 0, 0
		for _, foe := range f.foes {
			if foe.CurrentHP < 50000 {
				hurt++
				dealt = max(dealt, 50000-foe.CurrentHP)
			}
		}
		if hurt < 2 || dealt <= last {
			t.Fatalf("skill %d: %d targets, %d damage after %d", id, hurt, dealt, last)
		}
		last = dealt
	}
}

func TestFix47_PetSkillGroups(t *testing.T) {
	adapter := NewGamedataSkillAdapter(petseed.Manager(t))
	for name, c := range map[string]struct {
		skill  int
		enemy  bool
		before func(f *fix47Fight)
		check  func(f *fix47Fight) bool
	}{
		"revive": {3181, false, func(f *fix47Fight) { f.owner.CurrentHP, f.owner.IsAlive = 0, false },
			func(f *fix47Fight) bool { return f.owner.IsAlive && f.owner.CurrentHP == 20000 }},
		"heal": {3182, false, nil, func(f *fix47Fight) bool { return f.owner.CurrentHP > 50000 }},
		"lifesteal": {2395, true, nil,
			func(f *fix47Fight) bool { return f.foes[0].CurrentHP < 50000 && f.pet.CurrentHP > 50000 }},
		"mana drain": {3792, true, nil, func(f *fix47Fight) bool { return f.foes[0].CurrentMP == 500 }},
		"poison": {3333, true, nil, func(f *fix47Fight) bool {
			for _, foe := range f.foes {
				if len(f.battle.StatusManager.GetEffects(foe.ID)) > 0 {
					return true
				}
			}
			return false
		}},
		"execute wounded": {3795, true, nil, func(f *fix47Fight) bool { return !f.foes[0].IsAlive }},
		"execute spares bosses": {3795, true, func(f *fix47Fight) { f.foes[0].BossFlag = 1 },
			func(f *fix47Fight) bool { return f.foes[0].IsAlive && f.foes[0].CurrentHP < 50000 }},
		"cleanse": {7074, false, func(f *fix47Fight) { f.curse(f.owner) }, func(f *fix47Fight) bool {
			return !f.battle.StatusManager.HasEffect(f.owner.ID, combat.StatusPoison)
		}},
		"control": {6712, true, nil, func(f *fix47Fight) bool {
			for _, foe := range f.foes {
				if !f.battle.StatusManager.CanAct(foe.ID) || !f.battle.StatusManager.CanUseSkill(foe.ID) {
					return true
				}
			}
			return false
		}},
	} {
		t.Run(name, func(t *testing.T) {
			for try := 0; try < 150; try++ {
				f := newFix47Fight(adapter)
				if c.before != nil {
					c.before(f)
				}
				target := f.owner.ID
				if c.enemy {
					target = f.foes[0].ID
				}
				f.cast(t, c.skill, target)
				if c.check(f) {
					return
				}
			}
			t.Fatalf("skill %d never did it: %+v", c.skill, adapter.GetSkillInfo(c.skill).Pet)
		})
	}
}
