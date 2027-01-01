// Thú Vương Tranh Bá rules: calendar, hours, ticket, turns, the swap of places and awards claimed once.
package petarena

import (
	"context"
	"sync"
	"testing"
	"time"

	apppet "mcgame-server/internal/application/pet"
)

func newKing(t *testing.T, ids ...int64) *arenaFixture {
	t.Helper()
	levels := map[int64]int{}
	for _, id := range ids {
		levels[id] = 100
	}
	f := newArenaFixture(3, levels)
	for _, id := range ids {
		f.chars.chars[id].GoldBind = 500
		if _, err := f.svc.KingBuyTicket(context.Background(), id); err != nil {
			t.Fatal(err)
		}
		if err := f.svc.KingSetTeam(context.Background(), id, teamConf()); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f *arenaFixture) places(t *testing.T) []int64 {
	t.Helper()
	rows, err := f.svc.kingBoard(context.Background(), kingSeasonBase+weekSeason(f.clock))
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, row := range rows {
		ids = append(ids, row.entry.CharacterID)
	}
	return ids
}

func TestKingCalendar(t *testing.T) {
	want := []int{KingAwards, KingIdle, KingIdle, KingRunning, KingAwards, KingIdle, KingIdle, KingRunning}
	for week, state := range want {
		f := newArenaFixture(week, nil)
		phase := f.svc.KingPhase()
		if phase.State != state {
			t.Errorf("week %d: state %d, want %d", week, phase.State, state)
		}
		if _, err := currentSeason(f.clock, true); (state == KingRunning) != (err != nil) {
			t.Errorf("week %d: both event arenas or none are open", week)
		}
		if state == KingIdle && (!phase.Start.After(f.clock) || activityWeek(weekSeason(phase.Start)) != kingWeek) {
			t.Errorf("week %d: next start %v", week, phase.Start)
		}
	}
	f := newArenaFixture(1, nil)
	f.svc.OpenKingEarly()
	if f.svc.KingPhase().State != KingRunning {
		t.Error("the play-test switch does not open it")
	}
}

func TestKingTicket(t *testing.T) {
	ctx := context.Background()
	f := newArenaFixture(3, map[int64]int{1: 94, 2: 95})
	_, err := f.svc.KingBuyTicket(ctx, 1)
	wantErr(t, "level", err, ErrKingLevel)
	_, err = f.svc.KingBuyTicket(ctx, 2)
	wantErr(t, "bound gold", err, ErrKingBoundGold)
	wantErr(t, "team without ticket", f.svc.KingSetTeam(ctx, 2, teamConf()), ErrKingTicket)
	f.chars.chars[2].GoldBind = 350
	for i := 0; i < 2; i++ {
		if char, err := f.svc.KingBuyTicket(ctx, 2); err != nil || char.GoldBind != 50 {
			t.Fatalf("ticket %d: %v %v", i, char, err)
		}
	}
	if view, _ := f.svc.KingView(ctx, 2); view["paid"] != true || view["placed"] != false || view["rank"] != 0 {
		t.Fatalf("view %v", view)
	}
	_, err = f.svc.KingFight(ctx, 2, 1)
	wantErr(t, "no team", err, ErrKingTeam)
	if err := f.svc.KingSetTeam(ctx, 2, teamConf()); err != nil {
		t.Fatal(err)
	}
	if rules := f.teams.rules; !rules.FullField || rules.Seats != 8 || rules.MinTopGrowth != 1.9 || rules.OwnerLevel != 95 {
		t.Fatalf("rules %+v", rules)
	}
	closed := newArenaFixture(1, map[int64]int{1: 100})
	_, err = closed.svc.KingBuyTicket(ctx, 1)
	wantErr(t, "closed", err, ErrKingClosed)
}

func TestKingFightSwapsPlacesOnlyUpwards(t *testing.T) {
	ctx := context.Background()
	f := newKing(t, 1, 2, 3)
	out, err := f.svc.KingFight(ctx, 3, 1)
	if err != nil || !out.Won || out.Points != 21 || out.NewPlace != 1 || out.Char.PetArenaPoint != 21 {
		t.Fatalf("%+v %v", out, err)
	}
	if got := f.places(t); got[0] != 3 || got[1] != 2 || got[2] != 1 {
		t.Fatalf("places %v", got)
	}
	_, err = f.svc.KingFight(ctx, 3, 2)
	wantErr(t, "wait", err, ErrCooldown)
	f.clock = f.clock.Add(11 * time.Minute)
	if out, err = f.svc.KingFight(ctx, 3, 2); err != nil || out.NewPlace != 0 || f.places(t)[0] != 3 {
		t.Fatalf("win against a lower place: %+v %v %v", out, err, f.places(t))
	}
	f.duel.win = false
	if out, err = f.svc.KingFight(ctx, 1, 3); err != nil || out.Points != 7 || f.places(t)[0] != 3 {
		t.Fatalf("defeat: %+v %v %v", out, err, f.places(t))
	}
	_, err = f.svc.KingFight(ctx, 2, 2)
	wantErr(t, "self", err, ErrKingTarget)
	_, err = f.svc.KingFight(ctx, 2, 99)
	wantErr(t, "stranger", err, ErrKingTarget)
	f.clock = f.clock.Add(11 * time.Hour)
	_, err = f.svc.KingFight(ctx, 2, 3)
	wantErr(t, "night", err, ErrKingHours)
}

func TestKingChallengesAtTheSameTimeKeepEveryPlaceOnce(t *testing.T) {
	f := newKing(t, 1, 2, 3, 4, 5, 6)
	var wg sync.WaitGroup
	for id := int64(2); id <= 6; id++ {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			if _, err := f.svc.KingFight(context.Background(), id, 1); err != nil {
				t.Errorf("%d: %v", id, err)
			}
		}(id)
	}
	wg.Wait()
	seen := map[int]bool{}
	for key, entry := range f.repo.entries {
		place := entryInt(&entry, entryPlaceKey)
		if key.season >= kingSeasonBase && (place < 1 || place > 6 || seen[place]) {
			t.Fatalf("place %d of %d is wrong or taken twice", place, key.charID)
		}
		seen[place] = true
	}
}

func TestKingOnlyPlayersInTheWindow(t *testing.T) {
	ids := make([]int64, 20)
	for i := range ids {
		ids[i] = int64(i + 1)
	}
	f := newKing(t, ids...)
	_, err := f.svc.KingFight(context.Background(), 20, 1)
	wantErr(t, "too far", err, ErrKingTarget)
	view, err := f.svc.KingView(context.Background(), 20)
	if err != nil || len(view["rows"].([]interface{})) != 11 || view["rank"] != 20 {
		t.Fatalf("%v %v", view, err)
	}
}

func TestKingTurns(t *testing.T) {
	ctx := context.Background()
	f := newKing(t, 1, 2)
	if KingTurnPrice(20) != 5 || KingTurnPrice(21) != 10 || KingTurnPrice(39) != 100 || KingTurnPrice(500) != 100 {
		t.Fatal("turn prices are wrong")
	}
	for i := 0; i < 20; i++ {
		if _, err := f.svc.KingFight(ctx, 1, 2); err != nil {
			t.Fatal(err)
		}
		f.clock = f.clock.Add(601 * time.Second)
	}
	_, err := f.svc.KingFight(ctx, 1, 2)
	wantErr(t, "no turns", err, ErrNoFights)
	_, err = f.svc.KingBuyTurn(ctx, 1, 21)
	wantErr(t, "stale price", err, ErrKingPrice)
	if char, err := f.svc.KingBuyTurn(ctx, 1, 20); err != nil || char.Gold != 995 {
		t.Fatalf("%v %v", char, err)
	}
	if _, err = f.svc.KingFight(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	if char, err := f.svc.KingClearWait(ctx, 1); err != nil || char.Gold != 975 {
		t.Fatalf("%v %v", char, err)
	}
}

func TestKingAwardOnce(t *testing.T) {
	ctx := context.Background()
	f := newKing(t, 1, 2)
	_, _, err := f.svc.KingClaim(ctx, 1)
	wantErr(t, "still running", err, ErrKingAward)
	f.clock = f.clock.AddDate(0, 0, 7)
	char, points, err := f.svc.KingClaim(ctx, 1)
	if err != nil || points != 7204 || char.PetArenaPoint != 7204 {
		t.Fatalf("first place: %d %v", points, err)
	}
	_, _, err = f.svc.KingClaim(ctx, 1)
	wantErr(t, "twice", err, ErrClaimed)
	view, _ := f.svc.KingView(ctx, 1)
	if view["claimed"] != true || view["rank"] != 1 || view["award"] != 7204 {
		t.Fatalf("view %v", view)
	}
	f.chars.fail = apppet.ErrDuelEmpty
	if _, _, err = f.svc.KingClaim(ctx, 2); err == nil {
		t.Fatal("a failed credit must be reported")
	}
	f.chars.fail = nil
	if _, points, err = f.svc.KingClaim(ctx, 2); err != nil || points != 7063 {
		t.Fatalf("award lost after a failure: %d %v", points, err)
	}
	f.clock = f.clock.AddDate(0, 0, 7)
	_, _, err = f.svc.KingClaim(ctx, 2)
	wantErr(t, "too late", err, ErrKingAward)
}
