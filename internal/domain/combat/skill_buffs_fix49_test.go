// FIX_49 regression tests of the icons clients draw for buffs of characters and creatures, and of the counter attack hit.
package combat

import (
	"slices"
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

const (
	fix49Guard = 1778
	fix49Stun  = 1767
	fix49Mute  = 1768
)

func fix49Fight() (*TurnProcessor, *Participant, *Participant) {
	battle := NewBattle(BattleTypePVE, 1)
	add := func(id string, side Side, position int) *Participant {
		p := NewParticipant(id, id, side, side == SideEnemy)
		p.EntityType, p.Position, p.MaxHP, p.CurrentHP, p.MaxMP, p.CurrentMP = ParticipantTypeCharacter, position, 1000000, 1000000, 1000, 1000
		p.Attack, p.Hit = 100, 100000
		battle.AddParticipant(p)
		return p
	}
	hero, foe := add("1", SidePlayer, 10), add("npc_0", SideEnemy, 0)
	skillInfo := func(id int, kind domainskill.SkillType, target TargetType, effect StatusEffectType, icon, rounds int) *SkillInfo {
		return &SkillInfo{
			Template:     &domainskill.SkillTemplate{ID: id, Name: "test", SkillType: kind, Multiplier: 1, SkillEffID: 2080130010008},
			Kind:         1,
			CombatTarget: target, AreaSize: 1, BuffID: icon, BuffIconID: icon, BuffEffect: effect, BuffRate: 1, BuffDuration: rounds,
		}
	}
	return NewTurnProcessor(battle, &fakeSkillGetter{infos: map[int]*SkillInfo{
		1001:       {Template: domainskill.GetSkillTemplate(1001), Kind: 1},
		fix49Guard: skillInfo(fix49Guard, domainskill.SkillTypeBuff, TargetSelf, StatusDefence, 162, 1),
		fix49Stun:  skillInfo(fix49Stun, domainskill.SkillTypePhysical, TargetEnemy, StatusDizzy, 14, 2),
		fix49Mute:  skillInfo(fix49Mute, domainskill.SkillTypePhysical, TargetEnemy, StatusDizzy, 299, 2),
	}}), hero, foe
}

func fix49States(actions []*BattleAction, sid int, key string) []interface{} {
	var found []interface{}
	for _, action := range actions {
		dto := action.ToDTO()
		if value, ok := dto["sSObj"].(map[string]interface{})[key]; ok && dto["sid"] == sid {
			found = append(found, value)
		}
	}
	return found
}

func TestFix49_CharacterBuffShowsAndClearsItsIcon(t *testing.T) {
	tp, hero, _ := fix49Fight()
	actions := tp.executeSkill(hero, &BattleCommand{ActorID: hero.ID, TargetID: hero.ID, ActionType: ClientActionSkill, SkillID: fix49Guard})
	added := fix49States(actions, hero.Position, "buffAdd")
	if len(added) != 1 || added[0].(map[string]interface{})["id"] != 162 {
		t.Fatalf("buffAdd of the caster = %v, want buff 162", added)
	}
	if last := actions[len(actions)-1]; last.ActionType != ActionTypeTurnBack {
		t.Fatalf("the cast must still end with the turn back, got %v", last.ActionType)
	}
	actions, _ = tp.beginActorTurn(hero)
	if gone := fix49States(actions, hero.Position, "buffDel"); len(gone) != 1 || gone[0] != 162 {
		t.Fatalf("buffDel after the last round = %v, want 162", gone)
	}
}

func TestFix49_DebuffIconFollowsTheEffectThatReplacesIt(t *testing.T) {
	tp, hero, foe := fix49Fight()
	cast := func(id int) []*BattleAction {
		return tp.executeSkill(hero, &BattleCommand{ActorID: hero.ID, TargetID: foe.ID, ActionType: ClientActionSkill, SkillID: id})
	}
	actions := cast(fix49Stun)
	if added := fix49States(actions, foe.Position, "buffAdd"); len(added) != 1 || added[0].(map[string]interface{})["id"] != 14 {
		t.Fatalf("buffAdd of the target = %v, want buff 14", added)
	}
	if !slices.ContainsFunc(actions, func(a *BattleAction) bool {
		return a.ToDTO()["tSObj"].(map[string]interface{})["skillEff"] == 2080130010008
	}) {
		t.Fatal("the hit lost its skillEff")
	}
	actions = cast(fix49Mute)
	if gone := fix49States(actions, foe.Position, "buffDel"); len(gone) != 1 || gone[0] != 14 {
		t.Fatalf("buffDel = %v, want the replaced buff 14", gone)
	}
	if held := tp.statusManager.GetEffects(foe.ID); len(held) != 1 || held[0].icon() != 299 {
		t.Fatalf("effects held = %+v, want one shown as 299", held)
	}
}

func TestFix49_BuffRemovalsShareOneList(t *testing.T) {
	state := map[string]interface{}{}
	for _, icon := range []int{5, 5, 6, 7} {
		addBuffRemoval(state, icon)
	}
	if got, ok := state["buffDel"].([]interface{}); !ok || !slices.Equal(got, []interface{}{5, 6, 7}) {
		t.Fatalf("buffDel = %v", state["buffDel"])
	}
}

func TestFix49_CounterAttackHasTheNormalHitEffect(t *testing.T) {
	tp, hero, foe := fix49Fight()
	for _, action := range tp.buildCounterActions(foe, hero) {
		if action.ActionType == ActionTypeAttack {
			if got := action.ToDTO()["tSObj"].(map[string]interface{})["attackEff"]; got != 2080130010008 {
				t.Fatalf("attackEff = %v", got)
			}
			return
		}
	}
	t.Fatal("no counter hit")
}
