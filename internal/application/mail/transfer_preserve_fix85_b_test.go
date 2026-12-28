// FIX_85 Part B RED tests for mail preserving item type, color, star, enchant, durability, expiry, and stack properties.
package mail

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type overlapMailGDRepo struct {
	tables map[string][]json.RawMessage
}

func (r *overlapMailGDRepo) GetByTableAndID(_ context.Context, _ string, _ int) (json.RawMessage, error) {
	return nil, errors.New("na")
}
func (r *overlapMailGDRepo) GetAllByTable(_ context.Context, name string) ([]json.RawMessage, error) {
	return r.tables[name], nil
}
func (r *overlapMailGDRepo) Upsert(_ context.Context, _ string, _ int, _ json.RawMessage) error {
	return nil
}
func (r *overlapMailGDRepo) UpsertBatch(_ context.Context, _ string, _ []gamedata.Record) error {
	return nil
}
func (r *overlapMailGDRepo) DeleteByTableAndID(_ context.Context, _ string, _ int) error { return nil }
func (r *overlapMailGDRepo) DeleteAllByTable(_ context.Context, _ string) error          { return nil }
func (r *overlapMailGDRepo) CountByTable(_ context.Context, _ string) (int, error)       { return 0, nil }
func (r *overlapMailGDRepo) GetTableNames(_ context.Context) ([]string, error) {
	return []string{models.TableEquiptTemplate, models.TableItemTemplate}, nil
}

func newOverlapMailGD(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(&overlapMailGDRepo{
		tables: map[string][]json.RawMessage{
			models.TableEquiptTemplate: {
				json.RawMessage(`{"id":2,"name":"Thanh Đồng Khôi","kind":3,"type":300,"req_level":6,"color":1,"endureMax":100,"stack_max":1}`),
			},
			models.TableItemTemplate: {
				json.RawMessage(`{"id":2,"name":"Dược Thủy Tân Thủ","kind":5,"type":501,"req_level":1,"color":1,"stack_max":99}`),
				json.RawMessage(`{"id":99,"name":"Vé Hạn Giờ","kind":5,"type":501,"req_level":1,"color":1,"stack_max":99,"t":86400}`),
			},
		},
	}, zap.NewNop())
	if err := mgr.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	return mgr
}

func TestFIX85B_MailPreservesEquipStatsExpiryAndStack(t *testing.T) {
	ctx := context.Background()
	gd := newOverlapMailGD(t)
	mailRepo := newMemMailRepo()
	charRepo := newMemCharRepo(
		&domainchar.Character{ID: 1, Name: "Alice", Money: 5000, BagSlots: 30},
		&domainchar.Character{ID: 2, Name: "Bob", Money: 5000, BagSlots: 30},
	)
	itemRepo := newMemItemRepo()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)
	svc := NewService(mailRepo, charRepo, itemSvc, gd, zap.NewNop())

	dur := 35
	maxDur := 100
	eq := &domainitem.Item{
		CharacterID:   1,
		TemplateID:    2,
		ItemType:      domainitem.ItemTypeEquipment,
		SlotType:      domainitem.SlotTypeBag,
		SlotIndex:     0,
		StackCount:    1,
		ColorCode:     4,
		StarLevel:     7,
		EnchantLevel:  4,
		Durability:    &dur,
		MaxDurability: &maxDur,
		Properties:    map[string]interface{}{"customRoll": float64(77)},
	}
	_ = itemRepo.Create(ctx, eq)

	sendRes, err := svc.SendMail(ctx, 1, SendRequest{
		RecipientName: "Bob",
		Title:         "Gui Mu",
		AttachItemID:  eq.ID,
	})
	if err != nil {
		t.Fatalf("SendMail equip: %v", err)
	}
	takeRes, err := svc.TakeMail(ctx, 2, sendRes.Mail.ID)
	if err != nil {
		t.Fatalf("TakeMail equip: %v", err)
	}
	if len(takeRes.GrantedItems) != 1 {
		t.Fatalf("granted count = %d, want 1", len(takeRes.GrantedItems))
	}
	got := takeRes.GrantedItems[0]
	if got.ItemType != domainitem.ItemTypeEquipment {
		t.Fatalf("ItemType = %d, want %d", got.ItemType, domainitem.ItemTypeEquipment)
	}
	if got.ColorCode != 4 || got.StarLevel != 7 || got.EnchantLevel != 4 {
		t.Fatalf("stats lost: color=%d star=%d enchant=%d", got.ColorCode, got.StarLevel, got.EnchantLevel)
	}
	if got.Durability == nil || *got.Durability != 35 || got.MaxDurability == nil || *got.MaxDurability != 100 {
		t.Fatalf("durability lost: %v / %v", got.Durability, got.MaxDurability)
	}
	for k := range got.Properties {
		if domainitem.IsInternalTransferMetaKey(k) {
			t.Fatalf("metadata key %q leaked into item properties", k)
		}
	}

	origExpiry := time.Now().Add(2 * time.Hour).Truncate(time.Second).UnixMilli()
	timed := &domainitem.Item{
		CharacterID: 1,
		TemplateID:  99,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   1,
		StackCount:  1,
		Properties:  map[string]interface{}{"t": origExpiry},
	}
	_ = itemRepo.Create(ctx, timed)
	sendTimed, err := svc.SendMail(ctx, 1, SendRequest{
		RecipientName: "Bob",
		Title:         "Gui Ve",
		AttachItemID:  timed.ID,
	})
	if err != nil {
		t.Fatalf("SendMail timed: %v", err)
	}
	takeTimed, err := svc.TakeMail(ctx, 2, sendTimed.Mail.ID)
	if err != nil {
		t.Fatalf("TakeMail timed: %v", err)
	}
	gotExp, ok := appitem.ParseInstanceExpiryMs(takeTimed.GrantedItems[0].Properties)
	if !ok || gotExp != origExpiry {
		t.Fatalf("timed expiry reset: got (%d, %v), want %d", gotExp, ok, origExpiry)
	}

	existingStack := &domainitem.Item{
		CharacterID: 2,
		TemplateID:  2,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   5,
		StackCount:  3,
		ColorCode:   1,
		Properties:  map[string]interface{}{"keep": "original"},
	}
	_ = itemRepo.Create(ctx, existingStack)
	incoming := &domainitem.Item{
		CharacterID: 1,
		TemplateID:  2,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   2,
		StackCount:  2,
		ColorCode:   1,
		Properties:  map[string]interface{}{"keep": "overwrite_attempt"},
	}
	_ = itemRepo.Create(ctx, incoming)
	sendStack, err := svc.SendMail(ctx, 1, SendRequest{
		RecipientName: "Bob",
		Title:         "Gui Thuoc",
		AttachItemID:  incoming.ID,
	})
	if err != nil {
		t.Fatalf("SendMail stack: %v", err)
	}
	if _, err := svc.TakeMail(ctx, 2, sendStack.Mail.ID); err != nil {
		t.Fatalf("TakeMail stack: %v", err)
	}
	after, _ := itemRepo.FindByID(ctx, existingStack.ID)
	if after.StackCount != 5 {
		t.Fatalf("stack count = %d, want 5", after.StackCount)
	}
	if after.Properties["keep"] != "original" {
		t.Fatalf("existing stack properties overwritten: %+v", after.Properties)
	}
}
