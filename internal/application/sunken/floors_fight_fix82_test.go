// FIX_82 battle floors: how each one is completed, what does not count, and the curse and tier behind every battle.
package sunken

import (
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
)

func TestFix82_SeriesFloorsNeedEveryWin(t *testing.T) {
	for floor, want := range map[int]struct{ npc, fights int }{2: {2653, 4}, 6: {2660, 3}, 9: {2673, 3}, 14: {2680, 3}, 15: {2681, 2}, 23: {2692, 3}, 24: {2693, 2}} {
		d := onFloor(t, floor)
		if got := len(d.spawns(want.npc)); got != want.fights {
			t.Fatalf("floor %d: %d groups, want %d", floor, got, want.fights)
		}
		d.finish(d.touch(want.npc, -1).Fight, false, 0)
		d.goal(0, false)
		for i := range want.fights {
			d.goal(i, false)
			d.beat(want.npc, -1)
		}
		d.goal(want.fights, true)
		if d.city().Lives != LivesPerRun-1 {
			t.Fatalf("floor %d: %d lives", floor, d.city().Lives)
		}
	}
}

func TestFix82_FloorRulesReachTheBattle(t *testing.T) {
	d := onFloor(t, 6)
	for i, w := range PressureWindows {
		f := d.touch(2660, -1).Fight
		if f.Rules.WinFrom != w[0] || f.Rules.WinTo != w[1] || f.HPPct != PressureHPPct[i] {
			t.Fatalf("fight %d window %d-%d", i, f.Rules.WinFrom, f.Rules.WinTo)
		}
		d.finish(f, true, 0)
	}
	if f := onFloor(t, 9).touch(2673, -1).Fight; f.Rules.DeadlineID != 2348 || f.Rules.DeadlineRound != 4 {
		t.Fatalf("mine rules %+v", f.Rules)
	}
	if f := onFloor(t, 14).touch(2680, -1).Fight; f.Rules.TeamHealPct != 5 {
		t.Fatalf("tide rules %+v", f.Rules)
	}
	if f := onFloor(t, 15).touch(2681, -1).Fight; f.Rules.TwinID != 2351 || f.Rules.TwinHPPct != 50 {
		t.Fatalf("twin rules %+v", f.Rules)
	}
	if f := onFloor(t, 23).touch(2692, -1).Fight; f.DefPct != 200 || f.Rules.ReflectPct != 20 {
		t.Fatalf("crab %+v", f)
	}
	if f := onFloor(t, 24).touch(2693, -1).Fight; !f.Rules.Mirror {
		t.Fatal("no mirror")
	}
	d = onFloor(t, 2)
	d.beat(2653, -1)
	if f := d.touch(2653, -1).Fight; f.HPPct != 110 || f.AtkPct != 110 {
		t.Fatalf("second group %+v", f)
	}
}

func TestFix82_GuardRevivesAfterFiveMinutes(t *testing.T) {
	d := onFloor(t, 4)
	d.beat(2657, -1)
	d.goal(1, false)
	d.tick(GuardWindow - time.Second)
	d.goal(1, false)
	d.tick(time.Second)
	d.goal(0, false)
	d.beat(2658, -1)
	stone := d.touch(2657, -1).Fight
	d.now = d.now.Add(GuardWindow)
	d.finish(stone, true, 0)
	d.goal(1, false)
	d.beat(2658, -1)
	d.goal(2, true)
}

func TestFix82_BossKeepsLostHealthAndRestarts(t *testing.T) {
	d := onFloor(t, 2)
	d.toBoss()
	c := d.city()
	if c.FloorNo() != BossFloor || c.MapID() != BossMapID || c.BossMax <= 0 {
		t.Fatalf("boss stage %+v", c)
	}
	f := d.touch(npcBoss, -1).Fight
	if f.Rounds != 15 || f.Rules.LeadHP != 0 || f.Rules.PhaseHPPct != 50 {
		t.Fatalf("boss fight %+v", f)
	}
	d.finish(f, false, c.BossMax/3)
	d.restart()
	f = d.touch(npcBoss, -1).Fight
	if f.Rules.LeadHP != c.BossMax/3 {
		t.Fatalf("health %d of %d not kept", f.Rules.LeadHP, c.BossMax)
	}
	d.finish(f, false, c.BossMax/2)
	if got := d.city().BossHP; got != c.BossMax/3 {
		t.Fatalf("health went up to %d", got)
	}
	d.beat(npcBoss, -1)
	if !d.city().Finished() {
		t.Fatal("boss is down but the run is not finished")
	}
}

func TestFix82_CurseTierAndFollowers(t *testing.T) {
	stats := func(curse, floor, npc int) ([]appcombat.NPCTemplateData, *City, *Fight) {
		d := newTable(t, 1, 2, 3)
		d.now = weekWithCurse(curse)
		route := []int{floor, 4, 6, 9}
		d.start(route...)
		f := d.touch(npc, -1).Fight
		got, err := d.s.Enemies(d.city(), f, 3)
		if err != nil {
			t.Fatal(err)
		}
		return got, d.city(), f
	}
	plain, c, f := stats(CurseRounds, 2, 2653)
	if len(plain) != 4 || c.BattleContext(1, f).Rules.MaxRounds != 18 || c.LivesMax != 5 {
		t.Fatalf("%d enemies, %d rounds, %d lives", len(plain), c.BattleContext(1, f).Rules.MaxRounds, c.LivesMax)
	}
	air, c, f := stats(CurseAir, 2, 2653)
	if c.Lives != 4 || c.LivesMax != 4 || c.BattleContext(1, f).Rules.MaxRounds != 20 || air[0].Life != plain[0].Life {
		t.Fatalf("air curse %+v", c)
	}
	angry, _, _ := stats(CurseAttack, 2, 2653)
	thick, _, _ := stats(CurseHealth, 2, 2653)
	if d := angry[0].Attack*100 - plain[0].Attack*120; d > 100 || d < -100 || angry[0].Life != plain[0].Life {
		t.Fatalf("attack %d → %d", plain[0].Attack, angry[0].Attack)
	}
	if d := thick[1].Life*100 - plain[1].Life*125; d > 200 || d < -200 || thick[0].Attack != plain[0].Attack {
		t.Fatalf("health %d → %d", plain[1].Life, thick[1].Life)
	}
	twins, _, _ := stats(CurseRounds, 15, 2681)
	if d := twins[0].Life - twins[1].Life; twins[1].ID != 2351 || d > 5 || d < -5 || twins[0].Attack-twins[1].Attack > 5 {
		t.Fatalf("twins differ: %+v %+v", twins[0], twins[1])
	}
	shadows, _, _ := stats(CurseRounds, 24, 2693)
	if len(shadows) != 3 {
		t.Fatalf("%d shadows for 3 players", len(shadows))
	}
}

func (d *table) toBoss() {
	d.Helper()
	for stage := 1; stage < StageCount; stage++ {
		d.passStage()
		d.next()
	}
}
