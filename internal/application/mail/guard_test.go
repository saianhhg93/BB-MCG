// Guarded gear cannot be mailed, and the refused letter costs nothing.
package mail

import (
	"context"
	"errors"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func TestGuardedGearCannotBeMailed(t *testing.T) {
	ctx := context.Background()
	chars := newMemCharRepo(&domainchar.Character{ID: 1, Name: "Alice", Money: 1000, BagSlots: 30}, &domainchar.Character{ID: 2, Name: "Bob", BagSlots: 30})
	items := newMemItemRepo()
	gear := &domainitem.Item{CharacterID: 1, TemplateID: 9001, ItemType: domainitem.ItemTypeEquipment, StackCount: 1, Properties: map[string]interface{}{"flag": `{"isLock":1}`}}
	if err := items.Create(ctx, gear); err != nil {
		t.Fatal(err)
	}
	owned, _ := items.FindByCharacterID(ctx, 1)
	svc := NewService(newMemMailRepo(), chars, appitem.NewService(items, zap.NewNop()), nil, zap.NewNop())
	_, err := svc.SendMail(ctx, 1, SendRequest{RecipientName: "Bob", Title: "x", Money: 100, AttachItemID: owned[0].ID})
	if !errors.Is(err, pkgerrors.ErrItemGuarded) {
		t.Fatalf("send: %v", err)
	}
	alice, _ := chars.FindByID(ctx, 1)
	if left, _ := items.FindByCharacterID(ctx, 1); len(left) != 1 || alice.Money != 1000 {
		t.Fatalf("items %d, money %d", len(left), alice.Money)
	}
}
