// Unit and concurrency tests for the mail application service.
package mail

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func TestCheckReceiver(t *testing.T) {
	ctx := context.Background()
	mailRepo := newMemMailRepo()
	charRepo := newMemCharRepo(
		&domainchar.Character{ID: 1, Name: "Alice"},
		&domainchar.Character{ID: 2, Name: "Bob"},
		&domainchar.Character{ID: 3, Name: "FullBox"},
	)
	for i := 0; i < domainmail.MaxInboxCount; i++ {
		_, _ = mailRepo.Create(ctx, &domainmail.Mail{RecipientID: 3, SenderName: "Sys", Title: "T"})
	}
	svc := NewService(mailRepo, charRepo, nil, nil, zap.NewNop())

	if idx, _, _ := svc.CheckReceiver(ctx, 1, "Bob"); idx != ReceiverValid {
		t.Fatalf("expected valid (%d), got %d", ReceiverValid, idx)
	}
	if idx, _, _ := svc.CheckReceiver(ctx, 1, "Missing"); idx != ReceiverErrNotFound {
		t.Fatalf("expected not found (%d), got %d", ReceiverErrNotFound, idx)
	}
	if idx, _, _ := svc.CheckReceiver(ctx, 1, "Alice"); idx != ReceiverErrSelf {
		t.Fatalf("expected self (%d), got %d", ReceiverErrSelf, idx)
	}
	if idx, _, _ := svc.CheckReceiver(ctx, 1, "FullBox"); idx != ReceiverErrInboxFull {
		t.Fatalf("expected inbox full (%d), got %d", ReceiverErrInboxFull, idx)
	}
}

func TestSendMailAndTakeMailCOD(t *testing.T) {
	ctx := context.Background()
	mailRepo := newMemMailRepo()
	charRepo := newMemCharRepo(
		&domainchar.Character{ID: 1, Name: "Alice", Money: 1000, BagSlots: 30},
		&domainchar.Character{ID: 2, Name: "Bob", Money: 500, BagSlots: 30},
	)
	itemRepo := newMemItemRepo()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	err := itemRepo.Create(ctx, &domainitem.Item{
		CharacterID: 1,
		TemplateID:  9001,
		ItemType:    domainitem.ItemTypeMaterial,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   2,
		StackCount:  1,
		Properties:  map[string]interface{}{"refine": float64(7)},
	})
	if err != nil {
		t.Fatalf("seed item: %v", err)
	}

	svc := NewService(mailRepo, charRepo, itemSvc, nil, zap.NewNop())
	sendRes, err := svc.SendMail(ctx, 1, SendRequest{
		RecipientName: "Bob",
		Title:         "COD Sword",
		Content:       "Pay 200",
		Money:         50,
		CODFlag:       1,
		CODMoney:      200,
		AttachItemID:  1,
	})
	if err != nil {
		t.Fatalf("SendMail failed: %v", err)
	}
	if sendRes.Sender.Money != 950 {
		t.Fatalf("sender money = %d, want 950", sendRes.Sender.Money)
	}
	if _, findErr := itemRepo.FindByID(ctx, 1); !errors.Is(findErr, pkgerrors.ErrItemNotFound) {
		t.Fatalf("expected attached item deleted from sender")
	}

	takeRes, err := svc.TakeMail(ctx, 2, sendRes.Mail.ID)
	if err != nil {
		t.Fatalf("TakeMail failed: %v", err)
	}
	if takeRes.Recipient.Money != 350 {
		t.Fatalf("recipient money = %d, want 350 (500 - 200 + 50)", takeRes.Recipient.Money)
	}
	if len(takeRes.GrantedItems) != 1 {
		t.Fatalf("granted items = %d, want 1", len(takeRes.GrantedItems))
	}
	stored, err := itemRepo.FindByID(ctx, takeRes.GrantedItems[0].ID)
	if err != nil {
		t.Fatalf("find granted item: %v", err)
	}
	if stored.Properties["refine"] != float64(7) {
		t.Fatalf("restored property missing: %#v", stored.Properties)
	}
	aliceMails, _ := svc.ListMails(ctx, 1)
	if len(aliceMails) != 1 || aliceMails[0].Money != 200 {
		t.Fatalf("expected COD payment mail to Alice with 200 money, got %+v", aliceMails)
	}
}

func TestTakeMailConcurrentSingleClaim(t *testing.T) {
	ctx := context.Background()
	mailRepo := newMemMailRepo()
	charRepo := newMemCharRepo(&domainchar.Character{ID: 2, Name: "Bob", Money: 100})
	svc := NewService(mailRepo, charRepo, nil, nil, zap.NewNop())
	m, err := svc.SendSystemMail(ctx, 2, "Gift", "Money", 300, 0, nil)
	if err != nil {
		t.Fatalf("SendSystemMail: %v", err)
	}

	var wg sync.WaitGroup
	var wins atomic.Int32
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, takeErr := svc.TakeMail(ctx, 2, m.ID)
			if takeErr == nil && res != nil {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()

	if wins.Load() != 1 {
		t.Fatalf("concurrent TakeMail wins = %d, want 1", wins.Load())
	}
	bob, _ := charRepo.FindByID(ctx, 2)
	if bob.Money != 400 {
		t.Fatalf("bob money = %d, want 400", bob.Money)
	}
}

func TestDeleteMailReturnsUnclaimedAssetsOnce(t *testing.T) {
	ctx := context.Background()
	mailRepo := newMemMailRepo()
	charRepo := newMemCharRepo(
		&domainchar.Character{ID: 1, Name: "Alice", Money: 500},
		&domainchar.Character{ID: 2, Name: "Bob", Money: 100},
	)
	svc := NewService(mailRepo, charRepo, nil, nil, zap.NewNop())
	res, err := svc.SendMail(ctx, 1, SendRequest{RecipientName: "Bob", Title: "Return", Money: 120})
	if err != nil {
		t.Fatalf("SendMail: %v", err)
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = svc.DeleteMail(ctx, 2, res.Mail.ID)
	}()
	go func() {
		defer wg.Done()
		_, _ = svc.TakeMail(ctx, 2, res.Mail.ID)
	}()
	wg.Wait()

	aliceMails, _ := svc.ListMails(ctx, 1)
	bob, _ := charRepo.FindByID(ctx, 2)
	returnedCount := len(aliceMails)
	claimedCount := 0
	if bob.Money == 220 {
		claimedCount = 1
	}
	if returnedCount+claimedCount != 1 {
		t.Fatalf("expected asset settled exactly once (returned=%d, claimed=%d)", returnedCount, claimedCount)
	}
}
