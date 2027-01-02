// FIX_118 Part A concurrency test: concurrent AddToBag, SetSlot, and UpgradeHeartItem must not lose hearts.
package monsterheart

import (
	"context"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type syncCharRepoFIX118 struct {
	*mhFakeCharRepo
	mu sync.Mutex
}

func (r *syncCharRepoFIX118) FindByID(ctx context.Context, id int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.mhFakeCharRepo.FindByID(ctx, id)
}

func (r *syncCharRepoFIX118) Update(ctx context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.mhFakeCharRepo.Update(ctx, c)
}

func TestFIX118_ConcurrentAddSetAndUpgrade(t *testing.T) {
	ctx := context.Background()
	repo := memrepo.NewFeatures()
	svc := NewService(repo, zap.NewNop())
	svc.SetCharacterRepository(&syncCharRepoFIX118{
		mhFakeCharRepo: &mhFakeCharRepo{
			char: &domainchar.Character{ID: 1, Name: "MH", Gold: 10000},
		},
	})

	var wg sync.WaitGroup
	const addWorkers = 20
	for i := 0; i < addWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.AddToBag(ctx, 1, 6, 1896, 1); err != nil {
				t.Errorf("AddToBag err = %v", err)
			}
		}()
	}
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(hole int) {
			defer wg.Done()
			_, _ = svc.SetSlot(ctx, 1, 1896, hole+1, 1)
		}(i)
	}
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = svc.UpgradeHeartItem(ctx, 1, false, 1896, 2, false, false)
		}()
	}
	wg.Wait()

	state, err := svc.Load(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	bagCount := state.BagItemCount(1896)
	slotCount := 0
	for h := 1; h <= HoleCount; h++ {
		if state.GetHoleItem(1, h) == 1896 {
			slotCount++
		}
	}
	if bagCount+slotCount == 0 || bagCount+slotCount > addWorkers {
		t.Fatalf("unexpected total hearts: bag=%d slots=%d", bagCount, slotCount)
	}
	if bagCount+slotCount < 14 {
		t.Fatalf("hearts lost under concurrency: bag=%d slots=%d (want >= 14 with at most 3x2 upgraded)", bagCount, slotCount)
	}
}
