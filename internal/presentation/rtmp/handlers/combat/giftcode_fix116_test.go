// Red-first test for FIX_116 Part B: legacy giftcode RPC must grant table-29 items with their template ItemType, not ItemTypeEquipment.
package combat

import (
	"context"
	"encoding/json"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appgiftcode "mcgame-server/internal/application/giftcode"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix116LegacyRepo struct {
	used    map[string]bool
	itemID  int
	itemQty int
}

func (r *fix116LegacyRepo) PreviewCampaignCode(_ context.Context, _ string, _ int64) (*appgiftcode.CampaignPreview, error) {
	return &appgiftcode.CampaignPreview{OK: false, Reason: appgiftcode.ReasonNotFound}, nil
}

func (r *fix116LegacyRepo) RedeemCampaignCode(_ context.Context, _ string, _ int64) (*appgiftcode.CampaignRedeem, error) {
	return &appgiftcode.CampaignRedeem{OK: false, Reason: appgiftcode.ReasonNotFound}, nil
}

func (r *fix116LegacyRepo) RefundCampaignRedemption(_ context.Context, _ int64) (bool, error) {
	return false, nil
}

func (r *fix116LegacyRepo) PreviewLegacyCode(_ context.Context, code string, _ int64) (*appgiftcode.LegacyReward, error) {
	if r.used[code] {
		return &appgiftcode.LegacyReward{OK: false, Reason: appgiftcode.ReasonAlreadyRedeemed}, nil
	}
	return &appgiftcode.LegacyReward{OK: true, Reason: appgiftcode.ReasonOK, MoneyBind: 50000, GoldBind: 50, ItemID: r.itemID, ItemQty: r.itemQty}, nil
}

func (r *fix116LegacyRepo) RedeemLegacyCode(_ context.Context, code string, _ int64) (*appgiftcode.LegacyReward, error) {
	if r.used[code] {
		return &appgiftcode.LegacyReward{OK: false, Reason: appgiftcode.ReasonAlreadyRedeemed}, nil
	}
	r.used[code] = true
	return &appgiftcode.LegacyReward{OK: true, Reason: appgiftcode.ReasonOK, MoneyBind: 50000, GoldBind: 50, ItemID: r.itemID, ItemQty: r.itemQty}, nil
}

func (r *fix116LegacyRepo) RefundLegacyCode(_ context.Context, code string, _ int64) (bool, error) {
	if !r.used[code] {
		return false, nil
	}
	delete(r.used, code)
	return true, nil
}

func TestFix116LegacyGiftCodeGrantsTable29ItemType(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "GiftHero", 1, 0)
	char.ID = 1
	char.BagSlotNum = 1
	charRepo := &p5CombatCharRepo{c: char}
	itemRepo := memrepo.NewItems()

	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{
		json.RawMessage(`{"id":90001,"name":"Thuốc Thử","kind":5,"type":500,"stack_max":99}`),
	}); err != nil {
		t.Fatalf("load item template: %v", err)
	}

	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)
	charSvc := appchar.NewService(charRepo, zap.NewNop())

	h := NewHandler(nil, nil, charSvc, nil, nil, nil, nil, zap.NewNop())
	h.SetItemService(itemSvc)
	h.SetGameDataManager(gd)
	gcRepo := &fix116LegacyRepo{used: map[string]bool{}, itemID: 90001, itemQty: 3}
	h.SetGiftCodeService(appgiftcode.NewService(gcRepo, charSvc, itemSvc, gd, zap.NewNop()))

	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("1")
	conn.SetSceneInfo(9, 1)
	ctx := &rtmp.RPCContext{
		Context:     context.Background(),
		Connection:  conn,
		CharacterID: "1",
	}

	if _, err := h.RedeemGiftCodeRPC(ctx, []interface{}{"GOLD12345"}); err != nil {
		t.Fatalf("RedeemGiftCodeRPC err: %v", err)
	}

	bag, err := itemRepo.FindByCharacterAndSlotType(context.Background(), char.ID, domainitem.SlotTypeBag)
	if err != nil {
		t.Fatalf("list bag: %v", err)
	}
	if len(bag) != 1 {
		t.Fatalf("bag count = %d, want 1", len(bag))
	}
	if bag[0].ItemType != domainitem.ItemTypeConsumable {
		t.Fatalf("granted ItemType = %d, want %d (ItemTypeConsumable)", bag[0].ItemType, domainitem.ItemTypeConsumable)
	}
}
