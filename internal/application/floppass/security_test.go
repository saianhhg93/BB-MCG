// Exploit regression test for FlopPass Reborn unpaid guard.
package floppass

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"

	"github.com/google/uuid"
)

func TestReborn_RejectsWhenInsufficientGold(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "NoGoldFlop", 1, 1)
	c.ID = 8
	c.Gold = 500
	svc := NewService(nil, &fakeCharRepo{char: c}, nil, nil, nil)

	_, _, _, _, ok := svc.FlopCard(ctx, 8, 1)
	if !ok {
		t.Fatalf("FlopCard failed")
	}
	_, _, _, okDel := svc.DelBoss(ctx, 8)
	if !okDel {
		t.Fatalf("DelBoss failed")
	}

	c.Gold = 5
	_, st := svc.Reborn(ctx, 8)
	ci := asMap(st, "ci")
	if asInt(ci["db"], 0) != 1 {
		t.Fatalf("unpaid Reborn should not reset db counter, got ci=%#v", ci)
	}
	if c.Gold != 5 {
		t.Fatalf("gold mutated on unpaid Reborn: %d", c.Gold)
	}
}
