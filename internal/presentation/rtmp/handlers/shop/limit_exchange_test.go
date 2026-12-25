// Unit tests for shop limited-time and exchange RTMP handlers.
package shop

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appshop "mcgame-server/internal/application/shop"
	domainauth "mcgame-server/internal/domain/auth"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type limitTestAccountRepo struct {
	acc *domainauth.Account
}

func (r *limitTestAccountRepo) FindByID(_ context.Context, id uuid.UUID) (*domainauth.Account, error) {
	if r.acc != nil && r.acc.ID == id {
		cp := *r.acc
		return &cp, nil
	}
	return nil, errors.New("not found")
}
func (r *limitTestAccountRepo) FindByUsername(_ context.Context, _ string) (*domainauth.Account, error) {
	return nil, nil
}
func (r *limitTestAccountRepo) Create(_ context.Context, _ *domainauth.Account) error { return nil }
func (r *limitTestAccountRepo) Update(_ context.Context, a *domainauth.Account) error {
	cp := *a
	r.acc = &cp
	return nil
}
func (r *limitTestAccountRepo) ExistsByUsername(_ context.Context, _ string) (bool, error) {
	return false, nil
}
func (r *limitTestAccountRepo) UpdateLastLogin(_ context.Context, _ uuid.UUID) error { return nil }

type limitTestCharRepo struct {
	char *domainchar.Character
}

func (r *limitTestCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	if r.char != nil && r.char.ID == id {
		cp := *r.char
		return &cp, nil
	}
	return nil, errors.New("not found")
}
func (r *limitTestCharRepo) FindByAccountID(_ context.Context, _ uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *limitTestCharRepo) FindByMapID(_ context.Context, _ int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *limitTestCharRepo) FindByName(_ context.Context, _ string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *limitTestCharRepo) Create(_ context.Context, _ *domainchar.Character) error { return nil }
func (r *limitTestCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	cp := *c
	r.char = &cp
	return nil
}
func (r *limitTestCharRepo) Delete(_ context.Context, _ int64) error { return nil }
func (r *limitTestCharRepo) ExistsByName(_ context.Context, _ string) (bool, error) {
	return false, nil
}
func (r *limitTestCharRepo) UpdatePosition(_ context.Context, _ int64, _ domainchar.Position) error {
	return nil
}
func (r *limitTestCharRepo) UpdateStats(_ context.Context, _ int64, _, _, _ int) error { return nil }
func (r *limitTestCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type limitTestItemRepo struct {
	nextID int64
	items  map[int64]*domainitem.Item
}

func (r *limitTestItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	it, ok := r.items[id]
	if !ok {
		return nil, pkgerrors.ErrItemNotFound
	}
	cp := *it
	return &cp, nil
}
func (r *limitTestItemRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == charID {
			cp := *it
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *limitTestItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st {
			cp := *it
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *limitTestItemRepo) FindBySlot(_ context.Context, charID int64, st domainitem.SlotType, idx int) (*domainitem.Item, error) {
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st && it.SlotIndex == idx {
			cp := *it
			return &cp, nil
		}
	}
	return nil, pkgerrors.ErrItemNotFound
}
func (r *limitTestItemRepo) FindEquipped(_ context.Context, _ int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *limitTestItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.nextID++
	cp := *it
	cp.ID = r.nextID
	r.items[cp.ID] = &cp
	it.ID = cp.ID
	return nil
}
func (r *limitTestItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	cp := *it
	r.items[it.ID] = &cp
	return nil
}
func (r *limitTestItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *limitTestItemRepo) DeleteByCharacterID(_ context.Context, _ int64) error { return nil }
func (r *limitTestItemRepo) MoveItem(_ context.Context, _ int64, _ domainitem.SlotType, _ int) error {
	return nil
}
func (r *limitTestItemRepo) UpdateStack(_ context.Context, id int64, stack int) error {
	r.items[id].StackCount = stack
	return nil
}
func (r *limitTestItemRepo) FindFirstEmptySlot(_ context.Context, charID int64, st domainitem.SlotType, maxSlots int) (int, error) {
	used := make(map[int]struct{})
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st {
			used[it.SlotIndex] = struct{}{}
		}
	}
	for i := 0; i < maxSlots; i++ {
		if _, ok := used[i]; !ok {
			return i, nil
		}
	}
	return -1, errors.New("full")
}
func (r *limitTestItemRepo) CountBySlotType(_ context.Context, _ int64, _ domainitem.SlotType) (int, error) {
	return len(r.items), nil
}

type limitTestGDRepo struct {
	tables map[string][]json.RawMessage
}

func (r *limitTestGDRepo) GetByTableAndID(_ context.Context, _ string, _ int) (json.RawMessage, error) {
	return nil, errors.New("na")
}
func (r *limitTestGDRepo) GetAllByTable(_ context.Context, t string) ([]json.RawMessage, error) {
	return r.tables[t], nil
}
func (r *limitTestGDRepo) Upsert(_ context.Context, _ string, _ int, _ json.RawMessage) error {
	return nil
}
func (r *limitTestGDRepo) UpsertBatch(_ context.Context, _ string, _ []gamedata.Record) error {
	return nil
}
func (r *limitTestGDRepo) DeleteByTableAndID(_ context.Context, _ string, _ int) error { return nil }
func (r *limitTestGDRepo) DeleteAllByTable(_ context.Context, _ string) error          { return nil }
func (r *limitTestGDRepo) CountByTable(_ context.Context, _ string) (int, error)       { return 0, nil }
func (r *limitTestGDRepo) GetTableNames(_ context.Context) ([]string, error) {
	return []string{models.TableShopSlot, models.TableItemTemplate}, nil
}

func TestLimitExchangeHandlers(t *testing.T) {
	accID := uuid.New()
	accRepo := &limitTestAccountRepo{acc: &domainauth.Account{ID: accID, Gold: 100}}
	charRepo := &limitTestCharRepo{char: &domainchar.Character{ID: 1, Gold: 50, GoldBind: 0, BagSlots: 30}}
	itemRepo := &limitTestItemRepo{
		nextID: 1,
		items: map[int64]*domainitem.Item{
			1: {ID: 1, CharacterID: 1, TemplateID: 7001, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 4},
		},
	}

	gd := gamedata.NewManager(&limitTestGDRepo{
		tables: map[string][]json.RawMessage{
			models.TableShopSlot: {
				json.RawMessage(`{"id":500,"sid":36,"item_id":7002,"type":29,"gold":5,"money":0,"amount":10,"st":3}`),
			},
			models.TableItemTemplate: {
				json.RawMessage(`{"id":7001,"name":"Old Ruby","kind":9,"type":3}`),
				json.RawMessage(`{"id":7002,"name":"New Sapphire","kind":9,"type":3,"stack_max":99}`),
			},
		},
	}, zap.NewNop())
	if err := gd.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}

	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)

	svc := appshop.NewService()
	svc.SetCharacterRepository(charRepo)
	svc.SetGameDataManager(gd)
	svc.SetItemService(itemSvc)

	h := NewHandler(zap.NewNop(), svc)
	h.SetAccountRepository(accRepo)
	h.SetGameDataManager(gd)

	rpcCtx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "1", AccountID: accID.String()}

	ltRes, err := h.GetLimitTimeShop(rpcCtx, nil)
	if err != nil {
		t.Fatalf("GetLimitTimeShop: %v", err)
	}
	if len(ltRes.(map[string]interface{})) != 1 {
		t.Fatalf("expected 1 limited-time slot, got %+v", ltRes)
	}

	okEx, err := h.ExchangeAwardToGoldBind(rpcCtx, []interface{}{float64(3)})
	if err != nil || okEx != true {
		t.Fatalf("ExchangeAwardToGoldBind: res=%v err=%v", okEx, err)
	}
	if accRepo.acc.Gold != 70 || charRepo.char.GoldBind != 3 {
		t.Fatalf("unexpected balances after exchange: accGold=%d goldBind=%d", accRepo.acc.Gold, charRepo.char.GoldBind)
	}

	pmRes, err := h.PMCertExchange(rpcCtx, []interface{}{float64(2), float64(1)})
	if err != nil {
		t.Fatalf("PMCertExchange: %v", err)
	}
	pmMap := pmRes.(map[string]interface{})
	if pmMap["nExp"] != float64(1000) || pmMap["daysLeft"] != 30 || pmMap["pmLevel"] != 2 || charRepo.char.Gold != 40 {
		t.Fatalf("unexpected PMCertExchange payload=%+v gold=%d", pmMap, charRepo.char.Gold)
	}

	sid := itemRepo.items[1].CalculateSID()
	jewelRes, err := h.PMJewelExchage(rpcCtx, []interface{}{float64(sid), float64(7002)})
	if err != nil {
		t.Fatalf("PMJewelExchage: %v", err)
	}
	jMap := jewelRes.(map[string]interface{})
	if jMap["flag"] != true || jMap["finalNum"] != 4 || jMap["finalNme"] != "New Sapphire" {
		t.Fatalf("unexpected PMJewelExchage payload (finalNme typo must be kept): %+v", jMap)
	}
}
