// FIX_45: both fusion outcomes delete exactly the four sub wings, storage errors restore everything, and
// parallel calls cannot spend the same wings twice.
package wing

import (
	"context"
	"errors"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"

	"go.uber.org/zap"
)

type fusionRepo struct {
	mu sync.Mutex
	*wingTestItemRepo
	failDelete, failUpdate int64
}

func (r *fusionRepo) FindByID(ctx context.Context, id int64) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.wingTestItemRepo.FindByID(ctx, id)
}

func (r *fusionRepo) Create(ctx context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.wingTestItemRepo.Create(ctx, it)
}

func (r *fusionRepo) Update(ctx context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if it.ID == r.failUpdate {
		return errors.New("update failed")
	}
	return r.wingTestItemRepo.Update(ctx, it)
}

func (r *fusionRepo) Delete(ctx context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if id == r.failDelete {
		return errors.New("delete failed")
	}
	return r.wingTestItemRepo.Delete(ctx, id)
}

func newFusionWorld(t *testing.T, color, subs, roll int) (*Service, *fusionRepo) {
	t.Helper()
	repo := &fusionRepo{wingTestItemRepo: &wingTestItemRepo{nextID: 100, items: map[int64]*domainitem.Item{}}}
	for id := int64(1); id <= int64(subs+2); id++ {
		repo.items[id] = &domainitem.Item{ID: id, CharacterID: 30, TemplateID: 8001, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeBag, SlotIndex: int(id), ColorCode: color, StackCount: 1,
			Properties: map[string]interface{}{"mainProp1": 4, "mainPropNum1": 100, "q": 6, "quality": 6}}
	}
	data := loadWingTestGameData(t)
	items := appitem.NewService(repo, zap.NewNop())
	items.SetGameDataManager(data)
	chars := &wingTestCharRepo{chars: map[int64]*domainchar.Character{30: {ID: 30}}}
	svc := NewService(repo, chars, items, data, zap.NewNop())
	svc.rollPercent = func() int { return roll }
	return svc, repo
}

func assertSubsGone(t *testing.T, repo *fusionRepo, outcome *FusionOutcome, want int) {
	t.Helper()
	if len(outcome.Removed) != want || len(outcome.Restored) != 0 {
		t.Fatalf("removed %d restored %d, want %d/0", len(outcome.Removed), len(outcome.Restored), want)
	}
	for i, removed := range outcome.Removed {
		id := int64(i + 2)
		bag := domainitem.Item{SlotType: domainitem.SlotTypeBag, SlotIndex: int(id)}
		if removed.ID != id || removed.SID != bag.CalculateSID() || repo.items[id] != nil {
			t.Fatalf("sub %d: %+v still stored %v", id, removed, repo.items[id])
		}
	}
	if repo.items[1] == nil || repo.items[int64(want+2)] == nil || len(repo.items) != 2 {
		t.Fatalf("other wings touched, %d left", len(repo.items))
	}
}

func TestFix45_FusionSuccessPromotesWithFixedStats(t *testing.T) {
	for color := 0; color < 4; color++ {
		svc, repo := newFusionWorld(t, color, 4, 0)
		outcome, err := svc.WingJoin(context.Background(), 30, 1, []int64{2, 3, 4, 5})
		if err != nil || outcome.Response["f"] != true {
			t.Fatalf("outcome %v err %v", outcome.Response, err)
		}
		assertSubsGone(t, repo, outcome, 4)
		if repo.items[1].ColorCode != color+1 {
			t.Fatalf("colour %d, want %d", repo.items[1].ColorCode, color+1)
		}
		dto := svc.ClientDTO(repo.items[1])
		if dto["q"] != nil || dto["quality"] != nil {
			t.Fatalf("quality left on wing: %v %v", dto["q"], dto["quality"])
		}
		for key, base := range map[string]int{"mainPropNum1": 100, "mainPropNum2": 200, "propNum1": 50, "propNum2": 20} {
			low, high := domainitem.WingStatRange(base, color+1, 1)
			if value := wingPropInt(repo.items[1].Properties, key); value < low || value > high {
				t.Fatalf("%s = %d outside [%d,%d]", key, value, low, high)
			}
		}
	}
}

func TestFix45_FusionFailureStillConsumesSubs(t *testing.T) {
	svc, repo := newFusionWorld(t, 2, 4, 99)
	outcome, err := svc.WingJoin(context.Background(), 30, 1, []int64{2, 3, 4, 5})
	if err != nil || outcome.Response["f"] != false {
		t.Fatalf("outcome %v err %v", outcome.Response, err)
	}
	assertSubsGone(t, repo, outcome, 4)
	if repo.items[1].ColorCode != 2 || wingPropInt(repo.items[1].Properties, "mainPropNum1") != 100 {
		t.Fatal("main wing changed on failure")
	}
}

func TestFix45_SeniorFusionConsumesEverySub(t *testing.T) {
	for _, roll := range []int{0, 99} {
		svc, repo := newFusionWorld(t, 2, 6, roll)
		outcome, err := svc.WingSeniorJoin(context.Background(), 30, 1, []int64{2, 3, 4, 5, 6, 7})
		if err != nil || outcome.Response["f"] != (roll == 0) {
			t.Fatalf("roll %d: %v %v", roll, outcome.Response, err)
		}
		assertSubsGone(t, repo, outcome, 6)
	}
}

func TestFix45_StorageErrorRestoresWings(t *testing.T) {
	for name, set := range map[string]func(*fusionRepo){
		"delete": func(r *fusionRepo) { r.failDelete = 4 },
		"update": func(r *fusionRepo) { r.failUpdate = 1 },
	} {
		t.Run(name, func(t *testing.T) {
			svc, repo := newFusionWorld(t, 1, 4, 0)
			set(repo)
			outcome, err := svc.WingJoin(context.Background(), 30, 1, []int64{2, 3, 4, 5})
			if err == nil || outcome.Response["f"] != false {
				t.Fatalf("outcome %v err %v", outcome.Response, err)
			}
			if len(repo.items) != 6 || repo.items[1].ColorCode != 1 || len(outcome.Restored) != len(outcome.Removed) {
				t.Fatalf("%d wings left, colour %d, restored %d/%d", len(repo.items), repo.items[1].ColorCode, len(outcome.Restored), len(outcome.Removed))
			}
		})
	}
}

func TestFix45_InvalidSubsTouchNothing(t *testing.T) {
	for name, subs := range map[string][]int64{
		"three": {2, 3, 4}, "five": {2, 3, 4, 5, 6}, "duplicate": {2, 2, 3, 4}, "main": {1, 2, 3, 4}, "missing": {2, 3, 4, 99},
	} {
		svc, repo := newFusionWorld(t, 1, 4, 0)
		outcome, err := svc.WingJoin(context.Background(), 30, 1, subs)
		if !errors.Is(err, ErrWingFusionSubs) || len(outcome.Removed) != 0 || len(repo.items) != 6 {
			t.Fatalf("%s: err %v, %d wings left", name, err, len(repo.items))
		}
	}
}

func TestFix45_ParallelFusionSpendsSubsOnce(t *testing.T) {
	svc, repo := newFusionWorld(t, 0, 4, 0)
	var wg sync.WaitGroup
	wins := make(chan bool, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			outcome, _ := svc.WingJoin(context.Background(), 30, 1, []int64{2, 3, 4, 5})
			wins <- outcome.Response["f"] == true
		}()
	}
	wg.Wait()
	close(wins)
	count := 0
	for won := range wins {
		if won {
			count++
		}
	}
	if count != 1 || repo.items[1].ColorCode != 1 || len(repo.items) != 2 {
		t.Fatalf("%d wins, colour %d, %d wings left", count, repo.items[1].ColorCode, len(repo.items))
	}
}
