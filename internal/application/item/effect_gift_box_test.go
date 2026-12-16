// Unit tests for Vietnamese gift box pet and item choice parsing.
package item

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type giftBoxTestGameDataRepo struct {
	tables map[string][]json.RawMessage
}

func (r *giftBoxTestGameDataRepo) GetByTableAndID(ctx context.Context, tableName string, recordID int) (json.RawMessage, error) {
	return nil, errors.New("not found")
}

func (r *giftBoxTestGameDataRepo) GetAllByTable(ctx context.Context, tableName string) ([]json.RawMessage, error) {
	return r.tables[tableName], nil
}

func (r *giftBoxTestGameDataRepo) Upsert(ctx context.Context, tableName string, recordID int, data json.RawMessage) error {
	return nil
}

func (r *giftBoxTestGameDataRepo) UpsertBatch(ctx context.Context, tableName string, records []gamedata.Record) error {
	return nil
}

func (r *giftBoxTestGameDataRepo) DeleteByTableAndID(ctx context.Context, tableName string, recordID int) error {
	return nil
}

func (r *giftBoxTestGameDataRepo) DeleteAllByTable(ctx context.Context, tableName string) error {
	return nil
}

func (r *giftBoxTestGameDataRepo) CountByTable(ctx context.Context, tableName string) (int, error) {
	return len(r.tables[tableName]), nil
}

func (r *giftBoxTestGameDataRepo) GetTableNames(ctx context.Context) ([]string, error) {
	names := make([]string, 0, len(r.tables))
	for name := range r.tables {
		names = append(names, name)
	}
	return names, nil
}

func mustNewGiftBoxGameDataManager(t *testing.T, rawTables map[string][]string) *gamedata.Manager {
	t.Helper()
	tables := make(map[string][]json.RawMessage, len(rawTables))
	for name, rows := range rawTables {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			raw = append(raw, json.RawMessage(row))
		}
		tables[name] = raw
	}
	mgr := gamedata.NewManager(&giftBoxTestGameDataRepo{tables: tables}, zap.NewNop())
	if err := mgr.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	return mgr
}

func TestGiftBoxEffectHandler_GenericPetBox6050(t *testing.T) {
	creatures := make([]string, 0, len(preferredPetGiftBoxCIDs))
	for i, cid := range preferredPetGiftBoxCIDs {
		creatures = append(creatures, fmt.Sprintf(`{"id":%d,"name":"Pet %d","grow_base":1.5,"show_able":1,"icon_code":3060100100020,"res_code":2060100100020,"q_level":3}`, cid, i+1))
	}
	mgr := mustNewGiftBoxGameDataManager(t, map[string][]string{
		"TBL_CREATURE": creatures,
		"TBL_ITEM_TEMPLATE": {
			`{"id":3014,"name":"Nội Đơn Tinh Linh","type":507,"use_type":1,"color":4}`,
			`{"id":3847,"name":"Túi Quà Pet Cam","type":550,"use_type":1,"description":"Chọn nhận 1 pet Pet 1 phẩm chất cam 2.5"}`,
		},
	})
	handler := &giftBoxEffectHandler{gameData: mgr}
	tpl := &models.ItemTemplateTemplate{
		ID:          6050,
		Name:        "Túi Quà Pet Siêu Cấp",
		Type:        550,
		UseType:     1,
		Description: "Chứa 12 pet lam (tự chọn 1 loại) và 1 Nội Đơn Tinh Linh",
	}

	if !handler.CanHandle(tpl) {
		t.Fatalf("CanHandle(6050) = false, want true")
	}

	res, err := handler.Apply(context.Background(), nil, character.NewCharacter(uuid.New(), "tester", 1, 0), &domainitem.Item{ID: 1, TemplateID: 6050}, tpl)
	if err != nil {
		t.Fatalf("Apply(6050) error = %v", err)
	}
	if res.GiftBox == nil || len(res.GiftBox.Choices) != len(preferredPetGiftBoxCIDs)-1 {
		t.Fatalf("choices len = %d, want %d", len(res.GiftBox.Choices), len(preferredPetGiftBoxCIDs)-1)
	}
	for _, ch := range res.GiftBox.Choices {
		if ch.TableType != 12 || ch.Quality != 15 {
			t.Fatalf("unexpected choice %+v, want TableType=12 Quality=15", ch)
		}
		if ch.ID == preferredPetGiftBoxCIDs[0] {
			t.Fatalf("expected covered pet %d to be excluded from 6050", preferredPetGiftBoxCIDs[0])
		}
	}
}

func TestGiftBoxEffectHandler_NamedVietnamesePetBox(t *testing.T) {
	mgr := mustNewGiftBoxGameDataManager(t, map[string][]string{
		"TBL_CREATURE": {
			`{"id":903,"name":"Thỏ Baby","grow_base":1.9}`,
			`{"id":776,"name":"Momo","grow_base":1.9}`,
			`{"id":876,"name":"Nhím Xanh","grow_base":1.9}`,
		},
	})
	handler := &giftBoxEffectHandler{gameData: mgr}
	tpl := &models.ItemTemplateTemplate{
		ID:          2841,
		Name:        "Túi Pet Tím",
		Type:        550,
		UseType:     1,
		Description: "Chứa 3 pet 1.9 gồm Thỏ Baby, Momo, Nhím Xanh. Có thể chọn nhận 1 trong 3",
	}

	res, err := handler.Apply(context.Background(), nil, character.NewCharacter(uuid.New(), "tester", 1, 0), &domainitem.Item{ID: 2, TemplateID: 2841}, tpl)
	if err != nil {
		t.Fatalf("Apply(2841) error = %v", err)
	}
	if res.GiftBox == nil || len(res.GiftBox.Choices) != 3 {
		t.Fatalf("choices len = %d, want 3", len(res.GiftBox.Choices))
	}
}

func TestGiftBoxEffectHandler_ItemChooseBox(t *testing.T) {
	mgr := mustNewGiftBoxGameDataManager(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":3962,"name":"Túi Quà Sắc Cam","type":550,"use_type":1}`,
			`{"id":4001,"name":"Túi Quà Cánh Cam","type":550,"use_type":1,"color":4}`,
			`{"id":4002,"name":"Túi Quà Pet Cam","type":550,"use_type":1,"color":4}`,
		},
	})
	handler := &giftBoxEffectHandler{gameData: mgr}
	tpl := &models.ItemTemplateTemplate{
		ID:          3962,
		Name:        "Túi Quà Sắc Cam",
		Type:        550,
		UseType:     1,
		Description: "Chọn nhận 1 Túi Quà Cánh Cam hoặc 1 Túi Quà Pet Cam",
	}

	res, err := handler.Apply(context.Background(), nil, character.NewCharacter(uuid.New(), "tester", 1, 0), &domainitem.Item{ID: 3, TemplateID: 3962}, tpl)
	if err != nil {
		t.Fatalf("Apply(3962) error = %v", err)
	}
	if res.GiftBox == nil || len(res.GiftBox.Choices) != 2 {
		t.Fatalf("choices len = %d, want 2", len(res.GiftBox.Choices))
	}
	for _, ch := range res.GiftBox.Choices {
		if ch.TableType != 29 {
			t.Fatalf("unexpected TableType = %d, want 29", ch.TableType)
		}
	}
}

func TestGiftBoxEffectHandler_UnknownNonPetReturnsCannotUseItem(t *testing.T) {
	mgr := mustNewGiftBoxGameDataManager(t, map[string][]string{})
	handler := &giftBoxEffectHandler{gameData: mgr}
	tpl := &models.ItemTemplateTemplate{
		ID:          9999,
		Name:        "Túi Quà Lạ",
		Type:        550,
		UseType:     1,
		Description: "Chọn nhận 1 vật phẩm bí ẩn không tồn tại",
	}

	_, err := handler.Apply(context.Background(), nil, character.NewCharacter(uuid.New(), "tester", 1, 0), &domainitem.Item{ID: 4, TemplateID: 9999}, tpl)
	if !errors.Is(err, pkgerrors.ErrCannotUseItem) {
		t.Fatalf("err = %v, want ErrCannotUseItem", err)
	}
}

func TestGiftBoxEffectHandler_SuperBox6050ExcludesMapAndDungeonCreatures(t *testing.T) {
	mgr := mustNewGiftBoxGameDataManager(t, map[string][]string{
		"TBL_CREATURE": {
			`{"id":10,"name":"Quai Map","grow_base":0.8,"show_able":-1,"catchable":1,"use_lv":10,"q_level":1}`,
			`{"id":11,"name":"Quai Phu Ban","grow_base":0.8,"show_able":1,"use_lv":50,"q_level":3}`,
			`{"id":12,"name":"Quai NPC","grow_base":0.8,"show_able":1,"use_lv":50,"q_level":3}`,
			`{"id":13,"name":"Pet Dac Biet","grow_base":0.8,"show_able":1,"use_lv":50,"q_level":3}`,
		},
		"TBL_MAP_CREATURE": {
			`{"id":1,"mid":100,"cid":10}`,
			`{"id":2,"mid":101,"cid":11}`,
		},
		"TBL_NPC_CREATURE": {
			`{"id":1,"nid":200,"cid":12}`,
		},
	})
	handler := &giftBoxEffectHandler{gameData: mgr}
	tpl := &models.ItemTemplateTemplate{
		ID:          6050,
		Name:        "Túi Quà Pet Siêu Cấp",
		Type:        550,
		UseType:     1,
		Description: "Chứa 12 pet lam (tự chọn 1 loại) và 1 Nội Đơn Tinh Linh",
	}

	res, err := handler.Apply(context.Background(), nil, character.NewCharacter(uuid.New(), "tester", 1, 0), &domainitem.Item{ID: 5, TemplateID: 6050}, tpl)
	if err != nil {
		t.Fatalf("Apply(6050) error = %v", err)
	}
	if res.GiftBox == nil || len(res.GiftBox.Choices) != 1 || res.GiftBox.Choices[0].ID != 13 {
		t.Fatalf("expected only special pet [13], got %+v", res.GiftBox)
	}
}

func TestQuestItemGenericGiftBoxFallback(t *testing.T) {
	mgr := mustNewGiftBoxGameDataManager(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":6483,"name":"Gói Quà VIP Đặc Quyền 18-10 (1 Sao)","type":550,"use_type":1,"description":"Gói quà VIP đặc quyền"}`,
		},
	})
	svc := NewService(nil, nil)
	svc.SetGameDataManager(mgr)
	h := &questItemEffectHandler{
		gameData:       mgr,
		giftBoxHandler: &giftBoxEffectHandler{gameData: mgr},
		awardHandler:   &awardEffectHandler{gameData: mgr, itemService: svc},
		petBagHandler:  &petBagEffectHandler{service: svc},
		service:        svc,
	}
	char := character.NewCharacter(uuid.New(), "tester", 1, 0)
	tpl := &models.ItemTemplateTemplate{ID: 6483, Name: "Gói Quà VIP Đặc Quyền 18-10 (1 Sao)", Type: 550, UseType: 1}
	res, err := h.Apply(context.Background(), nil, char, &domainitem.Item{ID: 1, TemplateID: 6483}, tpl)
	if err != nil {
		t.Fatalf("Apply(6483) error = %v", err)
	}
	if !res.ConsumeItem || len(res.GrantedCurrencies) == 0 || res.Message == "" {
		t.Fatalf("expected fallback reward for generic VIP box, got %+v", res)
	}
}
