// FIX_51: hole encoding, prices, refusals that spend nothing, refunds and the double click race of the stone seal.
package stoneseal

import (
	"context"
	"errors"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/testsupport/memrepo"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type sealWorld struct {
	t     *testing.T
	svc   *Service
	items *memrepo.Items
	chars *memrepo.Characters
	feats *memrepo.Features
}

func newSealWorld(t *testing.T) *sealWorld {
	data := memrepo.GameData(t, map[string][]string{"TBL_ITEM_TEMPLATE": {
		`{"id":16,"kind":6,"type":600,"stackMax":99999}`,
		`{"id":11,"kind":5,"type":503,"stackMax":99999}`,
		`{"id":99,"kind":5,"type":550,"stackMax":99999}`,
	}})
	w := &sealWorld{t: t, items: memrepo.NewItems(), feats: memrepo.NewFeatures(),
		chars: memrepo.NewCharacters(&domainchar.Character{ID: 1, Gold: 100000, StoneSealPoint: 100000, BagSlotNum: 210})}
	itemSvc := appitem.NewService(w.items, zap.NewNop())
	itemSvc.SetGameDataManager(data)
	w.svc = NewService(w.feats, w.chars, itemSvc, zap.NewNop())
	for color := 0; color < 5; color++ {
		w.stack(int64(20+color), 16, 30, color, false)
	}
	w.stack(30, 11, 30, 0, true)
	w.stack(31, 99, 5, 0, false)
	return w
}

func (w *sealWorld) stack(id int64, tid, count, color int, bound bool) {
	w.items.Put(&domainitem.Item{ID: id, CharacterID: 1, TemplateID: tid, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: int(id), StackCount: count, ColorCode: color, IsBound: bound})
}

func (w *sealWorld) dust() int { return w.chars.Get(1).StoneSealPoint }

func (w *sealWorld) hole(equip, seal string) interface{} {
	w.t.Helper()
	data, err := w.svc.GetData(context.Background(), 1)
	if err != nil {
		w.t.Fatal(err)
	}
	entry, _ := data[equip].(map[string]interface{})
	holes, _ := entry["data"].(map[string]interface{})
	return holes[seal]
}

func TestFix51_BoredHoleIsOpenForBothClients(t *testing.T) {
	ctx := context.Background()
	w := newSealWorld(t)
	want := []int{50, 60, 77, 102, 136, 180, 234, 299, 375, 463}
	for hole := 1; hole <= 10; hole++ {
		before := w.dust()
		diamond := int64(20 + boreDiamondColor[hole-1])
		if hole%2 == 1 && hole > 1 {
			if _, err := w.svc.Bore(ctx, 1, 1, hole, PayModeBoreDust, diamond-1); !errors.Is(err, ErrNotDiamond) {
				t.Fatalf("hole %d took a weaker diamond: %v", hole, err)
			}
		}
		result, err := w.svc.Bore(ctx, 1, 1, hole, PayModeBoreDust, diamond)
		if err != nil {
			t.Fatalf("hole %d: %v", hole, err)
		}
		holes := result.Data["1"].(map[string]interface{})["data"].(map[string]interface{})
		if len(holes) != hole {
			t.Fatalf("%d holes after boring %d", len(holes), hole)
		}
		for key, value := range holes {
			if value.(int) <= -1 {
				t.Fatalf("%s = %v is drawn as locked", key, value)
			}
		}
		if spent := before - w.dust(); spent != want[hole-1] {
			t.Fatalf("hole %d cost %d dust, want %d", hole, spent, want[hole-1])
		}
	}
	if w.items.Total(16) != 140 {
		t.Fatalf("%d diamonds left, want 140", w.items.Total(16))
	}
	if _, err := w.svc.Bore(ctx, 1, 1, 4, PayModeBoreDust, 20); !errors.Is(err, ErrHoleAlreadyBored) {
		t.Fatalf("bored twice: %v", err)
	}
}

func TestFix51_OldLockedHolesOpenOnLoad(t *testing.T) {
	w := newSealWorld(t)
	_ = w.feats.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{CharacterID: 1, FeatureKey: featureKey,
		State: map[string]interface{}{"stone": map[string]interface{}{"1": map[string]interface{}{"lvl": 5, "data": map[string]interface{}{"s1": -1, "s2": -1, "s3": 11}}}}})
	if w.hole("1", "s1") != 0 || w.hole("1", "s2") != 0 || w.hole("1", "s3") != 11 || w.hole("1", "s4") != nil {
		t.Fatal("holes paid before FIX_51 must be open and empty")
	}
	if _, err := w.svc.SetStone(context.Background(), 1, 1, 1, 30, false); err != nil {
		t.Fatal(err)
	}
}

func TestFix51_RefusalsSpendNothing(t *testing.T) {
	ctx := context.Background()
	w := newSealWorld(t)
	poor := w.chars.Get(1)
	poor.StoneSealPoint, poor.Gold = 10, 10
	_ = w.chars.Update(ctx, poor)
	steps := map[string]struct {
		run  func() error
		want error
	}{
		"dust":     {func() error { _, err := w.svc.Bore(ctx, 1, 3, 1, PayModeBoreDust, 20); return err }, ErrInsufficientDust},
		"gold":     {func() error { _, err := w.svc.Bore(ctx, 1, 3, 1, PayModeGold, 0); return err }, ErrInsufficientGold},
		"material": {func() error { _, err := w.svc.Bore(ctx, 1, 3, 1, PayModeBoreDust, 30); return err }, ErrNotDiamond},
		"missing":  {func() error { _, err := w.svc.Bore(ctx, 1, 3, 1, PayModeBoreDust, 0); return err }, ErrItemNotFound},
		"locked":   {func() error { _, err := w.svc.SetStone(ctx, 1, 3, 1, 30, false); return err }, ErrHoleNotBored},
		"empty":    {func() error { _, err := w.svc.RemoveStone(ctx, 1, 3, 1); return err }, ErrHoleEmpty},
		"equip":    {func() error { _, err := w.svc.Bore(ctx, 1, 13, 1, PayModeGold, 0); return err }, ErrInvalidEquip},
		"seal":     {func() error { _, err := w.svc.Bore(ctx, 1, 3, 11, PayModeGold, 0); return err }, ErrInvalidSeal},
	}
	for name, step := range steps {
		if err := step.run(); !errors.Is(err, step.want) {
			t.Fatalf("%s: %v, want %v", name, err, step.want)
		}
	}
	if w.items.Total(16) != 150 || w.items.Total(11) != 30 || w.dust() != 10 {
		t.Fatal("a refusal spent something")
	}
}

func TestFix51_StonesAreNeverLostOrCopied(t *testing.T) {
	ctx := context.Background()
	w := newSealWorld(t)
	for hole := 1; hole <= 4; hole++ {
		if _, err := w.svc.Bore(ctx, 1, 7, hole, PayModeGold, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.svc.SetStone(ctx, 1, 7, 1, 31, false); !errors.Is(err, ErrNotSealStone) {
		t.Fatalf("a fragment was set: %v", err)
	}
	w.items.Put(&domainitem.Item{ID: 40, CharacterID: 1, TemplateID: 11, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeTempBag, SlotIndex: 80, StackCount: 1})
	result, err := w.svc.SetStone(ctx, 1, 7, 1, 80, true)
	if err != nil || !result.Ledger.Drain().TempBag || w.items.Get(40) != nil {
		t.Fatalf("temp bag stone: %v", err)
	}
	for hole := 2; hole <= 3; hole++ {
		if _, err := w.svc.SetStone(ctx, 1, 7, hole, 30, false); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.svc.SetStone(ctx, 1, 7, 2, 30, false); !errors.Is(err, ErrHoleOccupied) {
		t.Fatalf("occupied hole: %v", err)
	}
	if _, err := w.svc.SwapStone(ctx, 1, 7, 1, 4); err != nil || w.hole("7", "s4") != 11 || w.hole("7", "s1") != 0 {
		t.Fatalf("swap with an empty hole: %v", err)
	}
	w.items.FillBag(1, 99, 210)
	if _, err := w.svc.RemoveStone(ctx, 1, 7, 4); !errors.Is(err, pkgerrors.ErrInventoryFull) || w.hole("7", "s4") != 11 {
		t.Fatalf("a full bag must keep the stone in place: %v", err)
	}
	_ = w.items.Delete(ctx, 31)
	w.feats.FailNext(1)
	if _, err := w.svc.RemoveAllStone(ctx, 1, 7); err == nil || w.items.Total(11) != 28 || w.hole("7", "s2") != 11 {
		t.Fatalf("a failed save copied stones: %v, %d", err, w.items.Total(11))
	}
	if _, err := w.svc.RemoveAllStone(ctx, 1, 7); err != nil || w.items.Total(11) != 31 {
		t.Fatalf("quick removal: %v, %d stones", err, w.items.Total(11))
	}
	if stack := w.items.Get(30); stack.StackCount != 30 || !stack.IsBound {
		t.Fatalf("bound stones did not return bound: %+v", stack)
	}
}

func TestFix51_SealLevelsAndRefund(t *testing.T) {
	ctx := context.Background()
	w := newSealWorld(t)
	for i, cost := range []int{110, 275, 529, 582} {
		before := w.dust()
		result, err := w.svc.Succinct(ctx, 1, 12, PayModeSuccDust)
		if err != nil || result.Data["12"].(map[string]interface{})["lvl"] != i+2 || before-w.dust() != cost {
			t.Fatalf("level %d: %v, %d dust", i+2, err, before-w.dust())
		}
	}
	if _, err := w.svc.Succinct(ctx, 1, 12, PayModeSuccDust); !errors.Is(err, ErrMaxSealLevel) {
		t.Fatal(err)
	}
	before := w.dust()
	w.feats.FailNext(1)
	if _, err := w.svc.Bore(ctx, 1, 2, 1, PayModeBoreDust, 20); err == nil || w.dust() != before || w.items.Total(16) != 150 {
		t.Fatalf("a failed save kept the price: %v", err)
	}
}

func TestFix51_ParallelClicksPayOnce(t *testing.T) {
	w := newSealWorld(t)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = w.svc.Bore(context.Background(), 1, 5, 1, PayModeBoreDust, 20)
		}()
	}
	wg.Wait()
	if w.dust() != 100000-50 || w.items.Total(16) != 149 {
		t.Fatalf("dust %d, diamonds %d", w.dust(), w.items.Total(16))
	}
}
