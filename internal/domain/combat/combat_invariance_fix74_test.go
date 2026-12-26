// FIX_74 §6.13 combat outcome invariance test: adding visual effect IDs (front, hit, bullet,
// global) must never change HP, MP, SP, buffs, winner, or consume extra RNG draws.
package combat

import (
	"fmt"
	"math/rand"
	"testing"

	domainskill "mcgame-server/internal/domain/skill"
)

func runFix74SeededBattle(seed int64, withEffects bool) (string, []int, []int, []int, int, int64) {
	b, allies, enemies := newFix74SupportBattle(2, 2)
	front, hit, bullet, gfe, gms := 0, 0, 0, 0, 0
	if withEffects {
		front, hit, bullet, gfe, gms = 2080130010007, 2080130000422, 2080130100005, 2080130000403, 460
	}
	getter := &fakeSkillGetter{infos: map[int]*SkillInfo{
		1001: {Template: &domainskill.SkillTemplate{ID: 1001, Name: "Attack", SkillType: domainskill.SkillTypePhysical, TargetType: domainskill.TargetTypeSingle, Multiplier: 1.0, Range: 1}},
		9501: {
			Template: &domainskill.SkillTemplate{
				ID: 9501, Name: "Wave", SkillType: domainskill.SkillTypeMagic, TargetType: domainskill.TargetTypeAllEnemy,
				FrontEffID: front, SkillEffID: hit, BulletID: bullet, GlobalEffID: gfe, GlobalEffMS: gms,
				Multiplier: 1.2, MPCost: 10, Range: 2,
			},
			CombatTarget: TargetAllEnemy,
			AreaSize:     2,
		},
		9502: {
			Template: &domainskill.SkillTemplate{
				ID: 9502, Name: "Bless", SkillType: domainskill.SkillTypeBuff, TargetType: domainskill.TargetTypeAllAlly,
				FrontEffID: front, SkillEffID: hit, GlobalEffID: gfe, GlobalEffMS: gms,
				MPCost: 10, Range: 2,
			},
			CombatTarget: TargetAllTeam,
			AreaSize:     2,
			Class: &ClassSkillProfile{
				Mode:       ClassSkillBuff,
				Target:     TargetAllTeam,
				Buff:       &BuffSpec{ID: 77, Name: "Up", Status: StatusNormal, HasIcon: true},
				BuffRate:   50,
				BuffRounds: 2,
			},
		},
	}}
	rng := rand.New(rand.NewSource(seed))
	tp := NewTurnProcessor(b, getter)
	tp.rng = rng
	tp.SetCommand(&BattleCommand{ActorID: allies[0].ID, TargetID: enemies[0].ID, ActionType: ClientActionSkill, SkillID: 9501})
	tp.SetCommand(&BattleCommand{ActorID: allies[1].ID, TargetID: allies[0].ID, ActionType: ClientActionSkill, SkillID: 9502})
	tp.SetCommand(&BattleCommand{ActorID: enemies[0].ID, ActionType: ClientActionDefend})
	tp.SetCommand(&BattleCommand{ActorID: enemies[1].ID, ActionType: ClientActionDefend})
	res := tp.ProcessRound()

	hps := make([]int, 0, 4)
	mps := make([]int, 0, 4)
	sps := make([]int, 0, 4)
	buffCount := 0
	for _, p := range append(allies, enemies...) {
		hps = append(hps, p.CurrentHP)
		mps = append(mps, p.CurrentMP)
		sps = append(sps, p.CurrentSP)
		buffCount += len(b.StatusManager.GetEffects(p.ID))
	}
	return fmt.Sprintf("%v/%v", res.BattleEnded, res.Winner), hps, mps, sps, buffCount, rng.Int63()
}

func TestFIX74_CombatInvarianceWithVisualEffects(t *testing.T) {
	prev := usePermilleV2
	usePermilleV2 = true
	t.Cleanup(func() { usePermilleV2 = prev })
	for _, seed := range []int64{1, 42, 2026} {
		w0, hp0, mp0, sp0, b0, r0 := runFix74SeededBattle(seed, false)
		w1, hp1, mp1, sp1, b1, r1 := runFix74SeededBattle(seed, true)
		if w0 != w1 || fmt.Sprint(hp0) != fmt.Sprint(hp1) || fmt.Sprint(mp0) != fmt.Sprint(mp1) || fmt.Sprint(sp0) != fmt.Sprint(sp1) || b0 != b1 || r0 != r1 {
			t.Fatalf("seed %d diverged:\nnoEff:  win=%s hp=%v mp=%v sp=%v buffs=%d rng=%d\nwithEff: win=%s hp=%v mp=%v sp=%v buffs=%d rng=%d",
				seed, w0, hp0, mp0, sp0, b0, r0, w1, hp1, mp1, sp1, b1, r1)
		}
	}
}
