// FIX_82 floors about currents and waves: how each is completed and what does not count.
package sunken

import (
	"testing"
	"time"
)

func TestFix82_SquidArmsGrowBack(t *testing.T) {
	d := onFloor(t, 10)
	if res := d.touch(2675, -1); res.Fight != nil || res.Note == "" {
		t.Fatal("the body fights before its arms are down")
	}
	d.beat(2674, 0)
	d.now = d.now.Add(time.Minute)
	d.beat(2674, 1)
	d.tick(SquidRegrow - time.Minute - time.Second)
	d.goal(2, false)
	d.tick(time.Second)
	d.goal(0, false)
	if len(d.spawns(2674)) != SquidArms {
		t.Fatal("arms did not grow back")
	}
	for i := range SquidArms {
		d.beat(2674, i)
	}
	d.goal(4, false)
	d.beat(2675, -1)
	d.goal(5, true)
}

func TestFix82_Currents(t *testing.T) {
	d := onFloor(t, forkFloor)
	d.touch(2687, 0)
	if len(d.spawns(2687)) != 0 {
		t.Fatal("the fork can be chosen twice")
	}
	d.beat(2688, -1)
	d.goal(1, false)
	d.beat(2688, -1)
	d.goal(2, true)
	if d.city().Beans(1) != 20 {
		t.Fatalf("calm current pays %d", d.city().Beans(1))
	}

	d = onFloor(t, forkFloor)
	d.touch(2687, 1)
	f := d.touch(2688, -1).Fight
	if d.city().BattleContext(1, f).Rules.MaxRounds != 10 {
		t.Fatalf("swift current rounds %+v", f)
	}
	d.finish(f, false, 0)
	d.goal(0, false)
	d.beat(2688, -1)
	d.goal(1, true)
	if d.city().Beans(1) != 30 {
		t.Fatalf("swift current pays %d", d.city().Beans(1))
	}

	d = onFloor(t, forkFloor)
	d.script(WhirlPassPct - 1)
	d.touch(2687, 2)
	d.goal(1, true)

	d = onFloor(t, forkFloor)
	d.script(WhirlPassPct)
	d.touch(2687, 2)
	d.goal(0, false)
	if f := d.touch(2688, -1).Fight; f.HPPct != 150 || f.AtkPct != 150 {
		t.Fatalf("whirl enemies %+v", f)
	}
	d.beat(2688, -1)
	d.goal(1, true)
}

func TestFix82_WavesFlood(t *testing.T) {
	d := onFloor(t, 21)
	d.tick(WaveEvery - time.Second)
	if len(d.spawns(2689)) != 1 {
		t.Fatal("second pack came early")
	}
	d.tick(time.Second)
	if len(d.spawns(2689)) != 2 {
		t.Fatal("second pack is missing")
	}
	d.tick(WaveEvery)
	if d.city().Lives != LivesPerRun-1 || len(d.spawns(2689)) != 1 {
		t.Fatalf("flood: %d lives, %d packs", d.city().Lives, len(d.spawns(2689)))
	}
	for i := range WaveNeed {
		if len(d.spawns(2689)) == 0 {
			d.tick(WaveEvery)
		}
		d.goal(i, false)
		d.beat(2689, -1)
	}
	d.goal(WaveNeed, true)
}

func TestFix82_FloodCanEndTheRun(t *testing.T) {
	d := onFloor(t, 21)
	why := 0
	for range 40 {
		if why = d.tick(WaveEvery).Why; why != 0 {
			break
		}
	}
	if why != WhyLives || d.city().Lives != 0 {
		t.Fatalf("why %d, %d lives", why, d.city().Lives)
	}
}

func TestFix82_TowersFeedTheChief(t *testing.T) {
	d := onFloor(t, 22)
	if f := d.touch(2691, -1).Fight; f.HPPct != 180 || f.AtkPct != 180 {
		t.Fatalf("four towers: %+v", f)
	}
	for i := range FortTowers {
		d.beat(2690, i)
		if f := d.touch(2691, -1).Fight; f.HPPct != 100+20*(FortTowers-i-1) {
			t.Fatalf("after %d towers: %+v", i+1, f)
		}
	}
	d.goal(0, false)
	d.beat(2691, -1)
	d.goal(1, true)
}
