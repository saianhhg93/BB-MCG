// FIX_48 regression tests in battle for the 28 skills attribute gear enhances: each version works, purple is stronger than
// the plain skill and orange never weaker than purple, and the two Tịnh Hồn Sam passives raise their shield.
package combat

import (
	"math"
	"testing"

	"mcgame-server/internal/domain/combat"
	"mcgame-server/internal/testsupport/petseed"
)

func fix48Power(info *combat.SkillInfo) float64 {
	if info.TurnProc != nil {
		return info.TurnProc.Chance * info.TurnProc.Buff.PoolMPPct
	}
	p := info.Pet
	power := p.Multiplier + (p.TargetMaxHPPct+p.HealTargetMaxPct+p.HealCasterMPPct)/10 + float64(p.MaxMarks+info.AreaSize)
	power += p.BonusChance * (p.SelfMaxHPPct + p.BonusAttackMult) / 100
	for _, step := range p.LowHP {
		power += step.Multiplier
	}
	for _, buff := range p.Buffs {
		power += p.BuffRate * float64(p.BuffRounds) / 100
		power += (buff.ShieldMPPct + buff.TickMaxHPPct) / 10
		for _, prop := range buff.Props {
			power += math.Abs(prop.Value) / 10
		}
	}
	return power
}

func TestFix48_EnhancedVersionsWorkAndAreStronger(t *testing.T) {
	data := petseed.Manager(t)
	adapter := NewGamedataSkillAdapter(data)
	families := map[string]bool{}
	for _, id := range petseed.GearSkillIDs(t) {
		base := data.GetSkill(id)
		if base.ExSid1 <= 0 || base.ExSid3 <= 0 {
			continue
		}
		families[base.CodeName] = true
		last := 0.0
		for i, version := range []int{id, int(base.ExSid1), int(base.ExSid3)} {
			info := adapter.GetSkillInfo(version)
			if info.Pet == nil && info.TurnProc == nil {
				t.Fatalf("skill %d %s does nothing in battle", version, base.Name)
			}
			power := fix48Power(info)
			if i == 1 && power <= last || i == 2 && power < last {
				t.Errorf("skill %d (version %d of %s): power %.2f after %.2f", version, i, base.Name, power, last)
			}
			last = power
			if info.Kind == 2 {
				continue
			}
			worked := false
			for try := 0; try < 150 && !worked; try++ {
				f := newFix47Fight(adapter)
				f.pet.CurrentHP, f.pet.CurrentMP = 99000, 9900
				before := f.state()
				if !castSkill(f.cast(t, version, fix47Target(f, info.Pet)), version) {
					t.Fatalf("skill %d %s was not cast", version, base.Name)
				}
				for name, after := range f.state() {
					was := before[name]
					if name == f.pet.ID {
						after.mp, was.mp, after.hp = 0, 0, max(after.hp, was.hp)
					}
					worked = worked || after != was
				}
			}
			if !worked {
				t.Errorf("skill %d %s changed nothing", version, base.Name)
			}
		}
	}
	if len(families) != 28 {
		t.Fatalf("%d skills, want 28", len(families))
	}
}

func TestFix48_SoulRobeShieldChances(t *testing.T) {
	adapter := NewGamedataSkillAdapter(petseed.Manager(t))
	for id, want := range map[int]float64{
		5352: 25, 5353: 35, 5354: 50, 5564: 30, 5565: 40, 5566: 55, 5576: 35, 5577: 45, 5578: 60,
		5379: 25, 5378: 35, 5377: 50, 5575: 30, 5574: 40, 5573: 55, 5587: 35, 5586: 45, 5585: 60,
	} {
		proc := adapter.GetSkillInfo(id).TurnProc
		magic := id >= 5377 && id <= 5379 || id >= 5573 && id <= 5575 || id >= 5585
		if proc == nil || proc.Chance != want || proc.Buff.PoolMPPct != 7 || proc.Buff.PoolMagic != magic || !proc.Buff.HasIcon {
			t.Fatalf("skill %d: %+v, want %v%% and 7%% MP, magic %v", id, proc, want, magic)
		}
	}
}

func TestFix48_SoulRobeShieldTakesDamage(t *testing.T) {
	adapter := NewGamedataSkillAdapter(petseed.Manager(t))
	for passive, magic := range map[int]bool{5578: false, 5585: true} {
		raised, turns := 0, 400
		for turn := 0; turn < turns; turn++ {
			f := newFix47Fight(adapter)
			f.pet.MaxMP, f.pet.PetSkills = 100000, map[int]int{passive: passive}
			f.foes[0].Speed = 5000
			f.turn.SetCommand(&combat.BattleCommand{ActorID: f.pet.ID, ActionType: combat.ClientActionDefend})
			f.turn.SetCommand(&combat.BattleCommand{ActorID: f.foes[0].ID, TargetID: f.pet.ID, ActionType: combat.ClientActionAttack})
			f.turn.ProcessNextActor()
			shielded := len(f.battle.StatusManager.GetEffects(f.pet.ID)) == 1
			if shielded {
				raised++
			}
			before := f.pet.CurrentHP
			f.turn.ProcessNextActor()
			if lost := before - f.pet.CurrentHP; lost > 0 && shielded && !magic {
				t.Fatalf("the physical shield of 7000 let %d damage through", lost)
			} else if lost == 0 && (!shielded || magic) {
				t.Fatalf("passive %d: an attack without a fitting shield did nothing (shield %v)", passive, shielded)
			}
		}
		if raised < turns*45/100 || raised > turns*75/100 {
			t.Fatalf("passive %d raised its shield %d times in %d turns, want about 60%%", passive, raised, turns)
		}
	}
}
