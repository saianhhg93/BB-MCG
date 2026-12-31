// Guarded gear cannot be put into a trade, nor leave through one that was locked before the guard.
package trade

import (
	"context"
	"errors"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func TestGuardedGearStaysOutOfTrades(t *testing.T) {
	ctx := context.Background()
	gear := &domainitem.Item{ID: 10, CharacterID: 1, TemplateID: 1001, ItemType: domainitem.ItemTypeEquipment, StackCount: 1, Properties: map[string]interface{}{"flag": `{"isLock":1}`}}
	chars := newTradeCharacterRepo(&domainchar.Character{ID: 1, BagSlotNum: 1}, &domainchar.Character{ID: 2, BagSlotNum: 1})
	svc := NewService(chars, newTradeItemRepo(gear), &tradePetRepo{}, zap.NewNop())
	if _, err := svc.StartTrade(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.LockTrade(ctx, 1, &LockInput{ItemIDs: map[int]int64{1: 10}}); !errors.Is(err, pkgerrors.ErrItemGuarded) {
		t.Fatalf("lock: %v", err)
	}
	if _, err := svc.resolveTradeItems(ctx, 1, map[int]*offeredItem{1: {Slot: 1, ItemID: 10}}); !errors.Is(err, pkgerrors.ErrItemGuarded) {
		t.Fatalf("exchange: %v", err)
	}
}
