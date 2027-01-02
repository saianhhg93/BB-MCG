// FIX_118 Part A unit tests: Monster Heart keys by propl_num, save/consume rollback.
package item

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix118MHRecord struct {
	heartID   int
	heartType int
	count     int
}

type fix118MHGranter struct {
	added   []fix118MHRecord
	removed []fix118MHRecord
	addErr  error
	remErr  error
}

func (f *fix118MHGranter) AddHeartToBag(_ context.Context, _ int64, heartType, heartTemplateID, count int) (map[string]interface{}, error) {
	if f.addErr != nil {
		return nil, f.addErr
	}
	f.added = append(f.added, fix118MHRecord{heartID: heartTemplateID, heartType: heartType, count: count})
	return map[string]interface{}{
		"bag": map[string]interface{}{
			"te": map[string]interface{}{
				fmt.Sprint(heartTemplateID): map[string]interface{}{
					"itemId": heartTemplateID,
					"n":      count,
				},
			},
		},
		"data": map[string]interface{}{},
	}, nil
}

func (f *fix118MHGranter) RemoveHeartFromBag(_ context.Context, _ int64, heartType, heartTemplateID, count int) error {
	if f.remErr != nil {
		return f.remErr
	}
	f.removed = append(f.removed, fix118MHRecord{heartID: heartTemplateID, heartType: heartType, count: count})
	return nil
}

type fix118FailingConsumeRepo struct {
	*itemServiceTestRepo
	updateErr error
	deleteErr error
}

func (r *fix118FailingConsumeRepo) UpdateStack(ctx context.Context, itemID int64, stackCount int) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	return r.itemServiceTestRepo.UpdateStack(ctx, itemID, stackCount)
}

func (r *fix118FailingConsumeRepo) Delete(ctx context.Context, itemID int64) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	return r.itemServiceTestRepo.Delete(ctx, itemID)
}

func newFIX118MHManager(t *testing.T, items, hearts []string) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	cache := mgr.GetCache()
	load := func(table string, rows []string) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raw = append(raw, json.RawMessage(r))
		}
		if err := cache.LoadTable(table, raw); err != nil {
			t.Fatalf("LoadTable(%s): %v", table, err)
		}
	}
	load("TBL_ITEM_TEMPLATE", items)
	load("TBL_CREATUREH_HEART", hearts)
	return mgr
}

func TestFIX118_MonsterHeartKeysByProplNum(t *testing.T) {
	mgr := newFIX118MHManager(t,
		[]string{
			`{"id":5690,"name":"Ma Tâm (Bảo Thạch Tử Vong)","type":550,"use_type":1,"propl_num":1891,"color":0,"description":"Nhận Ma Tâm tương ứng (Xem ở Túi Ma Tâm)"}`,
			`{"id":5786,"name":"Ma Tâm (Bảo Thạch Tử Vong) [Tím]","type":550,"use_type":1,"propl_num":1894,"color":3,"description":"Nhận Ma Tâm tương ứng (Xem ở Túi Ma Tâm)"}`,
			`{"id":5810,"name":"Ma Tâm (Bảo Thạch Tử Vong) [Cam]","type":550,"use_type":1,"propl_num":1895,"color":4,"description":"Nhận Ma Tâm tương ứng (Xem ở Túi Ma Tâm)"}`,
			`{"id":5834,"name":"Ma Tâm (Bảo Thạch Tử Vong) [Đỏ]","type":550,"use_type":1,"propl_num":1896,"color":5,"description":"Nhận Ma Tâm tương ứng (Xem ở Túi Ma Tâm)"}`,
			`{"id":5649,"name":"Ma Tâm (Khoáng Thạch Tử Tức)","type":550,"use_type":1,"propl_num":1645,"color":0,"description":"Nhận Ma Tâm tương ứng (Xem ở Túi Ma Tâm)"}`,
			`{"id":5382,"name":"Ma Tâm (Tâm Lục Châu)","type":550,"use_type":1,"propl_num":43,"color":0,"description":"Nhận Ma Tâm tương ứng (Xem ở Túi Ma Tâm)"}`,
			`{"id":5448,"name":"Ma Tâm (Sừng Bích Lam)","type":550,"use_type":1,"propl_num":439,"color":0,"description":"Nhận Ma Tâm tương ứng (Xem ở Túi Ma Tâm)"}`,
			`{"id":2702,"name":"Gai Achilles","type":550,"use_type":1,"propl_num":1,"color":0,"description":"Vật phẩm khác"}`,
		},
		[]string{
			`{"id":1,"name":"Hình Xăm Thanh Long","type":1,"color":0}`,
			`{"id":43,"name":"Tâm Lục Châu (Độc Nhãn Ốc Đảo)","type":1,"color":0}`,
			`{"id":44,"name":"Tâm Lục Châu (Độc Nhãn Ốc Đảo)","type":1,"color":1}`,
			`{"id":439,"name":"Sừng Bích Lam (Bạch Tuộc Xanh)","type":2,"color":0}`,
			`{"id":441,"name":"Sừng Bích Lam (Bạch Tuộc Xanh)","type":2,"color":2}`,
			`{"id":1645,"name":"Khoáng Thạch Tử Tức (Vong Linh Thuẫn)","type":5,"color":0}`,
			`{"id":1648,"name":"Khoáng Thạch Tử Tức (Vong Linh Thuẫn)","type":5,"color":3}`,
			`{"id":1891,"name":"Bảo Thạch Địa Ngục (Tử Thần)","type":6,"color":0}`,
			`{"id":1894,"name":"Bảo Thạch Địa Ngục (Tử Thần)","type":6,"color":3}`,
			`{"id":1895,"name":"Bảo Thạch Địa Ngục (Tử Thần)","type":6,"color":4}`,
			`{"id":1896,"name":"Bảo Thạch Địa Ngục (Tử Thần)","type":6,"color":5}`,
		},
	)

	if IsMonsterHeartKeyTemplate(mgr.GetItem(2702)) {
		t.Fatal("non-key type-550 item 2702 must not match IsMonsterHeartKeyTemplate")
	}

	cases := []struct {
		keyID     int
		wantHeart int
		wantType  int
		wantColor int
	}{
		{5834, 1896, 6, 5},
		{5690, 1891, 6, 0},
		{5786, 1894, 6, 3},
		{5810, 1895, 6, 4},
		{5649, 1645, 5, 0},
		{5382, 43, 1, 0},
		{5448, 439, 2, 0},
	}

	for _, tc := range cases {
		t.Run(fmt.Sprintf("key_%d", tc.keyID), func(t *testing.T) {
			repo := newItemServiceTestRepo()
			svc := NewService(repo, zap.NewNop())
			svc.SetGameDataManager(mgr)
			granter := &fix118MHGranter{}
			svc.SetMonsterHeartService(granter)

			char := domainchar.NewCharacter(uuid.New(), "mh", 100, 0)
			char.ID = 1
			slotID := int64(tc.keyID)
			repo.items[slotID] = &domainitem.Item{
				ID:          slotID,
				CharacterID: 1,
				TemplateID:  tc.keyID,
				ItemType:    domainitem.ItemTypeConsumable,
				SlotType:    domainitem.SlotTypeBag,
				SlotIndex:   0,
				StackCount:  2,
			}

			_, res, err := svc.UseItem(context.Background(), char, slotID, nil)
			if err != nil {
				t.Fatalf("UseItem(%d) err = %v", tc.keyID, err)
			}
			if len(granter.added) != 1 {
				t.Fatalf("UseItem(%d) added=%v, want 1 heart", tc.keyID, granter.added)
			}
			got := granter.added[0]
			if got.heartID != tc.wantHeart || got.heartType != tc.wantType || got.count != 1 {
				t.Fatalf("UseItem(%d) got=%+v, want heart=%d type=%d count=1", tc.keyID, got, tc.wantHeart, tc.wantType)
			}
			heartTpl := mgr.GetCreaturehHeart(got.heartID)
			if heartTpl == nil || int(heartTpl.Color) != tc.wantColor {
				t.Fatalf("UseItem(%d) heart color=%v, want %d", tc.keyID, heartTpl, tc.wantColor)
			}
			if repo.items[slotID].StackCount != 1 {
				t.Fatalf("UseItem(%d) remaining stack=%d, want 1", tc.keyID, repo.items[slotID].StackCount)
			}
			if res["monster_heart_wire"] == nil {
				t.Fatalf("UseItem(%d) missing monster_heart_wire", tc.keyID)
			}
		})
	}
}

func TestFIX118_MonsterHeartSaveAndConsumeRollback(t *testing.T) {
	mgr := newFIX118MHManager(t,
		[]string{`{"id":5834,"name":"Ma Tâm (Bảo Thạch Tử Vong) [Đỏ]","type":550,"use_type":1,"propl_num":1896,"color":5,"description":"Túi Ma Tâm"}`},
		[]string{`{"id":1896,"name":"Bảo Thạch Địa Ngục (Tử Thần)","type":6,"color":5}`},
	)

	t.Run("save_failure_keeps_key", func(t *testing.T) {
		repo := newItemServiceTestRepo()
		svc := NewService(repo, zap.NewNop())
		svc.SetGameDataManager(mgr)
		granter := &fix118MHGranter{addErr: errors.New("save failed")}
		svc.SetMonsterHeartService(granter)

		char := domainchar.NewCharacter(uuid.New(), "mh", 100, 0)
		char.ID = 1
		repo.items[10] = &domainitem.Item{
			ID: 10, CharacterID: 1, TemplateID: 5834, ItemType: domainitem.ItemTypeConsumable,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1,
		}
		if _, _, err := svc.UseItem(context.Background(), char, 10, nil); err == nil {
			t.Fatal("expected error when AddHeartToBag fails")
		}
		if repo.items[10] == nil || repo.items[10].StackCount != 1 {
			t.Fatalf("expected key preserved, got %+v", repo.items[10])
		}
	})

	t.Run("consume_failure_rolls_back_heart", func(t *testing.T) {
		base := newItemServiceTestRepo()
		failRepo := &fix118FailingConsumeRepo{itemServiceTestRepo: base, deleteErr: errors.New("delete failed")}
		svc := NewService(failRepo, zap.NewNop())
		svc.SetGameDataManager(mgr)
		granter := &fix118MHGranter{}
		svc.SetMonsterHeartService(granter)

		char := domainchar.NewCharacter(uuid.New(), "mh", 100, 0)
		char.ID = 1
		base.items[11] = &domainitem.Item{
			ID: 11, CharacterID: 1, TemplateID: 5834, ItemType: domainitem.ItemTypeConsumable,
			SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1,
		}
		if _, _, err := svc.UseItem(context.Background(), char, 11, nil); err == nil {
			t.Fatal("expected error when item delete fails")
		}
		if len(granter.added) != 1 || len(granter.removed) != 1 {
			t.Fatalf("expected rollback of added heart, added=%+v removed=%+v", granter.added, granter.removed)
		}
		if granter.removed[0] != granter.added[0] {
			t.Fatalf("rollback mismatch: added=%+v removed=%+v", granter.added[0], granter.removed[0])
		}
	})
}
