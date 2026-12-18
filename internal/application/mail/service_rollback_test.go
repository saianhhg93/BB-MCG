// Rollback and capacity regression tests for Mail service.
package mail

import (
	"context"
	"errors"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"

	"go.uber.org/zap"
)

type errOnUpdateCharRepo struct {
	*memCharRepo
	failUpdate bool
}

func (r *errOnUpdateCharRepo) Update(ctx context.Context, char *domainchar.Character) error {
	if r.failUpdate {
		return errors.New("simulated char update failure")
	}
	return r.memCharRepo.Update(ctx, char)
}

func TestTakeMail_InsufficientBagSlotsRollsBackClaim(t *testing.T) {
	ctx := context.Background()
	mailRepo := newMemMailRepo()
	baseCharRepo := newMemCharRepo(&domainchar.Character{
		ID:         2,
		Name:       "receiver",
		BagSlotNum: 1,
	})
	itemRepo := newMemItemRepo()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	svc := NewService(mailRepo, baseCharRepo, itemSvc, nil, zap.NewNop())

	remSlots, err := itemSvc.GetBagRemainingSlots(ctx, 2)
	if err != nil {
		t.Fatalf("GetBagRemainingSlots: %v", err)
	}
	for slot := 0; slot < remSlots; slot++ {
		if err := itemRepo.Create(ctx, domainitem.NewItem(2, 1001, domainitem.ItemTypeMaterial, domainitem.SlotTypeBag, slot)); err != nil {
			t.Fatalf("seed bag slot %d: %v", slot, err)
		}
	}

	m, err := svc.SendSystemMail(ctx, 2, "Reward", "2 items", 500, 10, []domainmail.Attachment{
		{SlotIndex: 0, TemplateID: 2001, StackCount: 1},
		{SlotIndex: 1, TemplateID: 2002, StackCount: 1},
	})
	if err != nil {
		t.Fatalf("SendSystemMail: %v", err)
	}

	if _, err := svc.TakeMail(ctx, 2, m.ID); err == nil {
		t.Fatalf("expected TakeMail to fail when bag is full")
	}

	gotChar, _ := baseCharRepo.FindByID(ctx, 2)
	if gotChar.Money != 0 || gotChar.Gold != 0 {
		t.Fatalf("recipient currency mutated on failed claim: %+v", gotChar)
	}
	gotMail, _ := mailRepo.GetByID(ctx, m.ID, 2)
	if gotMail == nil || gotMail.AttachmentsClaimed {
		t.Fatalf("mail claim flag should remain false: %+v", gotMail)
	}
}

func TestTakeMail_UpdateFailureRollsBackGrantedItems(t *testing.T) {
	ctx := context.Background()
	mailRepo := newMemMailRepo()
	baseCharRepo := newMemCharRepo(&domainchar.Character{
		ID:         3,
		Name:       "receiver2",
		BagSlotNum: 1,
	})
	charRepo := &errOnUpdateCharRepo{memCharRepo: baseCharRepo, failUpdate: true}
	itemRepo := newMemItemRepo()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	svc := NewService(mailRepo, charRepo, itemSvc, nil, zap.NewNop())

	m, err := svc.SendSystemMail(ctx, 3, "Reward", "item+money", 500, 0, []domainmail.Attachment{
		{SlotIndex: 0, TemplateID: 2001, StackCount: 2},
	})
	if err != nil {
		t.Fatalf("SendSystemMail: %v", err)
	}

	if _, err := svc.TakeMail(ctx, 3, m.ID); err == nil {
		t.Fatalf("expected TakeMail error on charRepo.Update failure")
	}

	bagItems, _ := itemRepo.FindByCharacterID(ctx, 3)
	if len(bagItems) != 0 {
		t.Fatalf("granted attachment was not rolled back, bag len = %d", len(bagItems))
	}
}

type failReturnCreateMailRepo struct {
	*memMailRepo
	failCreate bool
}

func (r *failReturnCreateMailRepo) Create(ctx context.Context, mail *domainmail.Mail) (int64, error) {
	if r.failCreate {
		return 0, errors.New("simulated return mail create error")
	}
	return r.memMailRepo.Create(ctx, mail)
}

func TestDeleteMail_AbortsWhenReturnMailFails(t *testing.T) {
	ctx := context.Background()
	baseRepo := newMemMailRepo()
	repo := &failReturnCreateMailRepo{memMailRepo: baseRepo}
	svc := NewService(repo, nil, nil, nil, zap.NewNop())

	mailID, err := repo.Create(ctx, &domainmail.Mail{
		SenderID:    1,
		SenderName:  "Sender",
		RecipientID: 2,
		Title:       "Unread",
		Content:     "Money",
		Money:       500,
	})
	if err != nil {
		t.Fatalf("Create mail: %v", err)
	}

	repo.failCreate = true
	if _, err := svc.DeleteMail(ctx, 2, mailID); err == nil {
		t.Fatalf("expected DeleteMail to abort when return mail fails")
	}
	stillThere, _ := baseRepo.GetByID(ctx, mailID, 2)
	if stillThere == nil {
		t.Fatalf("expected mail to remain instead of losing returned funds")
	}
}
