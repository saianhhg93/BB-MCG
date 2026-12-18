// Open-sourced by BaoLT

package prs

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func newCollectService(t *testing.T, char *domainchar.Character) (*Service, *fakeCharRepo) {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	raw := make([]json.RawMessage, 0, 10)
	for id := 1; id <= 10; id++ {
		raw = append(raw, json.RawMessage(
			`{"id":`+itoa(id)+`,"cost_crystal":`+itoa(id*200)+`,"show_id":`+itoa(id)+`}`))
	}
	if err := mgr.GetCache().LoadTable(models.TablePrsChip, raw); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
	charRepo := &fakeCharRepo{chars: map[int64]*domainchar.Character{}}
	if char != nil {
		charRepo.chars[char.ID] = char
	}
	svc := NewService(newFakeRepo(), charRepo, mgr, zap.NewNop())
	svc.SetRandSource(rand.NewSource(42))
	svc.SetNowFunc(func() time.Time { return time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC) })
	return svc, charRepo
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func bagTotal(bag map[int]ChipSlot) int {
	total := 0
	for _, slot := range bag {
		total += slot.ChipNum
	}
	return total
}

func TestFreeCollect_ConsumesWaterGrantsStoneAndRejectsEmptyWater(t *testing.T) {
	char := &domainchar.Character{ID: 1, RealSoulWater: 2, RealSoulStone: 100}
	svc, charRepo := newCollectService(t, char)
	ctx := context.Background()

	res1, err := svc.FreeCollect(ctx, 1)
	if err != nil {
		t.Fatalf("FreeCollect 1: %v", err)
	}
	if res1.WaterSpent != 1 || res1.WaterAfter != 1 || charRepo.chars[1].RealSoulWater != 1 {
		t.Fatalf("water mismatch: %+v", res1)
	}
	if res1.StoneGained != freeCollectStoneGain || charRepo.chars[1].RealSoulStone != 125 {
		t.Fatalf("stone mismatch: %+v", res1)
	}

	if _, err := svc.FreeCollect(ctx, 1); err != nil {
		t.Fatalf("FreeCollect 2: %v", err)
	}
	if _, err := svc.FreeCollect(ctx, 1); !errors.Is(err, ErrInsufficientWater) {
		t.Fatalf("want ErrInsufficientWater, got %v", err)
	}
	if charRepo.chars[1].RealSoulWater != 0 || charRepo.chars[1].RealSoulStone != 150 {
		t.Fatalf("balances tampered on failure: water=%d stone=%d", charRepo.chars[1].RealSoulWater, charRepo.chars[1].RealSoulStone)
	}
}

func TestGoldCollect_DeductsGoldGrantsStoneAndChipOrCrystal(t *testing.T) {
	char := &domainchar.Character{ID: 1, Gold: 1000}
	svc, charRepo := newCollectService(t, char)
	ctx := context.Background()

	res, err := svc.GoldCollect(ctx, 1)
	if err != nil {
		t.Fatalf("GoldCollect: %v", err)
	}
	if charRepo.chars[1].Gold != 1000-goldCollectCost {
		t.Fatalf("gold = %d, want %d", charRepo.chars[1].Gold, 1000-goldCollectCost)
	}
	if res.StoneGained != goldCollectStoneGain || charRepo.chars[1].RealSoulStone != goldCollectStoneGain {
		t.Fatalf("stone gain mismatch: %+v", res)
	}
	chipCount := bagTotal(res.State.ChipBag)
	if (chipCount == 1 && res.CrystalGained == 0) == (chipCount == 0 && res.CrystalGained == goldCollectMissCrystalGain) {
		t.Fatalf("expected either 1 chip or 148 crystal, got chips=%d crystal=%d", chipCount, res.CrystalGained)
	}
}

func TestGoldCollectThree_Deducts888Grants150StoneSixRollsMinOneChip(t *testing.T) {
	char := &domainchar.Character{ID: 1, Gold: 1000}
	svc, charRepo := newCollectService(t, char)
	ctx := context.Background()

	res, err := svc.GoldCollectThree(ctx, 1)
	if err != nil {
		t.Fatalf("GoldCollectThree: %v", err)
	}
	if charRepo.chars[1].Gold != 1000-goldCollectThreeCost {
		t.Fatalf("gold = %d, want %d", charRepo.chars[1].Gold, 1000-goldCollectThreeCost)
	}
	if res.StoneGained != goldCollectThreeStoneGain || charRepo.chars[1].RealSoulStone != goldCollectThreeStoneGain {
		t.Fatalf("stone gain = %d, want %d", res.StoneGained, goldCollectThreeStoneGain)
	}
	totalChips := bagTotal(res.State.ChipBag)
	if totalChips < 1 || totalChips > goldCollectThreeRolls {
		t.Fatalf("total chips = %d, want 1..%d", totalChips, goldCollectThreeRolls)
	}
	misses := res.CrystalGained / goldCollectMissCrystalGain
	if totalChips+misses != goldCollectThreeRolls || res.CrystalGained%goldCollectMissCrystalGain != 0 {
		t.Fatalf("expected chips(%d) + crystalMisses(%d) == 6, crystal=%d", totalChips, misses, res.CrystalGained)
	}
}

func TestGoldCollect_InsufficientGoldNoDeductNoChip(t *testing.T) {
	char := &domainchar.Character{ID: 1, Gold: 100}
	svc, charRepo := newCollectService(t, char)
	ctx := context.Background()

	if _, err := svc.GoldCollect(ctx, 1); !errors.Is(err, ErrInsufficientGold) {
		t.Fatalf("want ErrInsufficientGold, got %v", err)
	}
	if charRepo.chars[1].Gold != 100 {
		t.Fatalf("gold should be untouched, got %d", charRepo.chars[1].Gold)
	}
	state, _ := svc.loadState(ctx, 1)
	if bagTotal(state.ChipBag) != 0 {
		t.Fatalf("no chip should be granted on failure, bag=%d", bagTotal(state.ChipBag))
	}
}

func TestGoldCollect_DoesNotUseArenaPointForGold(t *testing.T) {
	char := &domainchar.Character{ID: 1, Gold: 1000, ArenaPoints: 7}
	svc, charRepo := newCollectService(t, char)
	if _, err := svc.GoldCollect(context.Background(), 1); err != nil {
		t.Fatalf("GoldCollect: %v", err)
	}
	if charRepo.chars[1].ArenaPoints != 7 {
		t.Fatalf("ArenaPoints must be untouched (gold!=arena), got %d", charRepo.chars[1].ArenaPoints)
	}
	if charRepo.chars[1].Gold != 1000-goldCollectCost {
		t.Fatalf("gold = %d, want %d", charRepo.chars[1].Gold, 1000-goldCollectCost)
	}
}

func TestSwapChip_RequiresThreeDistinctExcSlots(t *testing.T) {
	svc, _ := newCollectService(t, &domainchar.Character{ID: 1})
	ctx := context.Background()
	seed := defaultState()
	seed.ExcBag[1] = ChipSlot{ChipID: 3, ChipNum: 2}
	seed.ExcBag[2] = ChipSlot{ChipID: 5, ChipNum: 3}
	seed.ExcBag[3] = ChipSlot{ChipID: 7, ChipNum: 1}
	_ = svc.saveState(ctx, 1, seed)

	state, rewards, err := svc.SwapChip(ctx, 1)
	if err != nil {
		t.Fatalf("SwapChip: %v", err)
	}
	if state.ExcBag[1].ChipNum != 1 || state.ExcBag[2].ChipNum != 2 {
		t.Fatalf("expected 1 consumed from excBag 1..2, got %+v", state.ExcBag)
	}
	if _, ok := state.ExcBag[3]; ok {
		t.Fatalf("excBag[3] should be deleted after dropping to 0")
	}
	if len(rewards) != 1 || rewards[0].Num != 1 || bagTotal(state.ChipBag) != 1 {
		t.Fatalf("expected 1 drawn chip, rewards=%+v bag=%+v", rewards, state.ChipBag)
	}

	if _, _, err := svc.SwapChip(ctx, 1); !errors.Is(err, ErrInsufficientChips) {
		t.Fatalf("missing slot 3: want ErrInsufficientChips, got %v", err)
	}

	seed.ExcBag[3] = ChipSlot{ChipID: 3, ChipNum: 2}
	_ = svc.saveState(ctx, 1, seed)
	if _, _, err := svc.SwapChip(ctx, 1); !errors.Is(err, ErrInsufficientChips) {
		t.Fatalf("duplicate chipId across slots: want ErrInsufficientChips, got %v", err)
	}
}

func TestSwapChipTimes_ConsumesMinSetAcrossThreeDistinctSlots(t *testing.T) {
	svc, _ := newCollectService(t, &domainchar.Character{ID: 1})
	ctx := context.Background()
	seed := defaultState()
	seed.ExcBag[1] = ChipSlot{ChipID: 3, ChipNum: 4}
	seed.ExcBag[2] = ChipSlot{ChipID: 5, ChipNum: 2}
	seed.ExcBag[3] = ChipSlot{ChipID: 7, ChipNum: 3}
	_ = svc.saveState(ctx, 1, seed)

	state, rewards, err := svc.SwapChipTimes(ctx, 1)
	if err != nil {
		t.Fatalf("SwapChipTimes: %v", err)
	}
	if state.ExcBag[1].ChipNum != 2 || state.ExcBag[3].ChipNum != 1 {
		t.Fatalf("remainders mismatch: %+v", state.ExcBag)
	}
	if _, ok := state.ExcBag[2]; ok {
		t.Fatalf("excBag[2] should be drained")
	}
	total := 0
	for _, r := range rewards {
		total += r.Num
	}
	if total != 2 || bagTotal(state.ChipBag) != 2 {
		t.Fatalf("expected min=2 swaps, total=%d bag=%d", total, bagTotal(state.ChipBag))
	}
}

func TestSwapChip_EmptyExcBagFails(t *testing.T) {
	svc, _ := newCollectService(t, &domainchar.Character{ID: 1})
	if _, _, err := svc.SwapChip(context.Background(), 1); !errors.Is(err, ErrInsufficientChips) {
		t.Fatalf("empty exc bag: want ErrInsufficientChips, got %v", err)
	}
}

func TestDrawChip_RespectsWeightMap(t *testing.T) {
	svc, _ := newCollectService(t, &domainchar.Character{ID: 1})
	orig := map[int]int{}
	for k, v := range chipDrawWeights {
		orig[k] = v
	}
	t.Cleanup(func() {
		chipDrawWeights = orig
	})
	chipDrawWeights = map[int]int{4: 1}

	for i := 0; i < 200; i++ {
		id, ok := svc.drawChip()
		if !ok {
			t.Fatalf("drawChip not ok")
		}
		if id != 4 {
			t.Fatalf("weight map pins id=4, drew %d", id)
		}
	}
}

func TestDrawChip_SkipsUnloadedAndWeightedDistribution(t *testing.T) {
	svc, _ := newCollectService(t, &domainchar.Character{ID: 1})
	orig := map[int]int{}
	for k, v := range chipDrawWeights {
		orig[k] = v
	}
	t.Cleanup(func() {
		chipDrawWeights = orig
	})
	chipDrawWeights = map[int]int{1: 1, 2: 3, 99: 100}

	counts := map[int]int{}
	const n = 20000
	for i := 0; i < n; i++ {
		id, ok := svc.drawChip()
		if !ok {
			t.Fatalf("drawChip not ok")
		}
		if id == 99 {
			t.Fatalf("id 99 is not loaded and must be skipped")
		}
		counts[id]++
	}
	if counts[1]+counts[2] != n {
		t.Fatalf("only loaded ids 1,2 expected, got %+v", counts)
	}
	ratio := float64(counts[2]) / float64(counts[1])
	if ratio < 2.4 || ratio > 3.6 {
		t.Fatalf("weight 3:1 ratio off: id2/id1 = %.2f (counts %+v)", ratio, counts)
	}
}

func TestCollect_NoChipPoolFails(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	charRepo := &fakeCharRepo{chars: map[int64]*domainchar.Character{1: {ID: 1, Gold: 1000, RealSoulWater: 5}}}
	svc := NewService(newFakeRepo(), charRepo, mgr, zap.NewNop())
	svc.SetRandSource(rand.NewSource(1))
	ctx := context.Background()

	if _, err := svc.FreeCollect(ctx, 1); !errors.Is(err, ErrNoChipPool) {
		t.Fatalf("free no-pool: want ErrNoChipPool, got %v", err)
	}
	if _, err := svc.GoldCollect(ctx, 1); !errors.Is(err, ErrNoChipPool) {
		t.Fatalf("gold no-pool: want ErrNoChipPool, got %v", err)
	}
	if charRepo.chars[1].Gold != 1000 || charRepo.chars[1].RealSoulWater != 5 {
		t.Fatalf("no-pool must not deduct currencies, got gold=%d water=%d", charRepo.chars[1].Gold, charRepo.chars[1].RealSoulWater)
	}
}

func TestGoldCollectThree_BagFullDoesNotDeductGold(t *testing.T) {
	char := &domainchar.Character{ID: 1, Gold: 100000}
	svc, charRepo := newCollectService(t, char)
	ctx := context.Background()
	seed := defaultState()
	for pos := 1; pos <= maxChipBagSlots; pos++ {
		seed.ChipBag[pos] = ChipSlot{ChipID: 1000 + pos, ChipNum: 1}
	}
	_ = svc.saveState(ctx, 1, seed)

	if _, err := svc.GoldCollectThree(ctx, 1); !errors.Is(err, ErrChipBagFull) {
		t.Fatalf("want ErrChipBagFull on full bag, got %v", err)
	}
	if charRepo.chars[1].Gold != 100000 {
		t.Fatalf("gold should remain untouched on full bag, got %d", charRepo.chars[1].Gold)
	}
}
