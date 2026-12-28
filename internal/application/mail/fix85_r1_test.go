// FIX_85_R1 tests covering N1 legacy mail stat preservation and R4 mail send restore fallback.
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

type failOnceCreateItemRepo struct {
	*memItemRepo
	failCreate bool
}

func (r *failOnceCreateItemRepo) Create(ctx context.Context, it *domainitem.Item) error {
	if r.failCreate {
		return errors.New("slot occupied")
	}
	return r.memItemRepo.Create(ctx, it)
}

type failPlayerMailRepo struct {
	*memMailRepo
	failPlayer bool
}

func (r *failPlayerMailRepo) Create(ctx context.Context, m *domainmail.Mail) (int64, error) {
	if r.failPlayer && m.MailType == domainmail.MailTypePlayer {
		return 0, errors.New("mail insert failed")
	}
	return r.memMailRepo.Create(ctx, m)
}

func TestFIX85R1_N1_LegacyMailKeepsUpgradeNumAndEndureLeft(t *testing.T) {
	ctx := context.Background()
	gd := newOverlapMailGD(t)
	mailRepo := newMemMailRepo()
	charRepo := newMemCharRepo(&domainchar.Character{ID: 2, Name: "Bob", Money: 5000, BagSlots: 30})
	itemRepo := newMemItemRepo()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	svc := NewService(mailRepo, charRepo, itemSvc, gd, zap.NewNop())

	legacy, err := svc.SendSystemMail(ctx, 2, "Thu cu", "Khong metadata", 0, 0, []domainmail.Attachment{{
		SlotIndex:  0,
		TemplateID: 2,
		StackCount: 1,
		Properties: map[string]interface{}{
			"upgradeNum": float64(7),
			"endureLeft": "35",
		},
	}})
	if err != nil {
		t.Fatalf("SendSystemMail: %v", err)
	}
	res, err := svc.TakeMail(ctx, 2, legacy.ID)
	if err != nil {
		t.Fatalf("TakeMail: %v", err)
	}
	got := res.GrantedItems[0]
	if got.Properties["upgradeNum"] != float64(7) {
		t.Fatalf("N1 upgradeNum overwritten: got %v, want 7", got.Properties["upgradeNum"])
	}
	if got.Properties["endureLeft"] != "35" {
		t.Fatalf("N1 endureLeft overwritten: got %v, want \"35\"", got.Properties["endureLeft"])
	}
}

func TestFIX85R1_R4_SendMailRestoreFailureFallsBackToSystemMail(t *testing.T) {
	ctx := context.Background()
	gd := newOverlapMailGD(t)
	baseMail := newMemMailRepo()
	mailRepo := &failPlayerMailRepo{memMailRepo: baseMail, failPlayer: true}
	charRepo := newMemCharRepo(
		&domainchar.Character{ID: 1, Name: "Alice", Money: 5000, BagSlots: 30},
		&domainchar.Character{ID: 2, Name: "Bob", Money: 5000, BagSlots: 30},
	)
	baseItem := newMemItemRepo()
	eq := &domainitem.Item{
		CharacterID: 1, TemplateID: 2, ItemType: domainitem.ItemTypeEquipment,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1, ColorCode: 4, StarLevel: 5,
	}
	_ = baseItem.Create(ctx, eq)
	itemRepo := &failOnceCreateItemRepo{memItemRepo: baseItem, failCreate: true}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	svc := NewService(mailRepo, charRepo, itemSvc, gd, zap.NewNop())

	if _, err := svc.SendMail(ctx, 1, SendRequest{RecipientName: "Bob", Title: "Fail", AttachItemID: eq.ID}); err == nil {
		t.Fatalf("expected SendMail error")
	}
	fallback, _ := baseMail.ListByRecipient(ctx, 1)
	if len(fallback) != 1 || len(fallback[0].Attachments) != 1 {
		t.Fatalf("expected 1 fallback return mail to sender when RestoreItemAtSlot fails, got %+v", fallback)
	}
	_, meta := domainitem.ExtractTransferMeta(fallback[0].Attachments[0].Properties)
	if !meta.HasItemType || meta.ItemType != domainitem.ItemTypeEquipment || meta.StarLevel != 5 {
		t.Fatalf("fallback mail lost metadata: %+v", meta)
	}
}
