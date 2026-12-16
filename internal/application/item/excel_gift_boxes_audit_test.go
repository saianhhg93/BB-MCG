// Unit and batch audit tests verifying all 212 Excel-synced gift boxes and FIX_14 mechanics.
package item

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestExcelGiftBoxes_BoundCurrency_BattlePoint_Titles_ClassFilter_Grades(t *testing.T) {
	logger := zap.NewNop()
	repo := newItemServiceTestRepo()
	svc := NewService(repo, logger)

	mgr := mustNewGiftBoxGameDataManager(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":39,"name":"Huy Chương [Thú Liệp Chi Vương]","type":550,"use_type":1}`,
			`{"id":642,"name":"Hoàng Kim Lễ (Nhỏ)","type":550,"use_type":1}`,
			`{"id":654,"name":"Ngân Phiếu Lễ","type":550,"use_type":1}`,
			`{"id":749,"name":"Huy Chương Chức Nghiệp Sơ Cấp","type":550,"use_type":1}`,
			`{"id":750,"name":"Bàn Địa Sơ Cấp Chứng Nhận","type":550,"use_type":1}`,
			`{"id":756,"name":"Huyền Lâm Sơ Cấp Chứng Nhận","type":550,"use_type":1}`,
			`{"id":757,"name":"Thiên Khung Sơ Cấp Chứng Nhận","type":550,"use_type":1}`,
			`{"id":760,"name":"Linh Vũ Sơ Cấp Chứng Nhận","type":550,"use_type":1}`,
			`{"id":766,"name":"Liêu Vân Sơ Cấp Chứng Nhận","type":550,"use_type":1}`,
			`{"id":991,"name":"Lưu Hỏa Sơ Cấp Chứng Nhận","type":550,"use_type":1}`,
			`{"id":959,"name":"Huy Chương Tân Thủ Vô Địch","type":550,"use_type":1}`,
			`{"id":1083,"name":"Huy Chương Bạc","type":550,"use_type":1}`,
			`{"id":1200,"name":"Túi Nói Chuyện Vui Vẻ","type":550,"use_type":1}`,
			`{"id":719,"name":"Loa","type":550,"use_type":1}`,
			`{"id":1206,"name":"Túi Nguyên Liệu Thường (Nhỏ)","type":550,"use_type":1}`,
			`{"id":1207,"name":"Túi Nguyên Liệu Thường (Trung)","type":550,"use_type":1}`,
			`{"id":1208,"name":"Túi Nguyên Liệu Thường (Lớn)","type":550,"use_type":1}`,
			`{"id":1470,"name":"Túi Quà Gỗ","type":550,"use_type":1}`,
			`{"id":7,"name":"Kim Loại","type":601,"use_type":0,"color":-1}`,
			`{"id":18,"name":"Gỗ","type":602,"use_type":0,"color":-1}`,
			`{"id":1429,"name":"Bảo Rương Trang Bị Bàn Địa","type":550,"use_type":1}`,
			`{"id":1453,"name":"Huy Chương Thiếu Tướng","type":550,"use_type":1}`,
		},
		"TBL_EQUIPT_TEMPLATE": {
			`{"id":170,"name":"Tiểu Mộc Chùy","type":101,"req_class":"|1|"}`,
		},
		"TBL_TITLE": {
			`{"id":15,"n":"Vô Địch Tân Vương"}`,
			`{"id":16,"n":"Thú Liệp Chi Vương"}`,
		},
		"TBL_ITEM_AWARD": {
			`{"id":1,"item_id":642,"award_id":4,"type":30,"count":100,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":2,"item_id":654,"award_id":3,"type":30,"count":100000,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":3,"item_id":1083,"award_id":1,"type":35,"count":200,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":4,"item_id":1453,"award_id":1,"type":35,"count":1000,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":5,"item_id":39,"award_id":16,"type":33,"count":1,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":6,"item_id":959,"award_id":15,"type":33,"count":1,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":7,"item_id":749,"award_id":750,"type":29,"count":1,"rate":100,"quality":0,"payload":{"guaranteed":true,"class_id":1}}`,
			`{"id":8,"item_id":749,"award_id":766,"type":29,"count":1,"rate":100,"quality":0,"payload":{"guaranteed":true,"class_id":2}}`,
			`{"id":9,"item_id":749,"award_id":760,"type":29,"count":1,"rate":100,"quality":0,"payload":{"guaranteed":true,"class_id":3}}`,
			`{"id":10,"item_id":749,"award_id":757,"type":29,"count":1,"rate":100,"quality":0,"payload":{"guaranteed":true,"class_id":4}}`,
			`{"id":11,"item_id":749,"award_id":756,"type":29,"count":1,"rate":100,"quality":0,"payload":{"guaranteed":true,"class_id":5}}`,
			`{"id":12,"item_id":749,"award_id":991,"type":29,"count":1,"rate":100,"quality":0,"payload":{"guaranteed":true,"class_id":6}}`,
			`{"id":13,"item_id":1200,"award_id":719,"type":29,"count":10,"rate":100,"quality":0,"payload":{"guaranteed":true}}`,
			`{"id":14,"item_id":1206,"award_id":7,"type":29,"count":5,"rate":10000,"quality":1,"payload":{}}`,
			`{"id":15,"item_id":1207,"award_id":7,"type":29,"count":5,"rate":10000,"quality":6,"payload":{}}`,
			`{"id":16,"item_id":1208,"award_id":7,"type":29,"count":5,"rate":10000,"quality":11,"payload":{}}`,
			`{"id":17,"item_id":1470,"award_id":18,"type":29,"count":12,"rate":100,"quality":16,"payload":{"guaranteed":true}}`,
			`{"id":18,"item_id":1429,"award_id":170,"type":19,"count":1,"rate":10000,"quality":16,"payload":{}}`,
		},
	})
	svc.SetGameDataManager(mgr)
	titleSvc := &fakeTitleGrantService{}
	svc.SetTitleService(titleSvc)

	char := character.NewCharacter(uuid.New(), "tester", 1, 0)
	char.ID = 1

	useBox := func(slotID int64, tplID int) map[string]interface{} {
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

	useBox(1, 642)
	if char.GoldBind != 100 {
		t.Fatalf("expected GoldBind=100, got %d", char.GoldBind)
	}
	useBox(2, 654)
	if char.MoneyBind != 100000 {
		t.Fatalf("expected MoneyBind=100000, got %d", char.MoneyBind)
	}
	useBox(3, 1083)
	if char.ArenaPoints != 200 {
		t.Fatalf("expected ArenaPoints=200, got %d", char.ArenaPoints)
	}
	useBox(4, 1453)
	if char.ArenaPoints != 1200 {
		t.Fatalf("expected ArenaPoints=1200 after 1453(+1000), got %d", char.ArenaPoints)
	}

	useBox(5, 39)
	if titleSvc.grantedID != 16 {
		t.Fatalf("expected title 16, got %d", titleSvc.grantedID)
	}
	useBox(6, 959)
	if titleSvc.grantedID != 15 {
		t.Fatalf("expected title 15, got %d", titleSvc.grantedID)
	}

	wantClassCert := map[int]int{1: 750, 2: 766, 3: 760, 4: 757, 5: 756, 6: 991}
	for classID, wantCert := range wantClassCert {
		char.ClassID = classID
		res := useBox(int64(10+classID), 749)
		granted, ok := res["granted_items"].([]*GrantedItemResult)
		if !ok || len(granted) != 1 || granted[0].TemplateID != wantCert {
			t.Fatalf("class %d expected cert %d, got %+v", classID, wantCert, res["granted_items"])
		}
	}
	char.ClassID = 1

	res1200 := useBox(20, 1200)
	if granted, ok := res1200["granted_items"].([]*GrantedItemResult); !ok || len(granted) != 1 || granted[0].TemplateID != 719 || granted[0].Count != 10 {
		t.Fatalf("expected 10x 719 Loa, got %+v", res1200["granted_items"])
	}

	gradeCases := []struct {
		slotID    int64
		boxID     int
		wantColor int
	}{
		{21, 1206, 1},
		{22, 1207, 2},
		{23, 1208, 3},
		{24, 1470, 4},
	}
	for _, gc := range gradeCases {
		res := useBox(gc.slotID, gc.boxID)
		granted, ok := res["granted_items"].([]*GrantedItemResult)
		if !ok || len(granted) != 1 || granted[0].Item == nil || granted[0].Item.ColorCode != gc.wantColor {
			t.Fatalf("box %d expected ColorCode=%d, got %+v", gc.boxID, gc.wantColor, res["granted_items"])
		}
	}

	res1429 := useBox(25, 1429)
	if granted, ok := res1429["granted_items"].([]*GrantedItemResult); !ok || len(granted) != 1 || granted[0].TemplateID != 170 || granted[0].Item.ColorCode != 4 {
		t.Fatalf("expected purple equip 170, got %+v", res1429["granted_items"])
	}
}

func TestExcelGiftBoxes_All212SeededBoxesOpenCleanly(t *testing.T) {
	seedPath := filepath.Join("..", "..", "..", "supabase", "seeds", "zz_excel_gift_boxes_override.sql")
	raw, err := os.ReadFile(seedPath)
	if err != nil {
		t.Fatalf("read seed file %s: %v", seedPath, err)
	}

	tupleRe := regexp.MustCompile(`\((\d+),\s*(\d+),\s*(\d+),\s*(\d+),\s*(\d+),\s*(\d+),\s*(\d+),\s*(\d+),\s*'([^']*)'::jsonb\)`)
	matches := tupleRe.FindAllStringSubmatch(string(raw), -1)
	if len(matches) < 3000 {
		t.Fatalf("expected >= 3000 award tuples in seed, got %d", len(matches))
	}

	boxIDs := make(map[int]bool)
	itemIDs := make(map[int]bool)
	equipIDs := make(map[int]bool)
	petIDs := make(map[int]bool)
	titleIDs := make(map[int]bool)
	var awardJSONs []string

	for _, m := range matches {
		id, _ := strconv.Atoi(m[1])
		boxID, _ := strconv.Atoi(m[2])
		awardID, _ := strconv.Atoi(m[3])
		aType, _ := strconv.Atoi(m[4])
		count, _ := strconv.Atoi(m[5])
		rate, _ := strconv.Atoi(m[6])
		quality, _ := strconv.Atoi(m[7])
		preName, _ := strconv.Atoi(m[8])
		payload := m[9]

		boxIDs[boxID] = true
		itemIDs[boxID] = true
		switch aType {
		case 12:
			petIDs[awardID] = true
		case 19:
			equipIDs[awardID] = true
		case 29:
			itemIDs[awardID] = true
		case 33:
			titleIDs[awardID] = true
		}

		awardJSONs = append(awardJSONs, fmt.Sprintf(
			`{"id":%d,"item_id":%d,"award_id":%d,"type":%d,"count":%d,"rate":%d,"quality":%d,"pre_name_type":%d,"payload":%s}`,
			id, boxID, awardID, aType, count, rate, quality, preName, payload,
		))
	}

	if len(boxIDs) != 212 {
		t.Fatalf("expected 212 distinct boxes in seed, got %d", len(boxIDs))
	}

	var itemJSONs, equipJSONs, petJSONs, titleJSONs []string
	for id := range itemIDs {
		itemJSONs = append(itemJSONs, fmt.Sprintf(`{"id":%d,"name":"Item_%d","type":550,"use_type":1}`, id, id))
	}
	for id := range equipIDs {
		equipJSONs = append(equipJSONs, fmt.Sprintf(`{"id":%d,"name":"Equip_%d","type":101,"req_class":"|1|"}`, id, id))
	}
	for id := range petIDs {
		petJSONs = append(petJSONs, fmt.Sprintf(`{"id":%d,"name":"Pet_%d","grow_base":1.5}`, id, id))
	}
	for id := range titleIDs {
		titleJSONs = append(titleJSONs, fmt.Sprintf(`{"id":%d,"n":"Title_%d"}`, id, id))
	}

	mgr := mustNewGiftBoxGameDataManager(t, map[string][]string{
		"TBL_ITEM_TEMPLATE":   itemJSONs,
		"TBL_EQUIPT_TEMPLATE": equipJSONs,
		"TBL_CREATURE":        petJSONs,
		"TBL_TITLE":           titleJSONs,
		"TBL_ITEM_AWARD":      awardJSONs,
	})

	repo := newItemServiceTestRepo()
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)
	svc.SetTitleService(&fakeTitleGrantService{})
	svc.SetPetService(&awardEffectTestPetService{})

	char := character.NewCharacter(uuid.New(), "auditor", 1, 0)
	char.ID = 1

	var slot int64 = 1
	for boxID := range boxIDs {
		for k := range repo.items {
			if strings.HasPrefix(fmt.Sprintf("%d", k), "") && k < 100000 {
				delete(repo.items, k)
			}
		}
		repo.items[slot] = &domainitem.Item{
			ID:          slot,
			CharacterID: 1,
			TemplateID:  boxID,
			ItemType:    domainitem.ItemTypeConsumable,
			SlotType:    domainitem.SlotTypeBag,
			SlotIndex:   1,
			StackCount:  1,
		}
		_, res, err := svc.UseItem(context.Background(), char, slot, nil)
		if err != nil {
			t.Fatalf("box %d failed UseItem: %v", boxID, err)
		}
		if res == nil {
			t.Fatalf("box %d returned nil result", boxID)
		}
		slot++
	}
}
