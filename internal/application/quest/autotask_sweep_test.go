// Unit tests for Auto Task queue, 2-phase gold complete, award claim, and Task Sweep lifecycle.
package quest

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
)

type atCharRepo struct {
	c *domainchar.Character
}

func (r *atCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) { return r.c, nil }
func (r *atCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *atCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *atCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *atCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *atCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}
func (r *atCharRepo) Delete(context.Context, int64) error                              { return nil }
func (r *atCharRepo) ExistsByName(context.Context, string) (bool, error)               { return false, nil }
func (r *atCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error { return nil }
func (r *atCharRepo) UpdateStats(context.Context, int64, int, int, int) error          { return nil }
func (r *atCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type atFeatRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *atFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *atFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *atFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *atFeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.states[st.FeatureKey] = st
	return nil
}
func (r *atFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *atFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *atFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *atFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func TestAutoTaskAndSweepFlow(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "AutoQuester", 1, 0)
	c.ID, c.Level, c.Gold, c.MoneyBind = 33, 125, 200, 1000000
	svc := NewAutoTaskSweepService(&atFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}, &atCharRepo{c: c}, nil)
	ctx := context.Background()

	_, _, started := svc.StartAutoTask(ctx, 33, 1)
	if !started || c.MoneyBind != 900000 {
		t.Fatalf("StartAutoTask failed: started=%v MoneyBind=%d", started, c.MoneyBind)
	}
	quote, _, _, okPrev := svc.CompleteByGold(ctx, 33, 1, true)
	if !okPrev || quote != AutoTaskGoldCompleteCost {
		t.Fatalf("CompleteByGold preview failed: quote=%d", quote)
	}
	if _, _, _, okBuy := svc.CompleteByGold(ctx, 33, 1, false); !okBuy || c.Gold != 190 {
		t.Fatalf("CompleteByGold buy failed: gold=%d", c.Gold)
	}
	if _, _, claimed := svc.GetAutoTaskAward(ctx, 33, 1); !claimed || c.Experience != 45000 {
		t.Fatalf("GetAutoTaskAward failed: claimed=%v exp=%d", claimed, c.Experience)
	}

	initStar := svc.InitSweepPanelForChar(ctx, 33, 2, 5, 3)
	if initStar["taskId"] != 105 || initStar["snum"] != 0 || initStar["smax"] != 5 {
		t.Fatalf("expected star taskId 105 snum=0 smax=5, got %#v", initStar)
	}
	sweepRes, _ := svc.StartSweep(ctx, 33, 105, false, 5, 2)
	if sweepRes["taskId"] != 105 {
		t.Fatalf("StartSweep failed: %#v", sweepRes)
	}
	finRes, _, okFin := svc.FinishSweep(ctx, 33, 105, true)
	if !okFin || finRes["flag"] != true || c.Gold != 182 {
		t.Fatalf("FinishSweep gold buyout failed: ok=%v gold=%d res=%#v", okFin, c.Gold, finRes)
	}
}
