// Stage 5 E2E, relogin persistence, and mock-clock daily/weekly/monthly reset integration tests.
package phase6events

import (
	"context"
	"sync"
	"testing"
	"time"

	appflop "mcgame-server/internal/application/floppass"
	appmini "mcgame-server/internal/application/minigame"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
)

type sharedFeatureRepo struct {
	mu     sync.RWMutex
	states map[int64]map[string]*domainfeature.CharacterFeatureState
}

func newSharedFeatureRepo() *sharedFeatureRepo {
	return &sharedFeatureRepo{
		states: map[int64]map[string]*domainfeature.CharacterFeatureState{},
	}
}

func (r *sharedFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *sharedFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *sharedFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m := r.states[charID]
	out := make([]*domainfeature.CharacterFeatureState, 0, len(m))
	for _, st := range m {
		out = append(out, st)
	}
	return out, nil
}
func (r *sharedFeatureRepo) UpsertCharacterFeatureState(_ context.Context, state *domainfeature.CharacterFeatureState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.states[state.CharacterID] == nil {
		r.states[state.CharacterID] = map[string]*domainfeature.CharacterFeatureState{}
	}
	r.states[state.CharacterID][state.FeatureKey] = state
	return nil
}
func (r *sharedFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *sharedFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *sharedFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *sharedFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}
func (r *sharedFeatureRepo) RecordPPVEScore(context.Context, int64, int) error { return nil }
func (r *sharedFeatureRepo) GetPPVERanking(context.Context, int64, int) (*domainfeature.PPVERankResult, error) {
	return nil, nil
}
func (r *sharedFeatureRepo) ListPetsByCharacter(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}

func (f *fakeCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error { return nil }

func TestReloginPersistenceMockClockResetsAndE2EChain(t *testing.T) {
	ctx := context.Background()
	fRepo := newSharedFeatureRepo()
	c := domainchar.NewCharacter(uuid.New(), "E2EHero", 1, 1)
	c.ID = 777
	c.Gold = 10000
	c.MoneyBind = 5000
	_ = c.AddCurrency(domainchar.CurrencyRebatePoint, 500)
	cRepo := &fakeCharRepo{char: c}

	now := time.Date(2026, 12, 31, 23, 59, 0, 0, gametime.ICT)
	nowFn := func() time.Time { return now }

	ev1 := NewService(fRepo, cRepo, nil, &fakeGD{}, nil, nil)
	ev1.SetNowFunc(nowFn)
	fp1 := appflop.NewService(fRepo, cRepo, nil, nil, nil)
	mg1 := appmini.NewService(fRepo, cRepo, nil, nil, nil, nil)
	mg1.SetNowFunc(nowFn)

	if _, ok := ev1.GetLoginAward(ctx, 777); !ok {
		t.Fatalf("expected initial GetLoginAward=true")
	}
	if _, ok := ev1.GetLoginAward(ctx, 777); ok {
		t.Fatalf("expected duplicate same-day GetLoginAward=false")
	}
	if _, ok := ev1.TakeFeastGift(ctx, 777); !ok {
		t.Fatalf("expected initial TakeFeastGift=true")
	}
	if _, code := ev1.GainMonthlyWelfare(ctx, 777); code != 0 {
		t.Fatalf("expected GainMonthlyWelfare code 0, got %d", code)
	}
	if _, codeAgain := ev1.GainMonthlyWelfare(ctx, 777); codeAgain == 0 {
		t.Fatalf("expected duplicate GainMonthlyWelfare non-zero code")
	}
	_ = mg1.MinusDuiduipengGame(ctx, 777, 0)
	_, _, _, _, flopOK := fp1.FlopCard(ctx, 777, 2)
	if !flopOK {
		t.Fatalf("expected FlopCard step ok")
	}

	ev2 := NewService(fRepo, cRepo, nil, &fakeGD{}, nil, nil)
	ev2.SetNowFunc(nowFn)
	mg2 := appmini.NewService(fRepo, cRepo, nil, nil, nil, nil)
	mg2.SetNowFunc(nowFn)
	if _, ok := ev2.GetLoginAward(ctx, 777); ok {
		t.Fatalf("relogin same day must preserve claimed login award state")
	}
	if info := mg2.GetDuiduipengGameInfo(ctx, 777); info["times"] != 9 {
		t.Fatalf("relogin same day must preserve duiduipeng times=9, got %v", info["times"])
	}

	now = time.Date(2027, 1, 1, 0, 1, 0, 0, gametime.ICT)
	if _, ok := ev2.GetLoginAward(ctx, 777); !ok {
		t.Fatalf("expected GetLoginAward reset after midnight 00:00")
	}
	if _, ok := ev2.TakeFeastGift(ctx, 777); !ok {
		t.Fatalf("expected TakeFeastGift reset after midnight 00:00")
	}
	if _, code := ev2.GainMonthlyWelfare(ctx, 777); code != 0 {
		t.Fatalf("expected GainMonthlyWelfare reset on new month 2027-01, got %d", code)
	}
	if info := mg2.GetDuiduipengGameInfo(ctx, 777); info["times"] != 10 {
		t.Fatalf("expected duiduipeng times reset to 10 after midnight, got %v", info["times"])
	}

	_, mp := ev2.BuyManagePlan(ctx, 777, "diamond", 1)
	if mp["isBuy"] != true {
		t.Fatalf("E2E BuyManagePlan failed: %v", mp)
	}
	_, mpClaim := ev2.TakeManagePlanAward(ctx, 777, "diamond", 1)
	if mpClaim["take1"] != true {
		t.Fatalf("E2E TakeManagePlanAward failed: %v", mpClaim)
	}
	if c.Gold >= 10000 || c.MoneyBind <= 5000 || c.Experience <= 0 {
		t.Fatalf("unexpected E2E currency/exp state: gold=%d moneyBind=%d exp=%d", c.Gold, c.MoneyBind, c.Experience)
	}
}
