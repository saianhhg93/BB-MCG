// Rollback and concurrency regression tests for Trade service.
package trade

import (
	"context"
	"errors"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"

	"go.uber.org/zap"
)

type failingUpdateTradeCharRepo struct {
	*tradeCharacterRepo
	failCharID int64
}

func (r *failingUpdateTradeCharRepo) Update(ctx context.Context, char *domainchar.Character) error {
	if char != nil && char.ID == r.failCharID {
		return errors.New("simulated charRepo update failure")
	}
	return r.tradeCharacterRepo.Update(ctx, char)
}

func TestExecuteTrade_RollbackOnTargetUpdateFailure(t *testing.T) {
	ctx := context.Background()
	baseChars := newTradeCharacterRepo(
		&domainchar.Character{ID: 1, Name: "alice", Money: 1000, BagSlotNum: 1},
		&domainchar.Character{ID: 2, Name: "bob", Money: 500, BagSlotNum: 1},
	)
	charRepo := &failingUpdateTradeCharRepo{tradeCharacterRepo: baseChars, failCharID: 2}

	item1 := domainitem.NewItem(1, 2001, domainitem.ItemTypeMaterial, domainitem.SlotTypeBag, 0)
	item1.ID = 10
	itemRepo := newTradeItemRepo(item1)

	svc := NewService(charRepo, itemRepo, nil, zap.NewNop())
	if _, err := svc.StartTrade(ctx, 1, 2); err != nil {
		t.Fatalf("StartTrade: %v", err)
	}
	if _, err := svc.LockTrade(ctx, 1, &LockInput{Money: 200, ItemIDs: map[int]int64{1: 10}}); err != nil {
		t.Fatalf("LockTrade(1): %v", err)
	}
	if _, err := svc.LockTrade(ctx, 2, &LockInput{Money: 100}); err != nil {
		t.Fatalf("LockTrade(2): %v", err)
	}
	if _, err := svc.ConfirmTrade(ctx, 1); err != nil {
		t.Fatalf("ConfirmTrade(1): %v", err)
	}
	res, err := svc.ConfirmTrade(ctx, 2)
	if err != nil {
		t.Fatalf("ConfirmTrade(2) err = %v", err)
	}
	if !res.Failed {
		t.Fatalf("expected Failed=true when target charRepo.Update fails")
	}

	alice, _ := baseChars.FindByID(ctx, 1)
	bob, _ := baseChars.FindByID(ctx, 2)
	if alice.Money != 1000 || bob.Money != 500 {
		t.Fatalf("currency not rolled back: alice=%d bob=%d", alice.Money, bob.Money)
	}
	aliceItems := 0
	bobItems := 0
	for _, it := range itemRepo.items {
		if it.CharacterID == 1 {
			aliceItems++
		} else if it.CharacterID == 2 {
			bobItems++
		}
	}
	if aliceItems != 1 || bobItems != 0 {
		t.Fatalf("items not rolled back: alice=%d bob=%d", aliceItems, bobItems)
	}
}
