// FIX_85 Part A tests for auction row DTO fields, onDelAuction, onSystemMidMsgOrNote, and double onAddAuction.
package auction

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	appauction "mcgame-server/internal/application/auction"
	appitem "mcgame-server/internal/application/item"
	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type stubFix85ARepo struct {
	rows       []*domainauction.Auction
	sellerRows []*domainauction.Auction
	names      map[int64]string
	nameCalls  int
	cancelErr  error
	nextID     int64
}

func (r *stubFix85ARepo) ListActive(_ context.Context, _ int) ([]*domainauction.Auction, error) {
	return r.rows, nil
}
func (r *stubFix85ARepo) ListActiveBySeller(_ context.Context, _ int64) ([]*domainauction.Auction, error) {
	return r.sellerRows, nil
}
func (r *stubFix85ARepo) GetActiveByID(_ context.Context, id int64) (*domainauction.Auction, error) {
	for _, a := range r.rows {
		if a.ID == id && a.Status == domainauction.StatusActive {
			return a, nil
		}
	}
	return nil, nil
}
func (r *stubFix85ARepo) GetByID(_ context.Context, id int64) (*domainauction.Auction, error) {
	for _, a := range r.rows {
		if a.ID == id {
			return a, nil
		}
	}
	return nil, nil
}
func (r *stubFix85ARepo) ListExpiredActiveIDs(_ context.Context, _ int) ([]int64, error) {
	return nil, nil
}
func (r *stubFix85ARepo) GetCharacterNames(_ context.Context, _ []int64) (map[int64]string, error) {
	r.nameCalls++
	return r.names, nil
}
func (r *stubFix85ARepo) Create(_ context.Context, a *domainauction.Auction) (int64, error) {
	r.nextID++
	a.ID = r.nextID
	r.rows = append(r.rows, a)
	return a.ID, nil
}
func (r *stubFix85ARepo) ExecuteLocked(_ context.Context, id int64, fn func(*domainauction.Auction) (int, error)) (*domainauction.Auction, error) {
	if r.cancelErr != nil {
		return nil, r.cancelErr
	}
	for _, a := range r.rows {
		if a.ID == id {
			st, err := fn(a)
			if err != nil {
				return nil, err
			}
			a.Status = st
			return a, nil
		}
	}
	return nil, nil
}
func (r *stubFix85ARepo) PlaceBid(_ context.Context, _ domainauction.PlaceBidParams) (*domainauction.PlaceBidResult, error) {
	return &domainauction.PlaceBidResult{RejectCode: "not_found"}, nil
}
func (r *stubFix85ARepo) Settle(_ context.Context, p domainauction.SettleParams) (*domainauction.SettleResult, error) {
	if r.cancelErr != nil {
		return &domainauction.SettleResult{OK: false, RejectCode: "has_bids"}, nil
	}
	for _, a := range r.rows {
		if a.ID == p.AuctionID {
			a.Status = domainauction.StatusCancelled
			return &domainauction.SettleResult{OK: true, NewStatus: domainauction.StatusCancelled, SellerID: a.SellerID}, nil
		}
	}
	return &domainauction.SettleResult{OK: false, RejectCode: "not_found"}, nil
}

type stubFix85CharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *stubFix85CharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}
func (r *stubFix85CharRepo) FindByAccountID(_ context.Context, _ uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *stubFix85CharRepo) FindByMapID(_ context.Context, _ int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *stubFix85CharRepo) FindByName(_ context.Context, _ string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *stubFix85CharRepo) Create(_ context.Context, _ *domainchar.Character) error { return nil }
func (r *stubFix85CharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c
	return nil
}
func (r *stubFix85CharRepo) Delete(_ context.Context, _ int64) error { return nil }
func (r *stubFix85CharRepo) ExistsByName(_ context.Context, _ string) (bool, error) {
	return false, nil
}
func (r *stubFix85CharRepo) UpdatePosition(_ context.Context, _ int64, _ domainchar.Position) error {
	return nil
}
func (r *stubFix85CharRepo) UpdateStats(_ context.Context, _ int64, _, _, _ int) error { return nil }
func (r *stubFix85CharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type stubFix85ItemRepo struct {
	items map[int64]*domainitem.Item
}

func (r *stubFix85ItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	it, ok := r.items[id]
	if !ok {
		return nil, pkgerrors.ErrItemNotFound
	}
	cp := *it
	return &cp, nil
}
func (r *stubFix85ItemRepo) FindByCharacterID(_ context.Context, _ int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *stubFix85ItemRepo) FindByCharacterAndSlotType(_ context.Context, _ int64, _ domainitem.SlotType) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *stubFix85ItemRepo) FindBySlot(_ context.Context, _ int64, _ domainitem.SlotType, _ int) (*domainitem.Item, error) {
	return nil, pkgerrors.ErrItemNotFound
}
func (r *stubFix85ItemRepo) FindEquipped(_ context.Context, _ int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *stubFix85ItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it
	return nil
}
func (r *stubFix85ItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it
	return nil
}
func (r *stubFix85ItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *stubFix85ItemRepo) DeleteByCharacterID(_ context.Context, _ int64) error { return nil }
func (r *stubFix85ItemRepo) MoveItem(_ context.Context, _ int64, _ domainitem.SlotType, _ int) error {
	return nil
}
func (r *stubFix85ItemRepo) UpdateStack(_ context.Context, _ int64, _ int) error { return nil }
func (r *stubFix85ItemRepo) FindFirstEmptySlot(_ context.Context, _ int64, _ domainitem.SlotType, _ int) (int, error) {
	return 0, nil
}
func (r *stubFix85ItemRepo) CountBySlotType(_ context.Context, _ int64, _ domainitem.SlotType) (int, error) {
	return 0, nil
}

type stubFix85GDRepo struct {
	tables map[string][]json.RawMessage
}

func (r *stubFix85GDRepo) GetByTableAndID(_ context.Context, _ string, _ int) (json.RawMessage, error) {
	return nil, errors.New("na")
}
func (r *stubFix85GDRepo) GetAllByTable(_ context.Context, name string) ([]json.RawMessage, error) {
	return r.tables[name], nil
}
func (r *stubFix85GDRepo) Upsert(_ context.Context, _ string, _ int, _ json.RawMessage) error {
	return nil
}
func (r *stubFix85GDRepo) UpsertBatch(_ context.Context, _ string, _ []gamedata.Record) error {
	return nil
}
func (r *stubFix85GDRepo) DeleteByTableAndID(_ context.Context, _ string, _ int) error { return nil }
func (r *stubFix85GDRepo) DeleteAllByTable(_ context.Context, _ string) error          { return nil }
func (r *stubFix85GDRepo) CountByTable(_ context.Context, _ string) (int, error)       { return 0, nil }
func (r *stubFix85GDRepo) GetTableNames(_ context.Context) ([]string, error) {
	return []string{models.TableEquiptTemplate, models.TableItemTemplate}, nil
}

type recordedCall struct {
	method string
	args   []interface{}
}

func TestFIX85A_DTOFieldsAndSingleNameLookup(t *testing.T) {
	repo := &stubFix85ARepo{
		rows: []*domainauction.Auction{{
			ID:           12,
			SellerID:     5,
			BidderID:     9,
			TemplateID:   2,
			StackCount:   1,
			StartPrice:   500,
			CurrentBid:   600,
			BuyoutPrice:  1000,
			CurrencyType: domainauction.AuctionTypeMoney,
			ExpiresAt:    time.Now().Add(95 * time.Minute),
			ItemProperties: map[string]interface{}{
				domainitem.MetaKeyItemType:  float64(domainitem.ItemTypeEquipment),
				domainitem.MetaKeyColorCode: float64(4),
			},
		}},
		names: map[int64]string{5: "SellerFive", 9: "BidderNine"},
	}
	gd := gamedata.NewManager(&stubFix85GDRepo{
		tables: map[string][]json.RawMessage{
			models.TableEquiptTemplate: {json.RawMessage(`{"id":2,"name":"Thanh Đồng Khôi","kind":3,"type":300,"req_level":6,"color":1}`)},
			models.TableItemTemplate:   {json.RawMessage(`{"id":2,"name":"Dược Thủy Tân Thủ","kind":5,"type":501,"req_level":1,"color":1}`)},
		},
	}, zap.NewNop())
	if err := gd.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}

	svc := appauction.NewService(repo, nil, nil, nil, gd, zap.NewNop())
	h := NewHandler(svc, zap.NewNop())
	res, err := h.AuctionSearch(&rtmp.RPCContext{Context: context.Background(), CharacterID: "1"}, []interface{}{map[string]interface{}{}})
	if err != nil {
		t.Fatalf("AuctionSearch: %v", err)
	}
	if repo.nameCalls != 1 {
		t.Fatalf("expected 1 batched GetCharacterNames call, got %d", repo.nameCalls)
	}
	dto := res.(map[string]interface{})["list"].(map[string]interface{})["12"].(map[string]interface{})
	if dto["pn"] != "BidderNine" {
		t.Fatalf("pn = %v, want BidderNine", dto["pn"])
	}
	if dto["lastTime"] != float64(2) {
		t.Fatalf("lastTime = %v, want 2", dto["lastTime"])
	}
	if dto["type"] != 18 {
		t.Fatalf("type = %v, want 18", dto["type"])
	}
	if dto["tid"] != 2 {
		t.Fatalf("tid = %v, want 2", dto["tid"])
	}
	wantSynth := float64(domainauction.SyntheticItemIDBase + 12)
	if dto["itemId"] != wantSynth {
		t.Fatalf("itemId = %v, want %v", dto["itemId"], wantSynth)
	}
	wantColor := domainitem.EquipmentDisplayColorFromColorCode(4)
	if dto["color"] != wantColor {
		t.Fatalf("color = %v, want %v", dto["color"], wantColor)
	}
}

func TestFIX85A_CancelCallbacksAndDoubleOnAddAuction(t *testing.T) {
	var calls []recordedCall
	disp := rtmp.NewRPCDispatcher(zap.NewNop())
	conn := rtmp.NewConnection(1, nil, disp, zap.NewNop())
	rpcCtx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "5", Connection: conn}

	repo := &stubFix85ARepo{
		nextID: 40,
		rows: []*domainauction.Auction{{
			ID:           21,
			SellerID:     5,
			TemplateID:   2,
			StackCount:   1,
			Status:       domainauction.StatusActive,
			CurrencyType: domainauction.AuctionTypeMoney,
			ExpiresAt:    time.Now().Add(time.Hour),
		}},
		names: map[int64]string{5: "SellerFive"},
	}
	charRepo := &stubFix85CharRepo{chars: map[int64]*domainchar.Character{5: {ID: 5, Name: "SellerFive", Money: 5000}}}
	itemRepo := &stubFix85ItemRepo{items: map[int64]*domainitem.Item{
		77: {ID: 77, CharacterID: 5, TemplateID: 2, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1, ColorCode: 3},
	}}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	svc := appauction.NewService(repo, charRepo, itemSvc, nil, nil, zap.NewNop())
	h := NewHandler(svc, zap.NewNop())
	h.callbackFn = func(_ *rtmp.Connection, method string, args ...interface{}) error {
		calls = append(calls, recordedCall{method: method, args: args})
		return nil
	}

	if _, err := h.CancelAuction(rpcCtx, []interface{}{float64(21)}); err != nil {
		t.Fatalf("CancelAuction: %v", err)
	}
	foundDel := false
	for _, c := range calls {
		if c.method == "onCancelAuction" {
			t.Fatalf("must not emit legacy onCancelAuction")
		}
		if c.method == "onDelAuction" && len(c.args) == 1 && c.args[0] == float64(21) {
			foundDel = true
		}
	}
	if !foundDel {
		t.Fatalf("expected onDelAuction(21), got %+v", calls)
	}

	calls = nil
	repo.cancelErr = errors.New("already has bids")
	if _, err := h.CancelAuction(rpcCtx, []interface{}{float64(21)}); err != nil {
		t.Fatalf("CancelAuction reject: %v", err)
	}
	foundMidNote := false
	for _, c := range calls {
		if c.method == "onSystemMidMsg" {
			t.Fatalf("must emit onSystemMidMsgOrNote, not onSystemMidMsg")
		}
		if c.method == "onSystemMidMsgOrNote" && len(c.args) == 1 {
			foundMidNote = true
		}
	}
	if !foundMidNote {
		t.Fatalf("expected onSystemMidMsgOrNote, got %+v", calls)
	}

	calls = nil
	res, err := h.AddAuction(rpcCtx, []interface{}{map[string]interface{}{
		"auctionType": float64(domainauction.AuctionTypeMoney),
		"slotId":      float64(77),
		"nowMoney":    float64(100),
		"maxMoney":    float64(500),
		"duration":    float64(12),
	}})
	if err != nil || res != true {
		t.Fatalf("AddAuction = (%v, %v), want (true, nil)", res, err)
	}
	var addItemIDs []interface{}
	for _, c := range calls {
		if c.method == "onAddAuction" {
			m := c.args[0].(map[string]interface{})
			addItemIDs = append(addItemIDs, m["itemId"])
		}
	}
	if len(addItemIDs) != 2 {
		t.Fatalf("expected 2 onAddAuction callbacks, got %d: %+v", len(addItemIDs), addItemIDs)
	}
	if addItemIDs[0] != float64(77) {
		t.Fatalf("first onAddAuction itemId = %v, want original 77", addItemIDs[0])
	}
	wantSynth := float64(domainauction.SyntheticItemIDBase + 41)
	if addItemIDs[1] != wantSynth {
		t.Fatalf("second onAddAuction itemId = %v, want synthetic %v", addItemIDs[1], wantSynth)
	}
}
