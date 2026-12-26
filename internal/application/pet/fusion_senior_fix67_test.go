// FIX_67 service tests for senior pet fusion: pet limits, rates, pill cost, refusals, refunds and double submission.
package pet

import (
	"context"
	"errors"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	fix67Char = int64(100)
	fix67Main = int64(1)
)

type fix67Items struct {
	domainitem.Repository
	mu    sync.Mutex
	items map[int64]*domainitem.Item
}

func (r *fix67Items) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if it, ok := r.items[id]; ok {
		return it.Clone(), nil
	}
	return nil, pkgerrors.ErrItemNotFound
}

func (r *fix67Items) FindByCharacterAndSlotType(_ context.Context, _ int64, slotType domainitem.SlotType) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainitem.Item, 0, len(r.items))
	for _, it := range r.items {
		if it.SlotType == slotType {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}

func (r *fix67Items) Update(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[it.ID] = it.Clone()
	return nil
}

func (r *fix67Items) Create(ctx context.Context, it *domainitem.Item) error { return r.Update(ctx, it) }

func (r *fix67Items) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id)
	return nil
}

func (r *fix67Items) pills() int {
	total := 0
	for _, it := range r.items {
		total += it.StackCount
	}
	return total
}

type fix67Chars struct {
	character.Repository
	char *character.Character
}

func (r *fix67Chars) FindByID(context.Context, int64) (*character.Character, error) {
	return r.char.Clone(), nil
}

type fix67Pets struct {
	fix37PetRepo
	saveErr   error
	deleteErr error
}

func (r *fix67Pets) Save(ctx context.Context, p *domainpet.Pet) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	return r.fix37PetRepo.Save(ctx, p)
}

func (r *fix67Pets) Delete(ctx context.Context, id int64) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	return r.fix37PetRepo.Delete(ctx, id)
}

type fix67World struct {
	svc   *Service
	pets  *fix67Pets
	items *fix67Items
	chars *fix67Chars
	subs  []int64
}

func newFix67World(grow float64, subs, roll int, stacks ...int) *fix67World {
	w := &fix67World{
		pets:  &fix67Pets{fix37PetRepo: fix37PetRepo{pets: map[int64]*domainpet.Pet{fix67Main: newFix37Pet(fix67Main, fix67Char, 2246, grow)}}},
		items: &fix67Items{items: map[int64]*domainitem.Item{}},
		chars: &fix67Chars{char: &character.Character{ID: fix67Char}},
	}
	for i := 0; i < subs; i++ {
		id := fix67Main + int64(i) + 1
		w.pets.pets[id] = newFix37Pet(id, fix67Char, 2246, grow)
		w.subs = append(w.subs, id)
	}
	for i, count := range stacks {
		id := int64(500 + i)
		w.items.items[id] = &domainitem.Item{ID: id, CharacterID: fix67Char, TemplateID: seniorFusionItemID, ItemType: domainitem.ItemTypeMaterial,
			SlotType: domainitem.SlotTypeBag, SlotIndex: i, StackCount: count, IsBound: i%2 == 0}
	}
	itemSvc := appitem.NewService(w.items, zap.NewNop())
	itemSvc.SetCharacterRepository(w.chars)
	w.svc = NewService(w.pets, zap.NewNop())
	w.svc.SetItemRepository(w.items)
	w.svc.SetItemService(itemSvc)
	w.svc.SetCharacterRepository(w.chars)
	w.svc.SetFusionRollFunc(func(n int) int { return min(roll, n-1) })
	return w
}

func (w *fix67World) fuse(subs []int64) (*PetFusionResult, error) {
	return w.svc.FusePetsBatch(context.Background(), fix67Char, fix67Main, subs, true)
}

func (w *fix67World) assertUntouched(t *testing.T, name string, pets, pills int, grow float64) {
	t.Helper()
	if len(w.pets.pets) != pets || w.items.pills() != pills || w.pets.pets[fix67Main].GrowRate != grow {
		t.Fatalf("%s: pets=%d pills=%d grow=%.2f, want %d/%d/%.2f", name, len(w.pets.pets), w.items.pills(), w.pets.pets[fix67Main].GrowRate, pets, pills, grow)
	}
}

func TestFIX67_SeniorFusionLimitsRatesAndPills(t *testing.T) {
	const stock = 40
	tiers := []struct {
		color, limit, perPet, flat int
		grow                       float64
		rates                      []int
	}{
		{color: 2, limit: 10, flat: 1, grow: 1.5, rates: []int{50, 53, 58, 65, 74, 85, 100}},
		{color: 3, limit: 16, perPet: 2, grow: 1.9, rates: []int{30, 33, 36, 40, 44, 49, 54, 60, 66, 73, 81, 90, 100}},
	}
	for _, tier := range tiers {
		for n := 1; n <= tier.limit+1; n++ {
			if n < 4 || n > tier.limit {
				w := newFix67World(tier.grow, n, 0, stock)
				if _, err := w.fuse(w.subs); err == nil {
					t.Fatalf("color %d accepted %d material pets", tier.color, n)
				}
				w.assertUntouched(t, "pet limit", n+1, stock, tier.grow)
				continue
			}
			rate, cost := tier.rates[n-4], tier.flat+tier.perPet*n
			w := newFix67World(tier.grow, n, rate-1, 1, stock-1)
			res, err := w.fuse(w.subs)
			if err != nil || !res.Success || res.Rate != rate || len(res.DeletedSubPetIDs) != n || res.NewColor != tier.color+1 {
				t.Fatalf("color %d n=%d success: res=%+v err=%v", tier.color, n, res, err)
			}
			if got := domainpet.ColorByGrowRate(w.pets.pets[fix67Main].GrowRate); got != tier.color+1 || len(w.pets.pets) != 1 || w.items.pills() != stock-cost {
				t.Fatalf("color %d n=%d success: color=%d pets=%d pills=%d", tier.color, n, got, len(w.pets.pets), w.items.pills())
			}
			if rate == 100 {
				continue
			}
			w = newFix67World(tier.grow, n, rate, 1, stock-1)
			res, err = w.fuse(w.subs)
			if err != nil || res.Success || len(res.DeletedSubPetIDs) != n {
				t.Fatalf("color %d n=%d failure: res=%+v err=%v", tier.color, n, res, err)
			}
			w.assertUntouched(t, "failed roll keeps main", 1, stock-cost, tier.grow)
		}
	}
}

func TestFIX67_SeniorFusionRefusalsTakeNothing(t *testing.T) {
	cases := map[string]func(w *fix67World) []int64{
		"duplicate sub": func(w *fix67World) []int64 { return []int64{2, 3, 4, 4} },
		"main as sub":   func(w *fix67World) []int64 { return []int64{fix67Main, 2, 3, 4} },
		"other species": func(w *fix67World) []int64 { w.pets.pets[5].TemplateID = 2290; return w.subs },
		"other colour":  func(w *fix67World) []int64 { w.pets.pets[5].GrowRate = 1.5; return w.subs },
		"other owner":   func(w *fix67World) []int64 { w.pets.pets[5].CharacterID = 999; return w.subs },
		"wearing gear":  func(w *fix67World) []int64 { w.pets.pets[5].Property["equ1"] = 77; return w.subs },
		"in battle": func(w *fix67World) []int64 {
			w.pets.pets[5].SetClientState(int(domainpet.PetStateBattle))
			return w.subs
		},
		"following":      func(w *fix67World) []int64 { w.pets.pets[5].IsFollowing = true; return w.subs },
		"pet guard":      func(w *fix67World) []int64 { w.guard(5); return w.subs },
		"too few pills":  func(w *fix67World) []int64 { w.items.items[500].StackCount = 7; return w.subs },
		"white main pet": func(w *fix67World) []int64 { w.pets.pets[fix67Main].GrowRate = 1; return w.subs },
	}
	for name, arrange := range cases {
		w := newFix67World(1.9, 4, 0, 8)
		subs := arrange(w)
		pills, grow := w.items.pills(), w.pets.pets[fix67Main].GrowRate
		if _, err := w.fuse(subs); err == nil {
			t.Fatalf("%s: accepted", name)
		}
		w.assertUntouched(t, name, 5, pills, grow)
	}
}

func (w *fix67World) guard(petID int64) {
	state := normalizePetGuardState(nil)
	state.PetData["0"] = petID
	w.chars.char.PetGuardData = state.toStoredData()
}

func TestFIX67_SeniorFusionStorageErrorRefundsEverything(t *testing.T) {
	broken := errors.New("storage down")
	for name, arrange := range map[string]func(w *fix67World){
		"save main":  func(w *fix67World) { w.pets.saveErr = broken },
		"delete sub": func(w *fix67World) { w.pets.deleteErr = broken },
	} {
		w := newFix67World(1.9, 4, 0, 3, 10)
		arrange(w)
		if _, err := w.fuse(w.subs); !errors.Is(err, broken) {
			t.Fatalf("%s: err=%v", name, err)
		}
		w.assertUntouched(t, name, 5, 13, 1.9)
	}
}

func TestFIX67_SeniorFusionDoubleSubmitChargesOnce(t *testing.T) {
	w := newFix67World(1.9, 16, 0, 100)
	var wg sync.WaitGroup
	results := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := w.fuse(w.subs)
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	accepted := 0
	for err := range results {
		if err == nil {
			accepted++
		}
	}
	if accepted != 1 || len(w.pets.pets) != 1 || w.items.pills() != 68 {
		t.Fatalf("accepted=%d pets=%d pills=%d", accepted, len(w.pets.pets), w.items.pills())
	}
}

func TestFIX67_SeniorFusionBindsMainFromBoundSub(t *testing.T) {
	w := newFix67World(1.5, 10, 0, 1)
	w.pets.pets[7].SetBinded(true)
	res, err := w.fuse(w.subs)
	if err != nil || !res.BindChanged || !w.pets.pets[fix67Main].IsBound() {
		t.Fatalf("res=%+v err=%v", res, err)
	}
}
