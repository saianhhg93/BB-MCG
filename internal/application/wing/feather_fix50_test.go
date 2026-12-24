// FIX_50: feathers. Sides, limits and prices follow the client; products are bound only through a bound input, and a
// full bag stops the operation before anything is spent.
package wing

import (
	"context"
	"testing"
)

func TestFix50_FeathersOnlyFitTheirSide(t *testing.T) {
	ctx := context.Background()
	w := newFix50World(t)
	w.wing(1676, 3, map[string]interface{}{"holeNum": 32})
	w.repo.items[1].IsBound = false
	w.stack(10, 8501, 3, false)
	w.stack(11, 8521, 1, false)
	w.stack(12, 8522, 1, false)
	w.stack(13, 8511, 1, true)
	placed, out, err := w.svc.AddWingFeather(ctx, 30, 1, map[int]FeatherSlotRef{
		1: {Idx: 10}, 3: {Idx: 10}, 2: {Idx: 11}, 4: {Idx: 12}, 5: {Idx: 13}, 6: {Idx: 10},
	})
	if err != nil || placed != 4 || !out.PetFeathers {
		t.Fatalf("placed %d, %+v, %v", placed, out, err)
	}
	for key, want := range map[string]int{"t1": 8501, "t2": 8521, "t3": 0, "t4": 8522, "t5": 8511, "t6": 0} {
		if w.prop(key) != want {
			t.Fatalf("%s = %d, want %d", key, w.prop(key), want)
		}
	}
	if w.total(8501) != 2 || !w.repo.items[1].IsBound {
		t.Fatalf("%d feathers left, bound %v", w.total(8501), w.repo.items[1].IsBound)
	}
}

func TestFix50_RemovalCostsByFeatherColour(t *testing.T) {
	ctx := context.Background()
	for tid, price := range map[int]int64{8511: 25000, 8502: 4500000} {
		w := newFix50World(t)
		w.wing(1676, 4, map[string]interface{}{"holeNum": 11, "t1": tid})
		start := w.silver()
		ok, out, err := w.svc.FeatherDel(ctx, 30, 1, 1)
		if err != nil || !ok || start-w.silver() != price || w.total(tid) != 1 || w.prop("t1") != 0 || len(out.Added) != 1 || !out.Added[0].IsBound {
			t.Fatalf("feather %d: ok %v, paid %d, %+v, %v", tid, ok, start-w.silver(), out, err)
		}
	}
}

func TestFix50_FullBagSpendsNothing(t *testing.T) {
	ctx := context.Background()
	w := newFix50World(t)
	w.wing(1676, 4, map[string]interface{}{"holeNum": 11, "t1": 8502})
	w.stack(10, 8501, 6, false)
	w.stack(11, 8511, 2, false)
	w.stack(12, 8601, 2, false)
	w.fillBag()
	start := w.silver()
	if ok, out, _ := w.svc.FeatherDel(ctx, 30, 1, 1); ok || out.Notice == "" || w.prop("t1") != 8502 {
		t.Fatalf("removal with a full bag: %v %+v", ok, out)
	}
	if out, _ := w.svc.FeatherUpdate(ctx, 30, 10, -1, -1, true, false); out.Response["flag"] != false || out.Notice == "" {
		t.Fatalf("upgrade with a full bag: %+v", out)
	}
	if out, _ := w.svc.FeatherMix(ctx, 30, FeatherSlotRef{Idx: 12}, map[string]FeatherSlotRef{"1": {Idx: 10}, "2": {Idx: 11}}, -1, 0); out.Response["f"] != false || out.Notice == "" {
		t.Fatalf("fusion with a full bag: %+v", out)
	}
	if w.silver() != start || w.total(8501) != 6 || w.total(8511) != 2 || w.total(8601) != 2 {
		t.Fatal("a full bag still spent items")
	}
}

func TestFix50_UpgradeOnceOrAll(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		once, luckBound  bool
		left, luck, made int
	}{{true, false, 12, 8, 1}, {false, true, 2, 4, 3}} {
		w := newFix50World(t)
		w.stack(10, 8501, 17, false)
		w.stack(11, featherUpdateLuckTID, 10, tc.luckBound)
		out, err := w.svc.FeatherUpdate(ctx, 30, 10, 11, 2, tc.once, false)
		if err != nil || out.Response["finalNum"] != tc.made || out.Response["num"] != tc.left || out.Response["lnum"] != tc.luck || w.total(8502) != tc.made {
			t.Fatalf("once %v: %+v %v", tc.once, out, err)
		}
		if len(out.Added) != 1 || out.Added[0].IsBound != tc.luckBound {
			t.Fatalf("bound product %+v", out.Added)
		}
	}
}

func TestFix50_MixIgnoresLuckThatWasNotSpent(t *testing.T) {
	ctx := context.Background()
	mix := func(roll int, luckID int64, luckNum int) (*fix50World, *Outcome) {
		w := newFix50World(t)
		w.roll = roll
		w.stack(10, 8501, 2, false)
		w.stack(11, 8511, 1, false)
		w.stack(12, 8601, 3, false)
		w.stack(13, featherMixLuckTID, 5, false)
		out, err := w.svc.FeatherMix(ctx, 30, FeatherSlotRef{Idx: 12}, map[string]FeatherSlotRef{"1": {Idx: 10}, "2": {Idx: 11}}, luckID, luckNum)
		if err != nil {
			t.Fatal(err)
		}
		return w, out
	}
	w, out := mix(65, -1, 4)
	if out.Response["f"] != false || w.total(8502) != 0 || out.Response["fnum"] != 2 || w.total(8501) != 1 || w.total(8511) != 0 || w.total(featherMixLuckTID) != 5 {
		t.Fatalf("free luck: %+v", out.Response)
	}
	w, out = mix(65, 13, 1)
	if out.Response["f"] != true || w.total(8502) != 1 || w.total(featherMixLuckTID) != 4 || out.Added[0].IsBound {
		t.Fatalf("paid luck: %+v", out.Response)
	}
	if _, out = mix(0, 13, 6); out.Response["fid"] != -2 {
		t.Fatalf("missing luck: %+v", out.Response)
	}
}
