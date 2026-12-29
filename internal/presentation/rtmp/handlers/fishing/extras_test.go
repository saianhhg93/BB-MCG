// Golden schools, chests, the cast timer, and the closing of the contest with its prizes.
package fishing

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	appfishing "mcgame-server/internal/application/fishing"
	domain "mcgame-server/internal/domain/fishing"
)

func (b *bench) at(d time.Duration) {
	b.now = sunday.Add(d)
	b.h.Tick(context.Background(), b.now)
}

func (b *bench) chests() []int {
	var ids []int
	for _, sp := range b.svc.Spawns() {
		if appfishing.IsChest(sp.ID) {
			ids = append(ids, sp.ID)
		}
	}
	return ids
}

func (b *bench) give(id int64, points int) {
	c := b.chars.Get(id)
	c.FishingPoint += points
	_ = b.chars.Update(context.Background(), c)
	_, _, _ = b.store.AddScore(context.Background(), domain.SeasonAt(b.now).Key(), id, points)
}

func TestSpawnsFollowTheClock(t *testing.T) {
	b := newBench(t, 1)
	count := func() int {
		list := map[string]interface{}{}
		b.h.AddTo(list, domain.MapID, 1)
		return len(list)
	}
	b.at(-time.Minute)
	want(t, "before", count(), 0)
	b.at(time.Minute)
	want(t, "schools", count(), 5)
	b.at(6 * time.Minute)
	want(t, "with chests", count(), 10)
	b.at(11 * time.Minute)
	want(t, "with golden", count(), 11)
	b.at(14 * time.Minute)
	want(t, "golden gone", count(), 10)
	list := map[string]interface{}{}
	b.h.AddTo(list, domain.MapID, 2)
	b.h.AddTo(list, 9, 1)
	want(t, "other places", len(list), 0)
	b.at(time.Hour)
	want(t, "closed", count(), 0)
}

func TestChestOpenedOnce(t *testing.T) {
	b := newBench(t, 1, 2)
	b.script(1, "fishing_enter")
	b.script(2, "fishing_enter")
	b.at(6 * time.Minute)
	chest := b.chests()[0]
	if _, err := b.svc.OpenChest(context.Background(), 1, chest); err == nil {
		t.Fatal("opened without points")
	}
	want(t, "chest kept", len(b.chests()), 5)
	want(t, "no fish", b.items.Total(2974), 0)
	b.give(1, 25)
	b.give(2, 25)
	var opened atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int64) {
			defer wg.Done()
			if _, err := b.svc.OpenChest(context.Background(), id, chest); err == nil {
				opened.Add(1)
			}
		}(int64(1 + i%2))
	}
	wg.Wait()
	want(t, "openings", opened.Load(), 1)
	want(t, "points left", b.chars.Get(1).FishingPoint+b.chars.Get(2).FishingPoint, 40)
	want(t, "score kept", b.score(1)+b.score(2), 50)
	want(t, "fish", b.items.Total(2974), 1)
}

func TestGoldenSchool(t *testing.T) {
	b, ctx := newBench(t, 1), context.Background()
	b.script(1, "fishing_enter")
	b.wearRod(1)
	b.give(1, 150)
	b.at(11 * time.Minute)
	if _, err := b.svc.PlanCast(ctx, 1, domain.GoldenNPC); err == nil {
		t.Fatal("150 points is not above 150")
	}
	b.give(1, 1)
	cast, err := b.svc.PlanCast(ctx, 1, domain.GoldenNPC)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if out, err := b.svc.FinishCast(ctx, 1, cast); err != nil || out.TemplateID < 2975 {
			t.Fatalf("golden %d: %+v %v", i, out, err)
		}
	}
	if _, err := b.svc.FinishCast(ctx, 1, cast); err == nil {
		t.Fatal("fourth golden fish")
	}
	b.at(21 * time.Minute)
	if _, err := b.svc.FinishCast(ctx, 1, cast); err != nil {
		t.Fatalf("next golden school: %v", err)
	}
	b.at(26 * time.Minute)
	if _, err := b.svc.PlanCast(ctx, 1, domain.GoldenNPC); err == nil {
		t.Fatal("golden school still there")
	}
}

func TestCastCancelAndFinish(t *testing.T) {
	b := newBench(t, 1)
	b.script(1, "fishing_enter")
	conn := b.conns[1]
	run := func(cast appfishing.Cast) chan struct{} {
		stop := make(chan struct{})
		b.h.mu.Lock()
		b.h.casts[conn.ID] = stop
		b.h.mu.Unlock()
		done := make(chan struct{})
		go func() { b.h.wait(conn, 1, cast, stop); close(done) }()
		return done
	}
	done := run(appfishing.Cast{Level: 1, Time: time.Hour})
	if !b.h.Cancel(conn) || b.h.Cancel(conn) {
		t.Fatal("cancel must work exactly once")
	}
	<-done
	want(t, "nothing caught", b.items.Total(2972), 0)
	<-run(appfishing.Cast{Level: 1, Time: time.Millisecond})
	want(t, "caught", b.items.Total(2972), 1)
	conn.SetSceneInfo(domain.HomeMapID, 1)
	<-run(appfishing.Cast{Level: 1, Time: time.Millisecond})
	want(t, "left the map", b.items.Total(2972), 1)
}

func TestCloseAndPrizes(t *testing.T) {
	b, ctx := newBench(t, 1, 2, 3, 4), context.Background()
	for id := int64(1); id <= 4; id++ {
		b.script(id, "fishing_enter")
	}
	b.give(2, 50)
	b.give(1, 50)
	b.give(3, 90)
	b.give(4, 10)
	b.srv.RemoveConnection(1)
	silver := b.chars.Get(3).MoneyBind
	b.at(time.Hour)
	want(t, "sent home", mapOf(b, 4), domain.HomeMapID)
	want(t, "first silver", b.chars.Get(3).MoneyBind, silver+180000)
	if b.store.titles[142].Sub(b.now) != 7*24*time.Hour || b.store.titles[143].IsZero() || !b.store.titles[144].IsZero() {
		t.Fatalf("titles %v", b.store.titles)
	}
	if !strings.Contains(strings.Join(b.spies[4].msgs, "\n"), "hạng 1 P3 (90 điểm), hạng 2 P2 (50 điểm), hạng 3 P1 (50 điểm)") {
		t.Fatal("ranking not announced")
	}
	b.h.closed = ""
	b.at(time.Hour + time.Minute)
	want(t, "paid once", b.chars.Get(3).MoneyBind, silver+180000)
	if res, err := b.svc.ClaimPrize(ctx, 4); err != nil || res != nil {
		t.Fatalf("fourth place: %+v %v", res, err)
	}
	b.chars.FailNext(1)
	if _, err := b.svc.ClaimPrize(ctx, 1); err == nil {
		t.Fatal("prize not saved but claimed")
	}
	b.now = sunday.Add(time.Hour + 7*24*time.Hour)
	if res, _ := b.svc.ClaimPrize(ctx, 1); res != nil {
		t.Fatal("claimed after seven days")
	}
	b.now = b.now.Add(-time.Second)
	if res, err := b.svc.ClaimPrize(ctx, 1); err != nil || res == nil || res.Place != 3 {
		t.Fatalf("late claim: %+v %v", res, err)
	}
	if res, _ := b.svc.ClaimPrize(ctx, 1); res != nil {
		t.Fatal("claimed twice")
	}
}

func TestClickRouting(t *testing.T) {
	b := newBench(t, 1)
	for _, npc := range []int{1572, 1595, 1573, 1635, 900000000} {
		if !b.h.Click(b.ctx(1), 1, npc) {
			t.Fatalf("npc %d not handled", npc)
		}
	}
	if b.h.Click(b.ctx(1), 1, 283) || b.h.Script(b.ctx(1), 1, "fishing_unknown") {
		t.Fatal("took something foreign")
	}
	if len(b.h.casts) != 0 {
		t.Fatal("cast started while closed out")
	}
}
