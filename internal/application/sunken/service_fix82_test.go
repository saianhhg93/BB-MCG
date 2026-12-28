// FIX_82 run rules: weekly attempts, route, lives, beans, ranking gift, week change, and saving across restarts.
package sunken

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	domainpk "mcgame-server/internal/domain/pk"
)

func (d *table) passStage() {
	d.Helper()
	m := &move{}
	if _, err := d.s.play(context.Background(), d.runID, m, func(*floorRule) error { m.done = true; return nil }); err != nil {
		d.Fatal(err)
	}
}

func (d *table) next() {
	d.Helper()
	if _, err := d.s.NextStage(context.Background(), d.runID, d.city().Stage); err != nil {
		d.Fatal(err)
	}
}

func TestFix82_OneSpentMemberKeepsEveryoneOut(t *testing.T) {
	d := newTable(t, 1, 2, 3)
	week := WeekKey(d.now)
	if ok, _ := d.weeks.ClaimWeek(context.Background(), week, 99, []int64{3}); !ok {
		t.Fatal("seed")
	}
	run, key, err := d.s.Start(context.Background(), 1, 1, d.ids, 100)
	if run != nil || key != ErrKeyUsed || err != nil {
		t.Fatalf("got %v %q %v", run, key, err)
	}
	if len(d.weeks.rows[week]) != 1 {
		t.Fatalf("attempts spent: %v", d.weeks.rows[week])
	}
	if d.runs.ActiveRunIDForChar(1) != 0 {
		t.Fatal("the leader is stuck in a run")
	}
	d.weeks.fail = errors.New("db down")
	if run, key, err = d.s.Start(context.Background(), 1, 1, []int64{1, 2, 4}, 100); run != nil || key != ErrKeyClosed || err == nil {
		t.Fatalf("db error let the team in: %v %q", run, key)
	}
	if d.runs.ActiveRunIDForChar(1) != 0 {
		t.Fatal("the leader is stuck after a database error")
	}
}

func TestFix82_RouteIsFourFloorsAndTheBoss(t *testing.T) {
	seen := map[int]bool{}
	for range 200 {
		d := newTable(t, 1, 2, 3)
		d.start()
		route := d.city().Route
		if len(route) != 5 || route[4] != BossFloor {
			t.Fatalf("route %v", route)
		}
		for i, floor := range route[:4] {
			if floor < 1 || floor > 24 || slices.Contains(route[:i], floor) {
				t.Fatalf("route %v", route)
			}
			seen[floor] = true
		}
		d.restart()
		if !slices.Equal(d.city().Route, route) {
			t.Fatal("route changed after a restart")
		}
	}
	if len(seen) != len(floorRules)-1 {
		t.Fatalf("only floors %v were drawn", seen)
	}
}

func TestFix82_HUDHidesFloorsAhead(t *testing.T) {
	d := onFloor(t, 2)
	run, _ := d.runs.GetRun(d.runID)
	hud := d.s.HUD(run)
	if got := hud["route"].([]int); !slices.Equal(got, []int{2, 0, 0, 0, 25}) {
		t.Fatalf("route sent to the client: %v", got)
	}
}

func TestFix82_LivesAndForeignResults(t *testing.T) {
	d := onFloor(t, 2)
	ev := appcombat.StageBattleResult{StageFloor: 4, InstanceRunID: d.runID, SpawnSlot: 0, Won: true}
	if _, err := d.s.BattleEnded(context.Background(), ev); !errors.Is(err, ErrGone) {
		t.Fatalf("result of another floor counted: %v", err)
	}
	for left := LivesPerRun - 1; left >= 0; left-- {
		res := d.finish(d.touch(2653, -1).Fight, false, 0)
		if res.City.Lives != left || (res.Why == WhyLives) != (left == 0) {
			t.Fatalf("%d lives, why %d", res.City.Lives, res.Why)
		}
	}
}

func TestFix82_BeansOncePerStage(t *testing.T) {
	ctx := context.Background()
	for _, lose := range []bool{false, true} {
		d := onFloor(t, 2)
		if lose {
			d.finish(d.touch(2653, -1).Fight, false, 0)
		}
		for stage, want := range []int{20, 30, 50, 100, 200} {
			if _, err := d.s.SetPaid(ctx, d.runID, stage+1, 1, true); !errors.Is(err, ErrGone) {
				t.Fatalf("stage %d paid before it was passed", stage+1)
			}
			d.passStage()
			if stage == 4 && !lose {
				want += PerfectBeans
			}
			for _, id := range d.ids {
				if got, err := d.s.SetPaid(ctx, d.runID, stage+1, id, true); err != nil || got != want {
					t.Fatalf("stage %d: %d beans, want %d (%v)", stage+1, got, want, err)
				}
				d.restart()
				if _, err := d.s.SetPaid(ctx, d.runID, stage+1, id, true); !errors.Is(err, ErrGone) {
					t.Fatalf("stage %d paid twice", stage+1)
				}
			}
			if stage < 4 {
				d.next()
			}
		}
	}
}

func TestFix82_TopGiftOnlyForLastWeek(t *testing.T) {
	ctx := context.Background()
	d := newTable(t, 1, 2, 3)
	last := LastWeekKey(d.now)
	d.weeks.rows[last] = map[int64]WeekRecord{}
	for team := int64(1); team <= 21; team++ {
		d.ranks.rows = append(d.ranks.rows, domainpk.SunkenRunRecord{WeekKey: last, Cleared: true, Lives: 5, DurationMs: team, Members: []domainpk.SunkenMember{{CID: team}}})
		d.weeks.rows[last][team] = WeekRecord{CharacterID: team}
	}
	d.ranks.rows = append(d.ranks.rows, domainpk.SunkenRunRecord{WeekKey: WeekKey(d.now), Cleared: true, Lives: 5, Members: []domainpk.SunkenMember{{CID: 77}}})
	d.weeks.rows[WeekKey(d.now)] = map[int64]WeekRecord{77: {CharacterID: 77}}
	for id, want := range map[int64]int{1: 3, 2: 2, 5: 2, 6: 1, 20: 1, 21: 0, 77: 0} {
		got, _, _, err := d.s.ClaimTopGift(ctx, id)
		if err != nil || got != want {
			t.Fatalf("player %d got %d, want %d (%v)", id, got, want, err)
		}
		if again, _, _, _ := d.s.ClaimTopGift(ctx, id); again != 0 {
			t.Fatalf("player %d was paid twice", id)
		}
	}
	d.s.ReturnTopGift(ctx, last, 1)
	if got, _, _, _ := d.s.ClaimTopGift(ctx, 1); got != 3 {
		t.Fatalf("returned gift is lost: %d", got)
	}
}

func TestFix82_WeekChangesThursdayTen(t *testing.T) {
	loc := d0().Location()
	turn := time.Date(2026, 12, 31, 10, 0, 0, 0, loc)
	before, after := turn.Add(-time.Minute), turn.Add(time.Minute)
	if WeekKey(before) != "2026-12-24" || WeekKey(turn) != "2026-12-31" || WeekKey(after) != "2026-12-31" || LastWeekKey(after) != "2026-12-24" {
		t.Fatalf("keys %s %s %s", WeekKey(before), WeekKey(turn), WeekKey(after))
	}
	if !NextWeek(before).Equal(turn) || !NextWeek(after).Equal(turn.AddDate(0, 0, 7)) {
		t.Fatal("reset time is wrong")
	}
	if CurseOf(before) == CurseOf(after) || CurseOf(turn.AddDate(0, 0, 28)) != CurseOf(turn) {
		t.Fatal("curses do not take turns")
	}
}

func d0() time.Time { return calmWeek }

func TestFix82_ClearedRunIsRankedOnceAndRetried(t *testing.T) {
	ctx := context.Background()
	d := onFloor(t, 2)
	d.toBoss()
	d.now = d.now.Add(30 * time.Minute)
	d.passStage()
	run := func() *dungeonrun.Run { r, _ := d.runs.GetRun(d.runID); return r }
	d.ranks.fail = errors.New("db down")
	if d.s.RecordStage(ctx, run()) || len(d.ranks.rows) != 0 {
		t.Fatal("recorded without a database")
	}
	d.ranks.fail = nil
	if !d.s.RecordStage(ctx, run()) || d.s.RecordStage(ctx, run()) || len(d.ranks.rows) != 1 {
		t.Fatalf("%d ranking rows", len(d.ranks.rows))
	}
	row := d.ranks.rows[0]
	if len(row.Members) != 3 || row.Lives != 5 || row.DurationMs != (30*time.Minute).Milliseconds() {
		t.Fatalf("row %+v", row)
	}
	if rec := d.weeks.rows[WeekKey(d.now)][2]; rec.Stages != 5 || !rec.Cleared {
		t.Fatalf("week %+v", rec)
	}
}

func TestFix82_FailedSaveChangesNothing(t *testing.T) {
	d := onFloor(t, 2)
	f := d.touch(2653, -1).Fight
	d.repo.fail = errors.New("db down")
	_, err := d.s.BattleEnded(context.Background(), appcombat.StageBattleResult{StageFloor: 2, InstanceRunID: d.runID, SpawnSlot: f.Slot, Won: true})
	if err == nil {
		t.Fatal("error swallowed")
	}
	d.goal(0, false)
}

func TestFix82_TestRoute(t *testing.T) {
	d := newTable(t, 1, 2, 3)
	for _, bad := range []string{"1,2,3", "2,4,6,6", "2,4,6,25", "2,4,6,x", "0,2,4,6"} {
		if d.s.SetTestRoute(bad) == nil {
			t.Fatalf("route %q accepted", bad)
		}
	}
	if err := d.s.SetTestRoute(" 9, 6,4,2"); err != nil || !slices.Equal(d.s.drawRoute(), []int{9, 6, 4, 2, 25}) {
		t.Fatalf("%v %v", err, d.s.drawRoute())
	}
	if d.s.SetTestRoute("") != nil || d.s.testRoute != nil {
		t.Fatal("empty route is not random")
	}
}

func TestFix82_EveryFloorHasRoomForItsObjects(t *testing.T) {
	d := newTable(t, 1, 2, 3)
	maps := map[int]bool{}
	for floor, rule := range floorRules {
		mapID := MapOfFloor(floor)
		if maps[mapID] || mapID < FirstMapID || mapID > LastMapID {
			t.Fatalf("floor %d on map %d", floor, mapID)
		}
		maps[mapID] = true
		if got := len(d.s.places(mapID)); got < len(rule.layout)+fixedPlaces {
			t.Fatalf("floor %d: %d places for %d objects", floor, got, len(rule.layout))
		}
		for _, o := range rule.layout {
			if d.s.data.GetMap(mapID) == nil || o.NPC == 0 {
				t.Fatalf("floor %d object %+v", floor, o)
			}
		}
	}
}

func TestFix82_NoNextStageBeforeClear(t *testing.T) {
	d := onFloor(t, 2)
	if _, err := d.s.NextStage(context.Background(), d.runID, 1); !errors.Is(err, ErrGone) || d.city().Stage != 1 {
		t.Fatalf("stage %d, %v", d.city().Stage, err)
	}
}
