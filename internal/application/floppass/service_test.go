// Unit tests for Flop Pass application service (6 RPCs).
package floppass

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"

	"github.com/google/uuid"
)

type fakeCharRepo struct {
	char *domainchar.Character
}

func (f *fakeCharRepo) FindByID(_ context.Context, _ int64) (*domainchar.Character, error) {
	return f.char, nil
}

func (f *fakeCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	f.char = c
	return nil
}

func TestFlopPassFlow(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "FlopHero", 1, 1)
	c.ID = 7
	c.Gold = 500
	svc := NewService(nil, &fakeCharRepo{char: c}, nil, nil, nil)

	conf := svc.GetConf(ctx, 7)
	if conf["conf"] == nil || conf["ci"] == nil {
		t.Fatalf("expected conf and ci, got %v", conf)
	}
	_, _, _, okDelStage1 := svc.DelBoss(ctx, 7)
	if okDelStage1 {
		t.Fatalf("stage 1 should not allow deleting boss")
	}
	_, st, pos, _, ok := svc.FlopCard(ctx, 7, 1)
	if !ok || st == nil || pos != 1 || c.Gold != 490 {
		t.Fatalf("unexpected flopCard result: ok=%v pos=%d gold=%d", ok, pos, c.Gold)
	}
	_, dbCount, _, okDelStage2 := svc.DelBoss(ctx, 7)
	if !okDelStage2 || dbCount != 1 {
		t.Fatalf("expected stage 2 delBoss ok=true dbCount=1, got %v %d", okDelStage2, dbCount)
	}
	_, rebornSt := svc.Reborn(ctx, 7)
	if rebornSt == nil {
		t.Fatalf("expected reborn state")
	}
	_, freshSt := svc.FreshMilestoneItems(ctx, 7)
	if freshSt == nil {
		t.Fatalf("expected refreshed milestone items state")
	}
}
