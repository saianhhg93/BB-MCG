package item

import (
	"context"
	"encoding/json"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestGiftBoxAudit_SuperSkill3239AndCategoryChooseBoxes(t *testing.T) {
	mgr := mustNewGiftBoxGameDataManager(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":434,"name":"Yếu Quyết Hệ Máy Sơ Cấp","type":506,"use_type":1,"color":0}`,
			`{"id":435,"name":"Yếu Quyết Hệ Dã Thú Sơ Cấp","type":506,"use_type":1,"color":0}`,
			`{"id":436,"name":"Yếu Quyết Hệ Người Sơ Cấp","type":506,"use_type":1,"color":0}`,
			`{"id":437,"name":"Yếu Quyết Hệ Long Sơ Cấp","type":506,"use_type":1,"color":0}`,
			`{"id":802,"name":"Yếu Quyết Hệ Thực Vật Sơ Cấp","type":506,"use_type":1,"color":0}`,
			`{"id":804,"name":"Yếu Quyết Hệ Ác Ma Sơ Cấp","type":506,"use_type":1,"color":0}`,
			`{"id":3216,"name":"Thụ Bì Ngoại Sáo Siêu Cấp","type":506,"use_type":1,"color":4}`,
			`{"id":3217,"name":"Trí Tuệ Thiên Nhiên Siêu Cấp","type":506,"use_type":1,"color":4}`,
			`{"id":3218,"name":"Thú Tính Tỉnh Ngộ Siêu Cấp","type":506,"use_type":1,"color":4}`,
			`{"id":3219,"name":"Cổ Long Chi Hồn Siêu Cấp","type":506,"use_type":1,"color":4}`,
			`{"id":3220,"name":"Ngạnh Xác Hóa Siêu Cấp","type":506,"use_type":1,"color":4}`,
			`{"id":3221,"name":"Vẻ Ngoài Yếu Ớt Siêu Cấp","type":506,"use_type":1,"color":4}`,
			`{"id":3222,"name":"Tinh Thần Tập Trung Siêu Cấp","type":506,"use_type":1,"color":4}`,
			`{"id":3223,"name":"Trực Giác Dã Thú Siêu Cấp","type":506,"use_type":1,"color":4}`,
			`{"id":3224,"name":"Báo Chi Tấn Tiệp Siêu Cấp","type":506,"use_type":1,"color":4}`,
			`{"id":3225,"name":"Vỏ Ngoài Phóng Điện Siêu Cấp","type":506,"use_type":1,"color":4}`,
			`{"id":3226,"name":"Long Lân Chi Giáp Siêu Cấp","type":506,"use_type":1,"color":4}`,
			`{"id":275,"name":"Tẩy Tủy Đan Sức Mạnh","type":507,"use_type":4,"color":2}`,
			`{"id":55,"name":"Thượng Hạng Mệnh Thạch","type":503,"use_type":4,"color":3}`,
			`{"id":5605,"name":"Ma Tâm (Tinh Cầu Hắc Diệu) [Đỏ]","type":550,"use_type":4,"color":5}`,
			`{"id":6306,"name":"Bí Điển Thần Binh Cấp 1","type":550,"use_type":4,"color":3}`,
			`{"id":3239,"name":"Túi Quà Ma Thú Yếu Quyết Siêu Cấp","type":550,"use_type":1,"color":3,"description":"Chứa 11 Sách Kỹ Năng Pet Cao Cấp, có thể chọn 1 trong 11 cái để nhận"}`,
			`{"id":6831,"name":"Túi Quà Yếu Quyết Ma Thú Sơ Cấp","type":550,"use_type":1,"color":3,"description":"Mở chọn nhận 1 trong các yếu quyết sơ cấp"}`,
			`{"id":4890,"name":"Túi Quà Tẩy Tủy Đan","type":550,"use_type":1,"color":-1,"description":"Chọn nhận 1 trong các loại Tẩy Tủy Đan"}`,
			`{"id":4891,"name":"Túi Quà Bảo Thạch Thượng Hạng","type":550,"use_type":1,"color":-1,"description":"Chọn nhận 1 trong các loại Bảo Thạch Thượng Hạng"}`,
			`{"id":5885,"name":"Bảo Rương Tự Chọn Ma Tâm Đỏ","type":550,"use_type":1,"color":-1,"description":"Tự chọn nhận 1 trong những Ma Tâm Đỏ"}`,
			`{"id":6438,"name":"Túi Tự Chọn Bí Điển Thần Binh【Tốn Phí】","type":550,"use_type":1,"color":-1,"description":"Có thể chọn 1 Bí Điển 3 sao"}`,
			`{"id":3846,"name":"Túi Quà Cánh Cam","type":550,"use_type":1,"color":-1,"description":"Chọn nhận 1 Cánh Ác Ma phẩm chất cam"}`,
			`{"id":4887,"name":"Túi Doraemon","type":550,"use_type":1,"color":4,"description":"Mở chọn nhận 1 loại bảo vật bên trong"}`,
		},
		"TBL_EQUIPT_TEMPLATE": {
			`{"id":1676,"name":"Cánh Thiên Sứ","type":1300}`,
			`{"id":1677,"name":"Cánh Ác Ma","type":1300}`,
		},
	})

	handler := &giftBoxEffectHandler{gameData: mgr}
	char := character.NewCharacter(uuid.New(), "tester", 1, 0)

	cases := []struct {
		id       int
		wantMin  int
		wantMax  int
		wantType int
		wantID   int
	}{
		{3239, 11, 11, 29, 3216},
		{6831, 6, 6, 29, 434},
		{4890, 1, 5, 29, 275},
		{4891, 1, 5, 29, 55},
		{5885, 1, 5, 29, 5605},
		{6438, 1, 5, 29, 6306},
		{3846, 2, 16, 19, 1676},
		{4887, 1, 15, 29, 55},
	}

	for _, tc := range cases {
		tpl := mgr.GetItem(tc.id)
		if !handler.CanHandle(tpl) {
			t.Fatalf("giftBoxEffectHandler.CanHandle(%d %s) = false, want true", tc.id, tpl.Name)
		}
		res, err := handler.Apply(context.Background(), nil, char, &domainitem.Item{ID: int64(tc.id), TemplateID: tc.id}, tpl)
		if err != nil {
			t.Fatalf("Apply(%d %s) error = %v", tc.id, tpl.Name, err)
		}
		if res.GiftBox == nil || len(res.GiftBox.Choices) < tc.wantMin || len(res.GiftBox.Choices) > tc.wantMax {
			t.Fatalf("Apply(%d %s) choices len = %d, want [%d..%d]", tc.id, tpl.Name, len(res.GiftBox.Choices), tc.wantMin, tc.wantMax)
		}
		found := false
		for _, c := range res.GiftBox.Choices {
			if c.TableType == tc.wantType && c.ID == tc.wantID {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("Apply(%d %s) missing expected choice (%d:%d) in %+v", tc.id, tpl.Name, tc.wantType, tc.wantID, res.GiftBox.Choices)
		}
	}
}

func TestGiftBoxAudit_ExplicitMultiBundleNotHijackedAnd846_847Accurate(t *testing.T) {
	logger := zap.NewNop()
	repo := newItemServiceTestRepo()
	svc := NewService(repo, logger)

	mgr := gamedata.NewManager(&giftBoxTestGameDataRepo{
		tables: map[string][]json.RawMessage{
			"TBL_ITEM_TEMPLATE": {
				json.RawMessage(`{"id":846,"name":"Túi Quà Ma Thú Yếu Quyết","type":550,"use_type":1,"color":3,"description":"Chứa ngẫu nhiên các loại Ma thú yếu quyết"}`),
				json.RawMessage(`{"id":847,"name":"Túi Quà Bảo Vật Thần Kỳ","type":550,"use_type":1,"color":3,"description":"Bên trong chứa rất nhiều bảo vật thần kỳ"}`),
				json.RawMessage(`{"id":434,"name":"Yếu Quyết Hệ Máy Sơ Cấp","type":506,"use_type":1,"color":0}`),
				json.RawMessage(`{"id":55,"name":"Thượng Hạng Mệnh Thạch","type":503,"use_type":4,"color":3}`),
				json.RawMessage(`{"id":6740,"name":"Túi Quà Gặp Gỡ Cầu Ô Thước 2021","type":550,"use_type":1,"description":"Mở có thể nhận: Tinh Hồn Linh Giáp*24, Túi Quà Tân Huy Chương*1"}`),
				json.RawMessage(`{"id":2335,"name":"Tinh Hồn Linh Giáp","type":513,"use_type":4,"color":4}`),
				json.RawMessage(`{"id":4963,"name":"Túi Quà Tân Huy Chương","type":550,"use_type":1,"color":3}`),
			},
			"TBL_ITEM_AWARD": {
				json.RawMessage(`{"id":1001,"item_id":846,"award_id":434,"type":29,"count":1,"rate":2000}`),
				json.RawMessage(`{"id":1002,"item_id":847,"award_id":55,"type":29,"count":3,"rate":10000}`),
				json.RawMessage(`{"id":1003,"item_id":6740,"award_id":2335,"type":29,"count":24,"rate":100,"payload":{"guaranteed":true}}`),
				json.RawMessage(`{"id":1004,"item_id":6740,"award_id":4963,"type":29,"count":1,"rate":100,"payload":{"guaranteed":true}}`),
			},
		},
	}, logger)
	if err := mgr.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	svc.SetGameDataManager(mgr)

	if svc.typeHandlers[550].(*questItemEffectHandler).giftBoxHandler.CanHandle(mgr.GetItem(6740)) {
		t.Fatalf("expected multi-item bundle 6740 NOT to be hijacked by giftBoxEffectHandler")
	}

	char := character.NewCharacter(uuid.New(), "tester", 1, 0)
	char.ID = 1

	for idx, tc := range []struct {
		tplID    int
		wantItem int
		wantCnt  int
	}{
		{846, 434, 1},
		{847, 55, 3},
	} {
		it := &domainitem.Item{
			ID:          int64(100 + idx),
			CharacterID: 1,
			TemplateID:  tc.tplID,
			ItemType:    domainitem.ItemTypeConsumable,
			SlotType:    domainitem.SlotTypeBag,
			SlotIndex:   idx,
			StackCount:  1,
		}
		repo.items[it.ID] = it
		_, res, err := svc.UseItem(context.Background(), char, it.ID, nil)
		if err != nil {
			t.Fatalf("UseItem(%d) error = %v", tc.tplID, err)
		}
		granted, ok := res["granted_items"].([]*GrantedItemResult)
		if !ok || len(granted) != 1 || granted[0].Item.TemplateID != tc.wantItem || granted[0].Count != tc.wantCnt {
			t.Fatalf("UseItem(%d) granted = %+v, want template=%d count=%d", tc.tplID, granted, tc.wantItem, tc.wantCnt)
		}
	}

	bundleItem := &domainitem.Item{
		ID:          102,
		CharacterID: 1,
		TemplateID:  6740,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   2,
		StackCount:  1,
	}
	repo.items[bundleItem.ID] = bundleItem
	_, res, err := svc.UseItem(context.Background(), char, bundleItem.ID, nil)
	if err != nil {
		t.Fatalf("UseItem(6740) error = %v", err)
	}
	granted, _ := res["granted_items"].([]*GrantedItemResult)
	if len(granted) != 2 {
		t.Fatalf("UseItem(6740) granted len = %d, want 2 guaranteed items", len(granted))
	}
}

func TestMainUnusedModelCheck(t *testing.T) {
	var _ *models.EquiptTemplateTemplate
}
