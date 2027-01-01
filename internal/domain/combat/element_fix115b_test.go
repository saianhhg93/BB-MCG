// FIX_115 Track B Part D tests for the 7x7 element matrix, two-step formula, combo magic skill, permille V2 parity, and sublimation mods.
package combat

import (
	"math"
	"math/rand"
	"testing"

	"mcgame-server/internal/domain/skill"
)

func almostEqualFloat(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestFIX115B_ElementMatrix_All49Cells(t *testing.T) {
	expected := [7][7]float64{
		{1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0},
		{1.0, 1.0, 1.3, 0.9, 0.9, 0.9, 0.9},
		{1.0, 0.7, 1.0, 1.1, 1.1, 1.1, 1.1},
		{1.0, 1.1, 0.9, 1.0, 1.2, 1.0, 0.8},
		{1.0, 1.1, 0.9, 0.8, 1.0, 1.2, 1.0},
		{1.0, 1.1, 0.9, 1.0, 0.8, 1.0, 1.2},
		{1.0, 1.1, 0.9, 1.2, 1.0, 0.8, 1.0},
	}
	for atk := 0; atk <= 6; atk++ {
		for def := 0; def <= 6; def++ {
			got := ElementAdvantageMultiplier(atk, def)
			want := expected[atk][def]
			if !almostEqualFloat(got, want) {
				t.Fatalf("matrix[%d][%d] = %v, want %v", atk, def, got, want)
			}
		}
	}
}

func TestFIX115B_TwoStepFormula_MagicWaterDarkAttackerVsFireDefender(t *testing.T) {
	attacker := &Participant{Element: 2}
	defender := &Participant{Element: 6}
	sk := &skill.SkillTemplate{SkillType: skill.SkillTypeMagic, Element: 5}
	got := ComputeCombatElementMultiplier(attacker, defender, sk)
	want := 1.2 * 1.1
	if !almostEqualFloat(got, want) {
		t.Fatalf("two-step multiplier = %v, want %v", got, want)
	}
}

func TestFIX115B_PhysicalSkillWithElement_OnlyStep2(t *testing.T) {
	attacker := &Participant{Element: 2}
	defender := &Participant{Element: 6}
	sk := &skill.SkillTemplate{SkillType: skill.SkillTypePhysical, Element: 5}
	got := ComputeCombatElementMultiplier(attacker, defender, sk)
	if !almostEqualFloat(got, 1.1) {
		t.Fatalf("physical multiplier = %v, want 1.1", got)
	}
}

func TestFIX115B_InvalidElements_ReturnNeutral(t *testing.T) {
	for _, elem := range []int{-1, 0, 7, 99} {
		if got := ElementAdvantageMultiplier(elem, 6); !almostEqualFloat(got, 1.0) {
			t.Fatalf("attacker=%d vs 6 = %v, want 1.0", elem, got)
		}
		if got := ElementAdvantageMultiplier(6, elem); !almostEqualFloat(got, 1.0) {
			t.Fatalf("6 vs defender=%d = %v, want 1.0", elem, got)
		}
	}
}

func TestFIX115B_SublimationElementMods(t *testing.T) {
	armor := &Participant{Element: 0}
	armor.SublimeElemReduce[6] = 0.10
	fireMagic := &skill.SkillTemplate{SkillType: skill.SkillTypeMagic, Element: 6}
	if got := ComputeCombatElementMultiplier(&Participant{Element: 0}, armor, fireMagic); !almostEqualFloat(got, 0.90) {
		t.Fatalf("armor reduce vs matching fire magic = %v, want 0.90", got)
	}
	waterMagic := &skill.SkillTemplate{SkillType: skill.SkillTypeMagic, Element: 5}
	if got := ComputeCombatElementMultiplier(&Participant{Element: 0}, armor, waterMagic); !almostEqualFloat(got, 1.0) {
		t.Fatalf("armor reduce vs non-matching water magic = %v, want 1.0", got)
	}

	weapon := &Participant{Element: 0}
	weapon.SublimeElemBonus[6] = 0.10
	if got := ComputeCombatElementMultiplier(weapon, &Participant{Element: 6}, nil); !almostEqualFloat(got, 1.10) {
		t.Fatalf("weapon bonus vs matching fire defender = %v, want 1.10", got)
	}
	if got := ComputeCombatElementMultiplier(weapon, &Participant{Element: 5}, nil); !almostEqualFloat(got, 1.0) {
		t.Fatalf("weapon bonus vs non-matching water defender = %v, want 1.0", got)
	}

	combinedAtk := &Participant{Element: 2}
	combinedAtk.SublimeElemBonus[6] = 0.10
	combinedDef := &Participant{Element: 6}
	combinedDef.SublimeElemReduce[5] = 0.10
	want := 1.2 * (1.0 + 0.10) * (1.0 - 0.10) * 1.1
	if got := ComputeCombatElementMultiplier(combinedAtk, combinedDef, waterMagic); !almostEqualFloat(got, want) {
		t.Fatalf("combined multiplier = %v, want %v", got, want)
	}

	cappedDef := &Participant{Element: 0}
	cappedDef.SublimeElemReduce[6] = 0.95
	if got := ComputeCombatElementMultiplier(&Participant{Element: 0}, cappedDef, fireMagic); !almostEqualFloat(got, 1.0-MaxReduceHurtPercent) {
		t.Fatalf("capped reduction multiplier = %v, want %v", got, 1.0-MaxReduceHurtPercent)
	}
}

func TestFIX115B_ComboMagicSkill_PreservesSkillElement(t *testing.T) {
	battle := NewBattle(BattleTypePVE, 1)
	actor := NewParticipant("a", "Mage", SidePlayer, false)
	actor.Element = 0
	actor.MagicAttack = 1000
	actor.CurrentHP = 1000
	actor.MaxHP = 1000
	actor.CurrentMP = 500
	actor.MaxMP = 500

	fireTarget := NewParticipant("f", "Fire", SideEnemy, true)
	fireTarget.Element = 6
	fireTarget.CurrentHP = 10000
	fireTarget.MaxHP = 10000

	earthTarget := NewParticipant("e", "Earth", SideEnemy, true)
	earthTarget.Element = 4
	earthTarget.CurrentHP = 10000
	earthTarget.MaxHP = 10000

	battle.AddParticipant(actor)
	battle.AddParticipant(fireTarget)
	battle.AddParticipant(earthTarget)

	sk := &skill.SkillTemplate{
		ID:         9001,
		Name:       "Water Bolt",
		SkillType:  skill.SkillTypeMagic,
		TargetType: skill.TargetTypeSingle,
		Element:    5,
		Multiplier: 1.0,
	}

	tp := NewTurnProcessor(battle, nil)
	rand.Seed(42)
	fireActions := tp.buildComboActions(actor, fireTarget, sk, ActionTypeSkill, 9001, 450)
	rand.Seed(42)
	earthActions := tp.buildComboActions(actor, earthTarget, sk, ActionTypeSkill, 9001, 450)

	if len(fireActions) == 0 || len(earthActions) == 0 {
		t.Fatalf("expected combo actions, got fire=%d earth=%d", len(fireActions), len(earthActions))
	}
	if fireActions[0].Damage <= earthActions[0].Damage {
		t.Fatalf("combo water magic vs fire (%d) should exceed vs earth (%d)", fireActions[0].Damage, earthActions[0].Damage)
	}
}

func TestFIX115B_PermilleV2_AppliesElementMultiplierAndDeathSave(t *testing.T) {
	atk := &Participant{ID: "a", MagicAttack: 1000, MaxHP: 1000, CurrentHP: 1000, Element: 2, Hit: 100}
	defAdv := &Participant{ID: "d1", MaxHP: 5000, CurrentHP: 5000, Element: 6}
	defNeutral := &Participant{ID: "d2", MaxHP: 5000, CurrentHP: 5000, Element: 0}
	sk := &SkillInfo{Template: &skill.SkillTemplate{SkillType: skill.SkillTypeMagic, Element: 5, Multiplier: 1.0}}

	advHits := ResolveHits(atk, defAdv, sk, rand.New(rand.NewSource(1)))
	neuHits := ResolveHits(atk, defNeutral, sk, rand.New(rand.NewSource(1)))
	if len(advHits) != 1 || len(neuHits) != 1 {
		t.Fatalf("unexpected hit counts: adv=%d neu=%d", len(advHits), len(neuHits))
	}
	if advHits[0].Damage != 1320 {
		t.Fatalf("permille V2 advantage dmg = %d, want 1320 (1000 * 1.2 * 1.1)", advHits[0].Damage)
	}
	if neuHits[0].Damage != 1000 {
		t.Fatalf("permille V2 neutral dmg = %d, want 1000", neuHits[0].Damage)
	}

	defSave := &Participant{ID: "d3", MaxHP: 5000, CurrentHP: 1200, Element: 6, RebornPct: 100}
	saveHits := ResolveHits(atk, defSave, sk, rand.New(rand.NewSource(1)))
	if len(saveHits) != 1 || !saveHits[0].IsDeathSave || saveHits[0].Damage != 0 {
		t.Fatalf("expected death save on post-element lethal hit (1320 >= 1200), got %+v", saveHits)
	}
}

func TestFIX115B_FixedAndTrueDamage_IgnoreElement(t *testing.T) {
	atk := &Participant{Element: 2, Attack: 1000}
	def := &Participant{Element: 6}
	fixedSk := &skill.SkillTemplate{SkillType: skill.SkillTypeMagic, Element: 5, FixedDamage: true, TrueDamage: 250}
	res := CalculateDamageWithPosition(atk, def, fixedSk)
	if res.Damage != 250 {
		t.Fatalf("fixed damage = %d, want 250", res.Damage)
	}
}
