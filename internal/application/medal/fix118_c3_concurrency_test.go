// FIX_118 Track C3 tests for per-character concurrency safety and AddMedalToBag template validation.
package medal

import (
	"context"
	"encoding/json"
	"errors"
	"runtime"
	"sync"
	"testing"

	domainfeature "mcgame-server/internal/domain/statfeature"

	"go.uber.org/zap"
)

type lockedFakeFeatureRepo struct {
	mu     sync.Mutex
	states map[int64]map[string][]byte
}

func newLockedFakeRepo() *lockedFakeFeatureRepo {
	return &lockedFakeFeatureRepo{states: map[int64]map[string][]byte{}}
}

func (r *lockedFakeFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.Lock()
	rawByKey := r.states[charID]
	copies := make([]*domainfeature.CharacterFeatureState, 0, len(rawByKey))
	for k, b := range rawByKey {
		var m map[string]interface{}
		_ = json.Unmarshal(b, &m)
		copies = append(copies, &domainfeature.CharacterFeatureState{
			CharacterID: charID,
			FeatureKey:  k,
			State:       m,
		})
	}
	r.mu.Unlock()
	runtime.Gosched()
	return copies, nil
}

func (r *lockedFakeFeatureRepo) UpsertCharacterFeatureState(_ context.Context, state *domainfeature.CharacterFeatureState) error {
	runtime.Gosched()
	b, err := json.Marshal(state.State)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.states[state.CharacterID] == nil {
		r.states[state.CharacterID] = map[string][]byte{}
	}
	r.states[state.CharacterID][state.FeatureKey] = b
	return nil
}

func (r *lockedFakeFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *lockedFakeFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *lockedFakeFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *lockedFakeFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *lockedFakeFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func TestFix118C3_Red_ConcurrentAddMoveBreakRaceAndTotals(t *testing.T) {
	mgr := loadRealMedalManager(t)
	repo := newLockedFakeRepo()
	svc := NewService(repo, mgr, zap.NewNop())
	svc.SetCharacterReader(stubCharReader{level: 150})
	ctx := context.Background()

	seed := defaultState()
	seed.Bag[1] = BagEntry{I: 1, T: 155, N: 10}
	seed.Bag[2] = BagEntry{I: 2, T: 1, N: 40}
	if err := svc.saveState(ctx, 1, seed); err != nil {
		t.Fatalf("seed save: %v", err)
	}

	const addWorkers = 4
	const addEach = 10
	const breakWorkers = 2
	const breakEach = 10

	var wg sync.WaitGroup
	for w := 0; w < addWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < addEach; i++ {
				if _, _, err := svc.AddMedalToBag(ctx, 1, 155, 1); err != nil {
					t.Errorf("AddMedalToBag: %v", err)
				}
			}
		}()
	}

	for w := 0; w < 2; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 15; i++ {
				_, _ = svc.MoveMedal(ctx, 1, 1, 1001)
				_, _ = svc.MoveMedal(ctx, 1, 1001, 1)
			}
		}()
	}

	for w := 0; w < breakWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < breakEach; i++ {
				if _, err := svc.BreakMedal(ctx, 1, 2, 1, 1); err != nil {
					t.Errorf("BreakMedal: %v", err)
				}
			}
		}()
	}

	wg.Wait()

	st, err := svc.loadState(ctx, 1)
	if err != nil {
		t.Fatalf("loadState: %v", err)
	}
	count155 := 0
	count1 := 0
	for _, e := range st.Bag {
		if e.T == 155 {
			count155 += e.N
		}
		if e.T == 1 {
			count1 += e.N
		}
	}
	want155 := 10 + addWorkers*addEach
	want1 := 40 - breakWorkers*breakEach
	wantExp := breakWorkers * breakEach * int(mgr.GetMedal(1).Exp)

	if count155 != want155 {
		t.Fatalf("concurrent total tid=155: got %d, want %d", count155, want155)
	}
	if count1 != want1 {
		t.Fatalf("concurrent total tid=1: got %d, want %d", count1, want1)
	}
	if st.Exp != wantExp {
		t.Fatalf("concurrent medalExp: got %d, want %d", st.Exp, wantExp)
	}
}

func TestFix118C3_Red_AddMedalToBagRejectsInvalidEngravePlaceholder(t *testing.T) {
	mgr := loadRealMedalManager(t)
	svc := NewService(newFakeRepo(), mgr, zap.NewNop())
	ctx := context.Background()

	for _, badID := range []int{999999, 176, 255, 256, 295, 296, 305, 482, 541, 564, 573} {
		if _, _, err := svc.AddMedalToBag(ctx, 1, badID, 1); !errors.Is(err, ErrUnknownMedal) {
			t.Fatalf("AddMedalToBag(%d): want ErrUnknownMedal, got %v", badID, err)
		}
	}

	for _, okID := range []int{56, 122, 339, 155, 317} {
		if _, _, err := svc.AddMedalToBag(ctx, 1, okID, 1); err != nil {
			t.Fatalf("AddMedalToBag(%d) valid equippable medal failed: %v", okID, err)
		}
	}
}
