package maze

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mazeTestCharRepo struct{ c *domainchar.Character }

func (r *mazeTestCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}
func (r *mazeTestCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}
func (r *mazeTestCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}

type mazeTestFeatRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *mazeTestFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *mazeTestFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *mazeTestFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *mazeTestFeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.states[st.FeatureKey] = st
	return nil
}
func (r *mazeTestFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *mazeTestFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *mazeTestFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *mazeTestFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func TestFIX66D4_MazeAnswerQuestionRequiresInMazeAndCorrectAnswer(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "MazeHero", 1, 0)
	c.ID, c.Level, c.MoneyBind = 88, 125, 1000
	feat := &mazeTestFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	svc := NewService(feat, &mazeTestCharRepo{c: c}, nil, nil, zap.NewNop())
	ctx := context.Background()

	if got := svc.AnswerQuestion(ctx, c.ID, 1, 1); got != nil || c.MoneyBind != 1000 {
		t.Fatalf("answer outside maze must fail: got=%v moneyBind=%d", got, c.MoneyBind)
	}
	if !svc.Enter(ctx, c.ID) {
		t.Fatalf("Enter maze failed")
	}
	st := svc.loadDayState(ctx, c.ID)
	st["questionPending"] = true
	st["questionAnswer"] = 2
	svc.saveState(ctx, c.ID, st)

	svc.AnswerQuestion(ctx, c.ID, 1, 1)
	if c.MoneyBind != 1000 {
		t.Fatalf("wrong answer must not grant silver: moneyBind=%d", c.MoneyBind)
	}
	if got := svc.AnswerQuestion(ctx, c.ID, 1, 2); got != nil {
		t.Fatalf("duplicate answer after pending cleared must return nil")
	}
}
