// FIX_85 A2 tests ensuring synthetic auction IDs resolve strictly from active auctions without bag fallthrough or metadata leaks.
package gamedata

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainauction "mcgame-server/internal/domain/auction"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type stubAuctionViewer struct {
	items map[int64]*domainitem.Item
	errs  map[int64]error
}

func (v *stubAuctionViewer) GetActiveAuctionItem(_ context.Context, auctionID int64) (*domainitem.Item, error) {
	if err, ok := v.errs[auctionID]; ok {
		return nil, err
	}
	return v.items[auctionID], nil
}

type stubBagTrapRepo struct {
	bagItem *domainitem.Item
}

func (r *stubBagTrapRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	if r.bagItem != nil && r.bagItem.ID == id {
		return r.bagItem, nil
	}
	return nil, pkgerrors.ErrItemNotFound
}
func (r *stubBagTrapRepo) FindByCharacterID(_ context.Context, _ int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *stubBagTrapRepo) FindByCharacterAndSlotType(_ context.Context, _ int64, _ domainitem.SlotType) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *stubBagTrapRepo) FindBySlot(_ context.Context, _ int64, _ domainitem.SlotType, _ int) (*domainitem.Item, error) {
	return nil, pkgerrors.ErrItemNotFound
}
func (r *stubBagTrapRepo) FindEquipped(_ context.Context, _ int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *stubBagTrapRepo) Create(_ context.Context, _ *domainitem.Item) error { return nil }
func (r *stubBagTrapRepo) Update(_ context.Context, _ *domainitem.Item) error { return nil }
func (r *stubBagTrapRepo) Delete(_ context.Context, _ int64) error            { return nil }
func (r *stubBagTrapRepo) DeleteByCharacterID(_ context.Context, _ int64) error {
	return nil
}
func (r *stubBagTrapRepo) MoveItem(_ context.Context, _ int64, _ domainitem.SlotType, _ int) error {
	return nil
}
func (r *stubBagTrapRepo) UpdateStack(_ context.Context, _ int64, _ int) error { return nil }
func (r *stubBagTrapRepo) FindFirstEmptySlot(_ context.Context, _ int64, _ domainitem.SlotType, _ int) (int, error) {
	return 0, nil
}
func (r *stubBagTrapRepo) CountBySlotType(_ context.Context, _ int64, _ domainitem.SlotType) (int, error) {
	return 0, nil
}

type stubGDCFix85Repo struct {
	tables map[string][]json.RawMessage
}

func (r *stubGDCFix85Repo) GetByTableAndID(_ context.Context, name string, id int) (json.RawMessage, error) {
	for _, raw := range r.tables[name] {
		var m map[string]interface{}
		if json.Unmarshal(raw, &m) == nil && int(m["id"].(float64)) == id {
			return raw, nil
		}
	}
	return nil, nil
}
func (r *stubGDCFix85Repo) GetAllByTable(_ context.Context, name string) ([]json.RawMessage, error) {
	return r.tables[name], nil
}
func (r *stubGDCFix85Repo) Upsert(_ context.Context, _ string, _ int, _ json.RawMessage) error {
	return nil
}
func (r *stubGDCFix85Repo) UpsertBatch(_ context.Context, _ string, _ []gamedata.Record) error {
	return nil
}
func (r *stubGDCFix85Repo) DeleteByTableAndID(_ context.Context, _ string, _ int) error { return nil }
func (r *stubGDCFix85Repo) DeleteAllByTable(_ context.Context, _ string) error          { return nil }
func (r *stubGDCFix85Repo) CountByTable(_ context.Context, _ string) (int, error)       { return 0, nil }
func (r *stubGDCFix85Repo) GetTableNames(_ context.Context) ([]string, error) {
	return []string{models.TableEquiptTemplate}, nil
}

func TestFIX85A2_GDCAndPackageClientAuctionInstance(t *testing.T) {
	dur := 40
	maxDur := 100
	synthID, _ := domainauction.EncodeSyntheticItemID(15)
	gd := gamedata.NewManager(&stubGDCFix85Repo{
		tables: map[string][]json.RawMessage{
			models.TableEquiptTemplate: {json.RawMessage(`{"id":2,"name":"Thanh Đồng Khôi","kind":3,"type":300,"color":1,"endureMax":100}`)},
		},
	}, zap.NewNop())
	if err := gd.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}

	bagRepo := &stubBagTrapRepo{
		bagItem: &domainitem.Item{
			ID:          synthID,
			CharacterID: 99,
			TemplateID:  2,
			ItemType:    domainitem.ItemTypeEquipment,
			StackCount:  1,
		},
	}
	itemSvc := appitem.NewService(bagRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)

	h := NewHandler(gd, itemSvc, zap.NewNop())
	h.SetAuctionItemViewer(&stubAuctionViewer{
		items: map[int64]*domainitem.Item{
			15: {
				ID:            synthID,
				TemplateID:    2,
				ItemType:      domainitem.ItemTypeEquipment,
				StackCount:    1,
				ColorCode:     4,
				StarLevel:     5,
				EnchantLevel:  3,
				Durability:    &dur,
				MaxDurability: &maxDur,
				Properties: map[string]interface{}{
					"prop1": float64(10),
				},
			},
		},
		errs: map[int64]error{
			99: errors.New("db error"),
		},
	})

	rpcCtx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "99"}
	raw, err := h.GetDataConfig(rpcCtx, []interface{}{float64(18), float64(synthID)})
	if err != nil {
		t.Fatalf("GetDataConfig error: %v", err)
	}
	data := raw.(map[string]interface{})["data"].(map[string]interface{})
	if data["color"] != domainitem.EquipmentDisplayColorFromColorCode(4) {
		t.Fatalf("color = %v, want %v", data["color"], domainitem.EquipmentDisplayColorFromColorCode(4))
	}
	if data["upgradeNum"] != 5 && data["upgradeNum"] != float64(5) {
		t.Fatalf("upgradeNum = %v, want 5", data["upgradeNum"])
	}
	for _, forbidden := range []string{"sellerId", "bidderId", "wn", "pn", "wants", domainitem.MetaKeyItemType, domainitem.MetaKeyColorCode} {
		if _, exists := data[forbidden]; exists {
			t.Fatalf("leaked forbidden key %q in gdc response: %+v", forbidden, data)
		}
	}

	wrongType, err := h.GetDataConfig(rpcCtx, []interface{}{float64(28), float64(synthID)})
	if err != nil || wrongType.(map[string]interface{})["data"] != nil {
		t.Fatalf("wrong table type should return data:nil without error, got (%+v, %v)", wrongType, err)
	}

	errID, _ := domainauction.EncodeSyntheticItemID(99)
	errRes, err := h.GetDataConfig(rpcCtx, []interface{}{float64(18), float64(errID)})
	if err != nil || errRes.(map[string]interface{})["data"] != nil {
		t.Fatalf("repo error should return data:nil without error, got (%+v, %v)", errRes, err)
	}

	missingID, _ := domainauction.EncodeSyntheticItemID(777)
	missRes, err := h.GetDataConfig(rpcCtx, []interface{}{float64(18), float64(missingID)})
	if err != nil || missRes.(map[string]interface{})["data"] != nil {
		t.Fatalf("missing auction should return data:nil without fallthrough, got (%+v, %v)", missRes, err)
	}

	pkgRes, err := h.GetDataPackageClient(rpcCtx, []interface{}{float64(18), float64(synthID)})
	if err != nil {
		t.Fatalf("GetDataPackageClient: %v", err)
	}
	pkgMap := pkgRes.(map[string]interface{})
	if pkgMap["temp"] == nil || pkgMap["inst"] == nil {
		t.Fatalf("expected temp and inst in package response, got %+v", pkgMap)
	}

	if _, err := h.GetDataPackageClient(rpcCtx, []interface{}{float64(18), float64(missingID)}); err == nil {
		t.Fatalf("expected NotFound for missing synthetic auction in GetDataPackageClient")
	}
}
