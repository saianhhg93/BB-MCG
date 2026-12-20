package item

import (
	"context"
	"testing"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"

	"github.com/google/uuid"
)

func TestMonsterHeartBoxes_NeverMatchPet_Fix36(t *testing.T) {
	mgr := mustNewGiftBoxGameDataManager(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":5886,"name":"Bảo Rương Ma Tâm Hiếm Đỏ","type":550,"use_type":1,"description":"Tự chọn nhận 1 trong những Ma Tâm Hiếm Đỏ (Tốc Độ, Chính Xác, Né Tránh, Kháng Bạo, XPN, Kháng Xuyên, Tỉ Lệ Bạo Kích, DebuffChính Xác)"}`,
			`{"id":5890,"name":"Bảo Rương Ma Tâm Hiếm Đỏ Mới","type":550,"use_type":1,"description":"Túi quà lễ tết"}`,
			`{"id":5818,"name":"Ma Tâm (Bí Ngân Thủ Câu) [Đỏ]","type":550,"use_type":1,"color":-1}`,
			`{"id":5819,"name":"Ma Tâm (Totem Đầu Thú) [Đỏ]","type":550,"use_type":1,"color":-1}`,
			`{"id":5820,"name":"Ma Tâm (Quyển Sách Điêu Linh) [Đỏ]","type":550,"use_type":1,"color":-1}`,
			`{"id":5829,"name":"Ma Tâm (Viễn Cổ Chiến Phủ) [Đỏ]","type":550,"use_type":1,"color":-1}`,
			`{"id":5830,"name":"Ma Tâm (Ác Ma Chiến Kích) [Đỏ]","type":550,"use_type":1,"color":-1}`,
			`{"id":5837,"name":"Ma Tâm (Măng Đá Thần Bí) [Đỏ]","type":550,"use_type":1,"color":-1}`,
			`{"id":5840,"name":"Ma Tâm (Khế Ước Trụ Ma Thần) [Đỏ]","type":550,"use_type":1,"color":-1}`,
			`{"id":5841,"name":"Ma Tâm (Khoảnh Khắc Chí Cường) [Đỏ]","type":550,"use_type":1,"color":-1}`,
		},
		"TBL_CREATURE": {
			`{"id":1128,"name":"Ma Tâm【BOSS 3 Chuyển Sinh】","grow_base":1.5}`,
		},
	})
	handler := &giftBoxEffectHandler{gameData: mgr}

	for _, boxID := range []int{5886, 5890} {
		tpl := mgr.GetItem(boxID)
		if isPetSummonBoxTemplate(tpl) {
			t.Fatalf("box %d must NOT be classified as pet summon box", boxID)
		}
		if !handler.CanHandle(tpl) {
			t.Fatalf("giftBoxEffectHandler must handle box %d", boxID)
		}
		char := character.NewCharacter(uuid.New(), "tester", 1, 0)
		res, err := handler.Apply(context.Background(), &UseContext{}, char, &domainitem.Item{TemplateID: boxID}, tpl)
		if err != nil {
			t.Fatalf("Apply(%d) error: %v", boxID, err)
		}
		if res.GiftBox == nil || len(res.GiftBox.Choices) != 8 {
			t.Fatalf("box %d expected 8 rare red monster hearts, got %+v", boxID, res.GiftBox)
		}
		for _, ch := range res.GiftBox.Choices {
			if ch.TableType != 29 {
				t.Fatalf("box %d returned non-item choice type=%d id=%d", boxID, ch.TableType, ch.ID)
			}
		}
	}
}
