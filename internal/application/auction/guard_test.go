// Guarded gear cannot be auctioned, and no listing fee is taken.
package auction

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appmail "mcgame-server/internal/application/mail"
	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func TestGuardedGearCannotBeAuctioned(t *testing.T) {
	ctx := context.Background()
	repo, mails := newMemAuctionRepo(map[int64]string{1: "A"}), &memAuctionMailRepo{}
	chars := newMemAucCharRepo(&domainchar.Character{ID: 1, Name: "A", Money: 5000, BagSlots: 30})
	items, data := newMemAucItemRepo(), newTestAuctionGD(t)
	itemSvc := appitem.NewService(items, zap.NewNop())
	_ = items.Create(ctx, &domainitem.Item{CharacterID: 1, TemplateID: 3001, ItemType: domainitem.ItemTypeEquipment, StackCount: 1, Properties: map[string]interface{}{"flag": `{"isLock":1}`}})
	svc := NewService(repo, chars, itemSvc, appmail.NewService(mails, chars, itemSvc, data, zap.NewNop()), data, zap.NewNop())
	_, err := svc.CreateAuction(ctx, 1, domainauction.CreateRequest{AuctionType: domainauction.AuctionTypeMoney, SlotID: 1, NowMoney: 1000, MaxMoney: 2000, DurationHrs: 12})
	if !pkgerrors.Is(err, pkgerrors.ErrItemGuarded) {
		t.Fatalf("create: %v", err)
	}
	seller, _ := chars.FindByID(ctx, 1)
	if left, _ := items.FindByCharacterID(ctx, 1); len(left) != 1 || seller.Money != 5000 {
		t.Fatalf("items %d, money %d", len(left), seller.Money)
	}
}
