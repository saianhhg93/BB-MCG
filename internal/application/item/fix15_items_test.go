// Unit tests verifying FIX_15 special item handlers, title medals, and choose-mode awards.
package item

import (
	"context"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestFix15_SpecialItems_Certs_SpouseTeleport_Titles_And_ChooseMode(t *testing.T) {
	logger := zap.NewNop()
	repo := newItemServiceTestRepo()
	svc := NewService(repo, logger)

	mgr := mustNewGiftBoxGameDataManager(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":766,"name":"Liêu Vân Sơ Cấp Chứng Nhận","type":550,"use_type":1,"description":"Chứng nhận thăng cấp của Liêu Vân tộc, chứng minh bạn đủ tư cách thăng cấp Nhạc công sơ cấp."}`,
			`{"id":1311,"name":"Hình Ảnh Bất Ly","type":550,"use_type":1,"description":"Sau khi dùng sẽ lập tức được dịch chuyển đến bên cạnh người yêu"}`,
			`{"id":1498,"name":"Bao Thăng Cấp Cuồng Loạn","type":550,"use_type":1}`,
			`{"id":1140,"name":"Sách Tăng 3 Lần EXP (1 Giờ)","type":500,"use_type":1}`,
			`{"id":329,"name":"Sách Gặp Địch Điên Cuồng (1 giờ)","type":500,"use_type":1}`,
			`{"id":128,"name":"Sách Dịch Chuyển Mật Đạo","type":500,"use_type":1}`,
			`{"id":3179,"name":"Điểm Thưởng Lễ (nhỏ)","type":550,"use_type":1}`,
			`{"id":3182,"name":"Kim Lễ (nhỏ)","type":550,"use_type":1}`,
			`{"id":4184,"name":"Phần Thưởng Xếp Hạng","type":550,"use_type":1}`,
			`{"id":1367,"name":"Sách Huấn Luyện Pet Cao Cấp","type":550,"use_type":4}`,
			`{"id":964,"name":"Thuốc Tăng Trưởng Pet Loại C","type":501,"use_type":2}`,
			`{"id":4984,"name":"Túi Quà Đặc Quyền Đá Tẩy Luyện","type":550,"use_type":1}`,
			`{"id":3740,"name":"Đá Tẩy Luyện","type":503,"use_type":4}`,
			`{"id":1869,"name":"Huy Chương Cao Quý","type":550,"use_type":1}`,
			`{"id":2945,"name":"Huy Chương Vị Cứu Tinh Đông Huyền","type":550,"use_type":1}`,
			`{"id":3572,"name":"Huy chương “Đôi Cánh Gà Tây”","type":550,"use_type":1}`,
			`{"id":3376,"name":"Túi Quà Cánh Xanh Dương","type":550,"use_type":1}`,
		},
		"TBL_EQUIPT_TEMPLATE": {
			`{"id":1676,"name":"Cánh Thiên Sứ","type":1300}`,
			`{"id":1677,"name":"Cánh Ác Ma","type":1300}`,
		},
		"TBL_TITLE": {
			`{"id":13,"n":"Vị Cứu Tinh Đông Huyền"}`,
			`{"id":65,"n":"Nam Tước Vô Ưu"}`,
			`{"id":204,"n":"Đôi Cánh Gà Tây"}`,
		},
		"TBL_ITEM_AWARD": {
			`{"id":1,"item_id":1498,"award_id":1140,"type":29,"count":3,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":2,"item_id":1498,"award_id":329,"type":29,"count":3,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":3,"item_id":1498,"award_id":128,"type":29,"count":2,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":4,"item_id":3179,"award_id":223,"type":35,"count":10,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":5,"item_id":3182,"award_id":1,"type":30,"count":100,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":6,"item_id":4184,"award_id":1367,"type":29,"count":5,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":7,"item_id":4184,"award_id":964,"type":29,"count":3,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":8,"item_id":4184,"award_id":4,"type":30,"count":500,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":9,"item_id":4984,"award_id":3740,"type":29,"count":30,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":10,"item_id":1869,"award_id":65,"type":33,"count":1,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":11,"item_id":2945,"award_id":13,"type":33,"count":1,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":12,"item_id":3572,"award_id":204,"type":33,"count":1,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":13,"item_id":3376,"award_id":1676,"type":19,"count":1,"rate":100,"quality":11,"payload":{"choose":true}}`,
			`{"id":14,"item_id":3376,"award_id":1677,"type":19,"count":1,"rate":100,"quality":11,"payload":{"choose":true}}`,
		},
	})
	svc.SetGameDataManager(mgr)
	titleSvc := &fakeTitleGrantService{}
	svc.SetTitleService(titleSvc)

	char := character.NewCharacter(uuid.New(), "tester", 2, 0)
	char.ID = 1

	useItem := func(slotID int64, tplID int) map[string]interface{} {
		repo.items[slotID] = &domainitem.Item{
			ID:          slotID,
			CharacterID: 1,
			TemplateID:  tplID,
			ItemType:    domainitem.ItemTypeConsumable,
			SlotType:    domainitem.SlotTypeBag,
			SlotIndex:   int(slotID),
			StackCount:  1,
		}
		_, res, err := svc.UseItem(context.Background(), char, slotID, nil)
		if err != nil {
			t.Fatalf("UseItem(%d) error = %v", tplID, err)
		}
		return res
	}

	resCert := useItem(1, 766)
	if resCert["system_say"] == nil || repo.items[1] == nil {
		t.Fatalf("expected friendly system_say and non-consumed cert, got %#v", resCert)
	}

	resTeleport := useItem(2, 1311)
	if resTeleport["system_say"] == nil || repo.items[2] == nil {
		t.Fatalf("expected friendly system_say for 1311, got %#v", resTeleport)
	}

	res1498 := useItem(3, 1498)
	if granted, ok := res1498["granted_items"].([]*GrantedItemResult); !ok || len(granted) != 3 {
		t.Fatalf("expected 3 item grants from 1498, got %#v", res1498["granted_items"])
	}

	useItem(4, 3179)
	if char.ExPoint != 10 {
		t.Fatalf("expected ExPoint=10, got %d", char.ExPoint)
	}

	prevGold := char.Gold
	useItem(5, 3182)
	if char.Gold != prevGold+100 {
		t.Fatalf("expected Gold=%d, got %d", prevGold+100, char.Gold)
	}

	useItem(6, 4184)
	if char.GoldBind != 500 {
		t.Fatalf("expected GoldBind=500, got %d", char.GoldBind)
	}

	res4984 := useItem(7, 4984)
	if granted, ok := res4984["granted_items"].([]*GrantedItemResult); !ok || len(granted) != 1 || granted[0].Count != 30 {
		t.Fatalf("expected 30x 3740 from 4984, got %#v", res4984["granted_items"])
	}

	useItem(8, 1869)
	if titleSvc.grantedID != 65 {
		t.Fatalf("expected title 65, got %d", titleSvc.grantedID)
	}
	useItem(9, 2945)
	if titleSvc.grantedID != 13 {
		t.Fatalf("expected title 13, got %d", titleSvc.grantedID)
	}
	useItem(10, 3572)
	if titleSvc.grantedID != 204 {
		t.Fatalf("expected title 204, got %d", titleSvc.grantedID)
	}

	res3376 := useItem(11, 3376)
	gb, ok := res3376["gift_box"].(*GiftBoxData)
	if !ok || gb == nil || len(gb.Choices) != 2 || repo.items[11] == nil {
		t.Fatalf("expected MultiItemPanel GiftBoxData with 2 choices and non-consumed item, got %#v", res3376)
	}
}
