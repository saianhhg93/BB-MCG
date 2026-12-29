// Rules of Thi Câu Cá: who may enter, what a cast needs, how points and ranks move, and what is refused or given back.
package fishing

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	appfishing "mcgame-server/internal/application/fishing"
	appshop "mcgame-server/internal/application/shop"
	domain "mcgame-server/internal/domain/fishing"
)

func want[T comparable](t *testing.T, what string, got, expected T) {
	t.Helper()
	if got != expected {
		t.Fatalf("%s: got %v, want %v", what, got, expected)
	}
}

func mapOf(b *bench, id int64) int {
	m, _ := b.conns[id].GetSceneInfo()
	return m
}

func TestEnterChecks(t *testing.T) {
	cases := map[string]func(b *bench){
		"before":  func(b *bench) { b.now = sunday.Add(-time.Second) },
		"after":   func(b *bench) { b.now = sunday.Add(time.Hour) },
		"monday":  func(b *bench) { b.now = sunday.Add(24 * time.Hour) },
		"channel": func(b *bench) { b.conns[1].SetChannelID(2) },
		"skill":   func(b *bench) { b.skills.level = 0 },
		"level": func(b *bench) {
			c := b.chars.Get(1)
			c.Level = 49
			_ = b.chars.Update(context.Background(), c)
		},
	}
	for name, spoil := range cases {
		b := newBench(t, 1)
		spoil(b)
		b.script(1, "fishing_enter")
		if mapOf(b, 1) != domain.HomeMapID || len(b.store.rows) != 0 {
			t.Fatalf("%s: entered", name)
		}
	}
	b := newBench(t, 1)
	b.script(1, "fishing_enter")
	want(t, "map", mapOf(b, 1), domain.MapID)
	b.script(1, "fishing_leave")
	want(t, "map after leaving", mapOf(b, 1), domain.HomeMapID)
}

func TestShopOnlyForEntrants(t *testing.T) {
	b, ctx := newBench(t, 1), context.Background()
	if _, err := b.shop.BuyItem(ctx, 1, 3957, 1); err == nil {
		t.Fatal("bought outside the contest")
	}
	b.script(1, "fishing_enter")
	res, err := b.shop.BuyItem(ctx, 1, 3957, 5)
	if err != nil || res.Cost != 0 || b.items.Total(2982) != 5 || len(res.AddedItemDTOs) == 0 {
		t.Fatalf("free bait: %+v %v", res, err)
	}
	if _, err := b.shop.BuyItem(ctx, 1, 3957, 1); err == nil {
		t.Fatal("sixth free bait")
	}
	if _, err := b.shop.BuyItem(ctx, 1, 3956, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := b.shop.BuyItem(ctx, 1, 3956, 1); err == nil {
		t.Fatal("second rod")
	}
	if _, err := b.shop.BuyItem(ctx, 1, 3958, 1); err == nil || b.items.Total(2983) != 0 {
		t.Fatal("bait 2 without points")
	}
	c := b.chars.Get(1)
	c.FishingPoint = 100
	_ = b.chars.Update(ctx, c)
	res, err = b.shop.BuyItem(ctx, 1, 3958, 3)
	if err != nil || res.NewMoney != 10 || b.chars.Get(1).FishingPoint != 10 || b.items.Total(2983) != 3 {
		t.Fatalf("paid bait: %+v %v", res, err)
	}
	for _, slot := range []int{2001658, 2976, 2981, 2987} {
		if _, err := b.shop.BuyItem(ctx, 1, slot, 1); err == nil {
			t.Fatalf("slot %d sold by BuyItem", slot)
		}
		if _, err := b.shop.BuySystemItem(ctx, 1, slot, 1); err == nil {
			t.Fatalf("slot %d sold by BuySystemItem", slot)
		}
		if _, err := b.shop.BuySystemItemMulti(ctx, 1, []appshop.PurchaseRequest{{ShopSlotID: slot, Amount: 1}}); err == nil {
			t.Fatalf("slot %d sold by BuySystemItemMulti", slot)
		}
	}
	if _, err := b.shop.BuySpecialGoldItem(ctx, 1, 2981, 1, 1); err == nil {
		t.Fatal("sold for gold")
	}
	want(t, "gold", b.chars.Get(1).Gold, int64(1000))
}

func TestCastNeedsRodAndMatchingBait(t *testing.T) {
	b, ctx := newBench(t, 1), context.Background()
	plan := func(npc int) error { _, err := b.svc.PlanCast(ctx, 1, npc); return err }
	if plan(1573) == nil {
		t.Fatal("cast without entering")
	}
	b.script(1, "fishing_enter")
	bait := b.put(1, 2983, 2)
	if _, err := b.use(1, bait); err != nil {
		t.Fatal(err)
	}
	if plan(1574) == nil {
		t.Fatal("cast without rod")
	}
	b.wearRod(1)
	if plan(1573) == nil || plan(1575) == nil {
		t.Fatal("bait of another level accepted")
	}
	if err := plan(1574); err != nil {
		t.Fatal(err)
	}
	want(t, "bait left", b.items.Total(2983), 1)
	b.now = b.now.Add(61 * time.Minute)
	if plan(1574) == nil {
		t.Fatal("cast after closing")
	}
	b.now = sunday.AddDate(0, 0, 7).Add(time.Minute)
	b.script(1, "fishing_leave")
	b.script(1, "fishing_enter")
	want(t, "old bait dropped", b.items.Total(2983), 0)
	if err := plan(1574); err == nil || !strings.Contains(err.Error(), "Cần Câu") {
		t.Fatalf("expired rod accepted: %v", err)
	}
}

func TestBaitOnlyInContest(t *testing.T) {
	b := newBench(t, 1)
	bait, lamp := b.put(1, 2982, 1), b.put(1, 2987, 1)
	for _, it := range []int64{bait.ID, lamp.ID} {
		res, err := b.use(1, b.items.Get(it))
		if err != nil || res["consumed"] != false {
			t.Fatalf("used outside: %v %v", res, err)
		}
	}
	b.script(1, "fishing_enter")
	if res, err := b.use(1, lamp); err != nil || res["consumed"] != true {
		t.Fatalf("lamp: %v %v", res, err)
	}
	b.wearRod(1)
	cast, err := b.svc.PlanCast(context.Background(), 1, 1577)
	if err != nil || !cast.Lamp {
		t.Fatalf("lamp cast: %+v %v", cast, err)
	}
	for i := 0; i < 95; i++ {
		b.roll = func(n int) int { return i % n }
		out, err := b.svc.FinishCast(context.Background(), 1, cast)
		if err != nil || out.TemplateID < domain.MermaidID || out.TemplateID > domain.SharkID {
			t.Fatalf("lamp caught %+v %v", out, err)
		}
	}
}

func TestSpecialCatches(t *testing.T) {
	b := newBench(t, 1)
	before := b.chars.Get(1)
	if _, err := b.use(1, b.put(1, domain.SharkID, 1)); err != nil {
		t.Fatal(err)
	}
	want(t, "silver", b.chars.Get(1).MoneyBind, before.MoneyBind+6000)
	if _, err := b.use(1, b.put(1, domain.PiranhaID, 1)); err != nil {
		t.Fatal(err)
	}
	if now := b.chars.Get(1); now.Experience == before.Experience && now.Level == before.Level {
		t.Fatal("no experience")
	}
	if _, err := b.use(1, b.put(1, domain.TurtleID, 1)); err != nil || !b.buffs.HasActiveBuff(context.Background(), 1, 2401) {
		t.Fatalf("turtle: %v", err)
	}
	if res, err := b.use(1, b.put(1, domain.MermaidID, 1)); err != nil || res["consumed"] != false {
		t.Fatalf("mermaid: %v %v", res, err)
	}
}

func TestExchange(t *testing.T) {
	b, ctx := newBench(t, 1), context.Background()
	b.script(1, "fishing_enter")
	if _, err := b.svc.Exchange(ctx, 1); err == nil {
		t.Fatal("exchanged nothing")
	}
	for i, id := range []int{2972, 2973, 2974, 2975, 2976} {
		b.put(1, id, i+1)
	}
	out, err := b.svc.Exchange(ctx, 1)
	if err != nil || out.Points != 1+10+30+72+140 {
		t.Fatalf("%+v %v", out, err)
	}
	want(t, "score", b.score(1), 253)
	want(t, "wallet", b.chars.Get(1).FishingPoint, 253)
	want(t, "fish left", b.items.Total(2976), 0)
	if _, err := b.shop.BuyItem(ctx, 1, 3961, 1); err != nil {
		t.Fatal(err)
	}
	want(t, "score after spending", b.score(1), 253)

	old := b.put(1, 2976, 1)
	old.Properties["t"] = strconv.FormatInt(b.now.Add(-time.Second).UnixMilli(), 10)
	b.items.Put(old)
	if _, err := b.svc.Exchange(ctx, 1); err == nil {
		t.Fatal("expired fish accepted")
	}
	b.put(1, 2975, 4)
	b.store.fail = errors.New("db down")
	if _, err := b.svc.Exchange(ctx, 1); err == nil {
		t.Fatal("score not saved but accepted")
	}
	want(t, "fish returned", b.items.Total(2975), 4)
	want(t, "wallet restored", b.chars.Get(1).FishingPoint, 53)
	b.store.fail = nil
	b.chars.FailNext(1)
	if _, err := b.svc.Exchange(ctx, 1); err == nil || b.items.Total(2975) != 4 {
		t.Fatal("wallet not saved but fish gone")
	}
}

func TestExchangeRace(t *testing.T) {
	b := newBench(t, 1)
	b.script(1, "fishing_enter")
	b.put(1, 2976, 10)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = b.svc.Exchange(context.Background(), 1) }()
	}
	wg.Wait()
	want(t, "score", b.score(1), 280)
	want(t, "wallet", b.chars.Get(1).FishingPoint, 280)
}

func TestBagFullKeepsNothing(t *testing.T) {
	b := newBench(t, 1)
	b.script(1, "fishing_enter")
	b.items.FillBag(1, 2360, 400)
	if _, err := b.svc.FinishCast(context.Background(), 1, appfishing.Cast{Level: 1}); err == nil || b.items.Total(2972) != 0 {
		t.Fatalf("caught into a full bag: %v", err)
	}
}

func TestRefusedBuffKeepsBait(t *testing.T) {
	b := newBench(t, 1)
	b.script(1, "fishing_enter")
	if _, err := b.use(1, b.put(1, 2986, 1)); err != nil {
		t.Fatal(err)
	}
	var weaker *appbuff.WeakerBuffError
	if _, err := b.use(1, b.put(1, 2982, 1)); !errors.As(err, &weaker) || b.items.Total(2982) != 1 {
		t.Fatalf("weaker bait: %v", err)
	}
}
