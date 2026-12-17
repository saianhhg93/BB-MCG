// Unit tests for Secret Treasure Hunt: roll, buy dice daily cap, stop resolution, and auto-play.
package sth

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/persistence/postgres"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type sthCharRepo struct {
	c *domainchar.Character
}

func (r *sthCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) { return r.c, nil }
func (r *sthCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}

type sthFeatRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *sthFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *sthFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error { return nil }
func (r *sthFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *sthFeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.states[st.FeatureKey] = st
	return nil
}
func (r *sthFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *sthFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *sthFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *sthFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type sthRankRepo struct {
	score int
}

func (r *sthRankRepo) UpsertSTHRanking(_ context.Context, _ string, _ int64, _ string, scoreDelta, _ int) error {
	r.score += scoreDelta
	return nil
}
func (r *sthRankRepo) ListSTHScoreRanks(context.Context, string, int) ([]postgres.STHRankRow, error) {
	return []postgres.STHRankRow{{Rank: 1, CharacterID: 21, CharName: "TreasureHunter", Value: r.score}}, nil
}
func (r *sthRankRepo) ListSTHSpeedRanks(context.Context, string, int) ([]postgres.STHRankRow, error) {
	return []postgres.STHRankRow{}, nil
}

func TestSTHRollBuyAutoAndStop(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "TreasureHunter", 1, 0)
	c.ID, c.Gold = 21, 1000
	feat := &sthFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	ranks := &sthRankRepo{}
	svc := NewService(ranks, feat, &sthCharRepo{c: c}, nil, nil, zap.NewNop())
	svc.rngFn = func(int) int { return 4 }
	ctx := context.Background()

	step, errCode := svc.RollNormal(ctx, 21)
	if errCode != 0 || step != 5 {
		t.Fatalf("RollNormal failed: step=%d err=%d", step, errCode)
	}
	stopRes := svc.ResolveStop(ctx, 21)
	if stopRes.TrapType != 14 {
		t.Fatalf("grid 6 expected trap 14, got %+v", stopRes)
	}
	if _, errRel := svc.ReleaseTrapByGold(ctx, 21); errRel != 0 || c.Gold != 990 {
		t.Fatalf("ReleaseTrapByGold failed: err=%d gold=%d", errRel, c.Gold)
	}
	if _, szObj, buyErr := svc.BuyDice(ctx, 21, 1, 2); buyErr != 0 || szObj["all"] != 2 || c.Gold != 950 {
		t.Fatalf("BuyDice failed: err=%d gold=%d sz=%#v", buyErr, c.Gold, szObj)
	}
	if _, _, capErr := svc.BuyDice(ctx, 21, 1, 50); capErr != 31 {
		t.Fatalf("expected daily cap error 31, got %d", capErr)
	}
	if autoStep, started := svc.StartAutoPlay(ctx, 21, 2); !started || autoStep != 5 {
		t.Fatalf("StartAutoPlay failed: step=%d started=%v", autoStep, started)
	}
	if len(svc.ListScoreRank(ctx)) != 1 {
		t.Fatalf("expected 1 rank row")
	}
}
