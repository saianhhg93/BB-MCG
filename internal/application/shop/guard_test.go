// Guarded gear cannot be sold to an NPC.
package shop

import (
	"context"
	"errors"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func TestGuardedGearCannotBeSold(t *testing.T) {
	ctx := context.Background()
	repo := newPurchaseSyncItemRepo()
	gear := &domainitem.Item{CharacterID: 1, TemplateID: 700, ItemType: domainitem.ItemTypeEquipment, StackCount: 1}
	gear.SetGuarded(true)
	if err := repo.Create(ctx, gear); err != nil {
		t.Fatal(err)
	}
	owned, _ := repo.FindByCharacterID(ctx, 1)
	chars := newVIPShopCharacterRepo(&character.Character{ID: 1, Money: 100})
	svc := NewService()
	svc.SetItemService(appitem.NewService(repo, zap.NewNop()))
	svc.SetCharacterRepository(chars)
	if _, err := svc.SellItem(ctx, 1, owned[0].ID); !errors.Is(err, pkgerrors.ErrItemGuarded) {
		t.Fatalf("sell: %v", err)
	}
	seller, _ := chars.FindByID(ctx, 1)
	if left, _ := repo.FindByCharacterID(ctx, 1); len(left) != 1 || seller.Money != 100 {
		t.Fatalf("items %d, money %d", len(left), seller.Money)
	}
}
