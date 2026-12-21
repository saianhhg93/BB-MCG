// FIX_39 unit tests for MonsterHeart 1-1 key/slot consumption, refund on remove, and concurrency safety.
package monsterheart

import (
	"context"
	"sync"
	"testing"

	domainfeature "mcgame-server/internal/domain/statfeature"

	"go.uber.org/zap"
)

type fix39MHRepo struct {
	domainfeature.Repository
	mu   sync.Mutex
	rows map[int64]*domainfeature.CharacterFeatureState
}

func newFix39MHRepo() *fix39MHRepo {
	return &fix39MHRepo{rows: make(map[int64]*domainfeature.CharacterFeatureState)}
}

func (r *fix39MHRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if st, ok := r.rows[charID]; ok {
		return []*domainfeature.CharacterFeatureState{st}, nil
	}
	return nil, nil
}
func (r *fix39MHRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows[st.CharacterID] = st
	return nil
}

func TestFix39_MonsterHeart_OneKeyPerHoleAndRefund(t *testing.T) {
	repo := newFix39MHRepo()
	svc := NewService(repo, zap.NewNop())
	ctx := context.Background()

	if _, err := svc.AddToBag(ctx, 1, 1, 1001, 1); err != nil {
		t.Fatalf("AddToBag failed: %v", err)
	}

	st, err := svc.SetSlot(ctx, 1, 1001, 1, 1)
	if err != nil {
		t.Fatalf("SetSlot hole 1 failed: %v", err)
	}
	if st.GetHoleItem(1, 1) != 1001 {
		t.Fatalf("hole 1 = %d, want 1001", st.GetHoleItem(1, 1))
	}
	if st.BagItemCount(1001) != 0 {
		t.Fatalf("bag count after 1st set = %d, want 0", st.BagItemCount(1001))
	}

	if _, err := svc.SetSlot(ctx, 1, 1001, 2, 1); err != ErrItemNotInBag {
		t.Fatalf("2nd SetSlot with same 1 key = %v, want ErrItemNotInBag", err)
	}

	st, err = svc.RemoveSlot(ctx, 1, 1, 1)
	if err != nil {
		t.Fatalf("RemoveSlot hole 1 failed: %v", err)
	}
	if st.BagItemCount(1001) != 1 {
		t.Fatalf("bag count after remove = %d, want 1", st.BagItemCount(1001))
	}

	st, err = svc.SetSlot(ctx, 1, 1001, 2, 1)
	if err != nil {
		t.Fatalf("SetSlot hole 2 after remove failed: %v", err)
	}
	if st.GetHoleItem(1, 2) != 1001 || st.BagItemCount(1001) != 0 {
		t.Fatalf("unexpected state after re-slot: hole2=%d bag=%d", st.GetHoleItem(1, 2), st.BagItemCount(1001))
	}
}

func TestFix39_MonsterHeart_TenKeysFillTenHoles_AndRaceSafe(t *testing.T) {
	repo := newFix39MHRepo()
	svc := NewService(repo, zap.NewNop())
	ctx := context.Background()

	if _, err := svc.AddToBag(ctx, 2, 1, 2001, 10); err != nil {
		t.Fatalf("AddToBag 10 failed: %v", err)
	}
	placed := 0
	for box := 1; box <= 2; box++ {
		for hole := 1; hole <= 7 && placed < 10; hole++ {
			if _, err := svc.SetSlot(ctx, 2, 2001, hole, box); err != nil {
				t.Fatalf("SetSlot box=%d hole=%d failed: %v", box, hole, err)
			}
			placed++
		}
	}
	if _, err := svc.SetSlot(ctx, 2, 2001, 4, 2); err != ErrItemNotInBag {
		t.Fatalf("11th SetSlot = %v, want ErrItemNotInBag", err)
	}

	if _, err := svc.AddToBag(ctx, 3, 1, 3001, 1); err != nil {
		t.Fatalf("AddToBag race char failed: %v", err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	okCount := 0
	for hole := 1; hole <= 5; hole++ {
		h := hole
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.SetSlot(ctx, 3, 3001, h, 1); err == nil {
				mu.Lock()
				okCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if okCount != 1 {
		t.Fatalf("concurrent 1-key SetSlot succeeded %d times, want exactly 1", okCount)
	}
}
