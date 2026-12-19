// FIX_32 tests verifying Evolution Book NLTN feeding, Gold VIP activation, clamping, and guards.
package pet

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type hbFix32CharRepo struct {
	domainchar.Repository
	mu   sync.Mutex
	char *domainchar.Character
}

func (r *hbFix32CharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *hbFix32CharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.char, nil
}
func (r *hbFix32CharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *hbFix32CharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *hbFix32CharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *hbFix32CharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.char = c
	return nil
}
func (r *hbFix32CharRepo) Delete(context.Context, int64) error { return nil }
func (r *hbFix32CharRepo) CountByAccountID(context.Context, uuid.UUID) (int, error) {
	return 0, nil
}

type hbFix32FeatureRepo struct {
	domainfeature.Repository
	mu     sync.Mutex
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *hbFix32FeatureRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainfeature.CharacterFeatureState, 0, len(r.states))
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *hbFix32FeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.states == nil {
		r.states = map[string]*domainfeature.CharacterFeatureState{}
	}
	cp := map[string]interface{}{}
	for k, v := range st.State {
		cp[k] = v
	}
	r.states[st.FeatureKey] = &domainfeature.CharacterFeatureState{
		CharacterID: st.CharacterID,
		FeatureKey:  st.FeatureKey,
		State:       cp,
	}
	return nil
}
func (r *hbFix32FeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *hbFix32FeatureRepo) UpsertCharacterProgression(context.Context, *domainfeature.CharacterProgression) error {
	return nil
}
func (r *hbFix32FeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *hbFix32FeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *hbFix32FeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *hbFix32FeatureRepo) UpsertActiveMount(context.Context, *domainfeature.ActiveMount) error {
	return nil
}
func (r *hbFix32FeatureRepo) GetAwakenLevelBonuses(context.Context, int) (int, int, int, error) {
	return 0, 0, 0, nil
}
func (r *hbFix32FeatureRepo) GetSoulLevelBonuses(context.Context, int) (int, int, int, int, error) {
	return 0, 0, 0, 0, nil
}
func (r *hbFix32FeatureRepo) GetMountTemplate(context.Context, int) (int, int, int, int, int, error) {
	return 0, 0, 0, 0, 0, nil
}

func newHandbookTestService(char *domainchar.Character) (*Service, *hbFix32FeatureRepo) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	b1, _ := json.Marshal(models.CreatureHandbookTemplate{ID: 67, ActiveNum1: 1500})
	b2, _ := json.Marshal(models.CreatureHandbookTemplate{ID: 68, ActiveNum1: 100})
	_ = mgr.GetCache().LoadTable(models.TableCreatureHandbook, []json.RawMessage{b1, b2})
	feat := &hbFix32FeatureRepo{}
	svc := NewService(nil, zap.NewNop())
	svc.SetCharacterRepository(&hbFix32CharRepo{char: char})
	svc.SetStatFeatureRepository(feat)
	svc.SetGameDataManager(mgr)
	return svc, feat
}

func TestFIX32_EvolutionBookNLTNAndGold(t *testing.T) {
	ctx := context.Background()
	char := domainchar.NewCharacter(uuid.New(), "BookTester", 1, 0)
	char.ID = 10
	char.NpPoint = 1600
	char.Gold = 1000
	svc, _ := newHandbookTestService(char)

	r1, err := svc.ActivateHandbookPet(ctx, 10, 67, 500)
	if err != nil || r1.ActivedNum != 500 || r1.Actived || r1.Balance != 1100 {
		t.Fatalf("partial NLTN feed mismatch: res=%+v err=%v", r1, err)
	}

	r2, err := svc.ActivateHandbookPet(ctx, 10, 67, 2000)
	if err != nil || r2.ActivedNum != 1500 || !r2.Actived || r2.Spent != 1000 || r2.Balance != 100 {
		t.Fatalf("clamped full unlock mismatch: res=%+v err=%v", r2, err)
	}

	if _, err := svc.ActivateHandbookPet(ctx, 10, 67, 10); !errors.Is(err, ErrHandbookAlreadyActivated) {
		t.Fatalf("expected ErrHandbookAlreadyActivated, got %v", err)
	}

	char.NpPoint = 50
	if _, err := svc.ActivateHandbookPet(ctx, 10, 68, 200); !errors.Is(err, ErrHandbookInsufficientNLTN) {
		t.Fatalf("expected ErrHandbookInsufficientNLTN, got %v", err)
	}

	if _, err := svc.ActivateHandbookPetByGold(ctx, 10, 68, "gold"); !errors.Is(err, ErrHandbookVIPRequired) {
		t.Fatalf("expected ErrHandbookVIPRequired for non-VIP, got %v", err)
	}

	char.VIPType = 1
	char.PMExp = 1000
	exp := time.Now().Add(24 * time.Hour)
	char.VIPExpiresAt = &exp
	rg, err := svc.ActivateHandbookPetByGold(ctx, 10, 68, "gold")
	if err != nil || !rg.Actived || rg.Spent != 20 || rg.Balance != 980 {
		t.Fatalf("VIP gold activation mismatch: res=%+v err=%v", rg, err)
	}
}
