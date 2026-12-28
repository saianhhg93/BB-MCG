// Regression tests for FIX_21.3 Auction expired sweeper refunding items to seller mail.
package auction

import (
	"context"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	appmail "mcgame-server/internal/application/mail"
	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"

	"go.uber.org/zap"
)

func TestSweepExpired_RefundsItemToSellerMailAndMarksExpired(t *testing.T) {
	ctx := context.Background()
	seller := &domainchar.Character{ID: 71, Name: "Seller", BagSlots: 30}
	charRepo := newMemAucCharRepo(seller)
	mailRepo := &memAuctionMailRepo{}
	itemRepo := newMemAucItemRepo()
	gd := newTestAuctionGD(t)
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	mailSvc := appmail.NewService(mailRepo, charRepo, itemSvc, gd, zap.NewNop())
	repo := newMemAuctionRepo(map[int64]string{71: "Seller"})
	repo.attachMailRepo(mailRepo)

	svc := NewService(repo, charRepo, itemSvc, mailSvc, gd, zap.NewNop())

	aid, err := repo.Create(ctx, &domainauction.Auction{
		SellerID:   71,
		TemplateID: 3001,
		StackCount: 3,
		ItemProperties: map[string]interface{}{
			"tag": "rare",
		},
		ExpiresAt: time.Now().Add(-10 * time.Minute),
		Status:    domainauction.StatusActive,
	})
	if err != nil {
		t.Fatalf("Create auction failed: %v", err)
	}

	swept, err := svc.SweepExpired(ctx, 10)
	if err != nil {
		t.Fatalf("SweepExpired failed: %v", err)
	}
	if swept != 1 {
		t.Fatalf("expected 1 swept auction, got %d", swept)
	}
	if repo.auctions[aid].Status != domainauction.StatusExpired {
		t.Fatalf("expected auction status=%d, got %d", domainauction.StatusExpired, repo.auctions[aid].Status)
	}
	if len(mailRepo.mails) != 1 || len(mailRepo.mails[0].Attachments) != 1 {
		t.Fatalf("expected 1 refund mail with attachment, got %+v", mailRepo.mails)
	}
	if mailRepo.mails[0].Attachments[0].TemplateID != 3001 || mailRepo.mails[0].Attachments[0].StackCount != 3 {
		t.Fatalf("unexpected refund mail attachment: %+v", mailRepo.mails[0].Attachments[0])
	}
}
