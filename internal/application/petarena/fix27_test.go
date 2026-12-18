// FIX_27 regression tests verifying PetArena BuyExtraFight, ClearCooldown gold deductions, and ClaimSeasonReward payouts.
package petarena

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpetarena "mcgame-server/internal/domain/petarena"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix27CharRepo struct {
	c *domainchar.Character
}

func (r *fix27CharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}
func (r *fix27CharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}

type fix27ArenaRepo struct {
	stubPetArenaRepo
	ranking *domainpetarena.ArenaRanking
	reward  *domainpetarena.ArenaReward
}

func (r *fix27ArenaRepo) GetOrCreateRanking(_ context.Context, charID int64, season int) (*domainpetarena.ArenaRanking, error) {
	if r.ranking == nil {
		r.ranking = domainpetarena.NewArenaRanking(charID, season)
	}
	return r.ranking, nil
}
func (r *fix27ArenaRepo) SaveRanking(_ context.Context, ranking *domainpetarena.ArenaRanking) error {
	r.ranking = ranking
	return nil
}
func (r *fix27ArenaRepo) GetEntry(_ context.Context, charID int64, season int) (*domainpetarena.Entry, error) {
	e, _ := r.stubPetArenaRepo.GetEntry(context.Background(), charID, season)
	if e == nil {
		return nil, pkgerrors.ErrNotFound
	}
	return e, nil
}
func (r *fix27ArenaRepo) GetReward(_ context.Context, _ int64, _ int) (*domainpetarena.ArenaReward, error) {
	if r.reward == nil {
		return nil, pkgerrors.ErrNotFound
	}
	return r.reward, nil
}
func (r *fix27ArenaRepo) SaveReward(_ context.Context, reward *domainpetarena.ArenaReward) error {
	r.reward = reward
	return nil
}

func TestPetArenaEconomyFixes(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "PetMaster", 1, 0)
	c.ID = 71
	c.Gold = 500
	repo := &fix27ArenaRepo{
		reward: &domainpetarena.ArenaReward{CharacterID: 71, Season: 1, Rank: 1, Rating: 1500},
	}
	svc := NewService(repo, &stubPetRepo{}, zap.NewNop())
	svc.SetCharacterRepository(&fix27CharRepo{c: c})
	svc.config.Season = 2

	char, newMax, cost, err := svc.BuyExtraFight(ctx, 71)
	if err != nil || newMax != 21 || cost != 5 || char.Gold != 495 {
		t.Fatalf("BuyExtraFight mismatch: max=%d cost=%d gold=%d err=%v", newMax, cost, c.Gold, err)
	}

	char2, err := svc.ClearCooldown(ctx, 71)
	if err != nil || char2.Gold != 395 {
		t.Fatalf("ClearCooldown mismatch: gold=%d err=%v", c.Gold, err)
	}

	c.Gold = 50
	if _, err := svc.ClearCooldown(ctx, 71); err == nil || c.Gold != 50 {
		t.Fatalf("ClearCooldown with 50g must fail without deducting gold")
	}

	beforeExp := c.Experience
	char3, rew, err := svc.ClaimSeasonReward(ctx, 71)
	if err != nil || char3 == nil || char3.Gold <= 50 || char3.Experience <= beforeExp || rew["gold"] == nil {
		t.Fatalf("ClaimSeasonReward must credit Gold+EXP: gold=%d exp=%d rew=%#v err=%v", c.Gold, c.Experience, rew, err)
	}
}
