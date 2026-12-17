// Unit tests for Phase 6C Lotto/LuckDraw/Dialkey draw flows.
package lotto

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
)

type fakePhase6CGD struct{}

func (f *fakePhase6CGD) PlansByType(t int) []*models.PlanTemplate {
	return []*models.PlanTemplate{
		{ID: int64(1000 + t), T: float64(t), Ti: 29, Ii: 4724, N: 1, Q: 3, B: 1, P: 20, R: 100},
	}
}

type fakePhase6CCharRepo struct {
	c *domainchar.Character
}

func (f *fakePhase6CCharRepo) FindByID(_ context.Context, _ int64) (*domainchar.Character, error) {
	return f.c, nil
}

func (f *fakePhase6CCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	f.c = c
	return nil
}

func TestPhase6CDrawsAndDialKey(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	c := domainchar.NewCharacter(uuid.New(), "Lucky", 1, 1)
	c.ID = 21
	c.Gold = 500
	svc := NewService(repo, nil)
	svc.SetGameData(&fakePhase6CGD{})
	svc.SetCharRepository(&fakePhase6CCharRepo{c: c})

	res, _, bag := svc.FLotteryDraw(ctx, 21)
	if res == nil || len(bag) != 1 || c.Gold != 480 {
		t.Fatalf("unexpected fLotteryDraw: res=%v gold=%d", res, c.Gold)
	}
	res2, _, bag2 := svc.LuckDraw(ctx, 21, 1, 1)
	if res2 == nil || len(bag2) != 1 || c.Gold != 455 {
		t.Fatalf("unexpected luckDraw: res=%v gold=%d", res2, c.Gold)
	}
	dial := svc.GetDialKey(ctx, 21)
	if dial["type"] != 1 || dial["ln"] != 1 {
		t.Fatalf("unexpected dialKey: %v", dial)
	}
}
