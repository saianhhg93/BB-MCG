package item

import (
	"context"
	"testing"

	apptitle "mcgame-server/internal/application/title"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fakeTitleGrantService struct {
	grantedID int
}

func (f *fakeTitleGrantService) GrantTitle(ctx context.Context, characterID int64, titleID int) (apptitle.GrantResult, error) {
	f.grantedID = titleID
	return apptitle.GrantResult{TitleID: titleID, Added: true}, nil
}

type fakeMonsterHeartGranter struct {
	heartID   int
	heartType int
	count     int
}

func (f *fakeMonsterHeartGranter) AddHeartToBag(ctx context.Context, charID int64, heartType, heartTemplateID, count int) (map[string]interface{}, error) {
	f.heartID = heartTemplateID
	f.heartType = heartType
	f.count = count
	return map[string]interface{}{"bag": map[string]interface{}{}}, nil
}

func (f *fakeMonsterHeartGranter) RemoveHeartFromBag(_ context.Context, _ int64, _, _, count int) error {
	f.count -= count
	return nil
}

func TestSpecialItems_MonsterHeart_Courage_Festival_Title_Fashion_SecretPassage(t *testing.T) {
	logger := zap.NewNop()
	repo := newItemServiceTestRepo()
	svc := NewService(repo, logger)

	mgr := mustNewGiftBoxGameDataManager(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":128,"name":"Sách Dịch Chuyển Mật Đạo","type":500,"use_type":1}`,
			`{"id":5324,"name":"Thời Trang Black Rock Shooter (1 Ngày)","type":550,"use_type":1,"t":129600}`,
			`{"id":5349,"name":"Huy Chương ”Thời Trang Siêu Cool”","type":550,"use_type":1,"description":"Sử dụng nhận danh hiệu Thời Trang Siêu Cool"}`,
			`{"id":5353,"name":"Mảnh Dũng Khí Chiến Hồn","type":550,"use_type":1,"description":"Tăng 50 Dũng Khí Thạch"}`,
			`{"id":5649,"name":"Ma Tâm (Khoáng Thạch Tử Tức)","type":550,"use_type":1,"propl_num":1645,"color":0,"description":"Nhận Ma Tâm tương ứng (Xem ở Túi Ma Tâm)"}`,
			`{"id":6918,"name":"Mảnh vỡ: Top 1 Festival Thần Thú Nhóm A","type":550,"use_type":1,"description":"3 mảnh vỡ đổi lấy danh hiệu vĩnh viễn tương ứng"}`,
		},
		"TBL_EQUIPT_TEMPLATE": {
			`{"id":2059,"name":"Thời Trang Black Rock Shooter (1 Ngày)","type":1100}`,
		},
		"TBL_TITLE": {
			`{"id":362,"n":"Thời Trang Siêu Cool"}`,
		},
		"TBL_CREATUREH_HEART": {
			`{"id":1645,"name":"Khoáng Thạch Tử Tức (Vong Linh Thuẫn)","type":5,"color":0}`,
			`{"id":1648,"name":"Khoáng Thạch Tử Tức (Vong Linh Thuẫn)","type":5,"color":3}`,
		},
	})
	svc.SetGameDataManager(mgr)
	titleSvc := &fakeTitleGrantService{}
	mhSvc := &fakeMonsterHeartGranter{}
	svc.SetTitleService(titleSvc)
	svc.SetMonsterHeartService(mhSvc)

	char := character.NewCharacter(uuid.New(), "tester", 1, 0)
	char.ID = 1

	useTpl := func(slotID int64, tplID int) map[string]interface{} {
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

	repo.items[1] = &domainitem.Item{
		ID:          1,
		CharacterID: 1,
		TemplateID:  128,
		ItemType:    domainitem.ItemTypeConsumable,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   1,
		StackCount:  1,
	}
	if _, _, err := svc.UseItem(context.Background(), char, 1, nil); !pkgerrors.Is(err, pkgerrors.ErrCannotUseItem) {
		t.Fatalf("expected ErrCannotUseItem for legacy UseItem(128), got %v", err)
	}
	if repo.items[1] == nil || repo.items[1].StackCount != 1 {
		t.Fatalf("expected item 128 stack preserved on legacy path, got %+v", repo.items[1])
	}

	res5324 := useTpl(2, 5324)
	if granted, ok := res5324["granted_items"].([]*GrantedItemResult); !ok || len(granted) != 1 || granted[0].TemplateID != 2059 {
		t.Fatalf("expected Black Rock Shooter (1d) equipt 2059, got %+v", res5324["granted_items"])
	}

	useTpl(3, 5349)
	if titleSvc.grantedID != 362 {
		t.Fatalf("expected GrantTitle(362), got %d", titleSvc.grantedID)
	}

	useTpl(4, 5353)
	if char.WarSprite != 50 {
		t.Fatalf("expected WarSprite=50, got %d", char.WarSprite)
	}

	res5649 := useTpl(5, 5649)
	if mhSvc.heartID != 1645 || mhSvc.heartType != 5 || res5649["monster_heart_wire"] == nil {
		t.Fatalf("expected MonsterHeart 1645 type 5, got id=%d type=%d wire=%v", mhSvc.heartID, mhSvc.heartType, res5649["monster_heart_wire"])
	}

	res6918 := useTpl(6, 6918)
	if res6918["system_say"] == nil || repo.items[6].StackCount != 1 {
		t.Fatalf("expected friendly system_say and item kept for 6918, got res=%+v stack=%d", res6918, repo.items[6].StackCount)
	}
}
