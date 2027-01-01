// Red-first tests for FIX_116 Part C: expired equipped gear must give no stats/element/set and cannot be equipped.
package item

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

func TestFix116ExpiredEquippedGivesNoStatsOrElement(t *testing.T) {
	now := gametime.Now()
	repo := memrepo.NewItems()
	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{
		json.RawMessage(`{"id":7001,"name":"Áo Hết Hạn","kind":3,"position":1,"main_prop1":1,"main_prop_num1":500,"stack_max":1,"color_code":2,"t":60}`),
		json.RawMessage(`{"id":7002,"name":"Vũ Khí Vĩnh Viễn","kind":1,"position":3,"main_prop1":4,"main_prop_num1":200,"stack_max":1,"color_code":2,"t":0}`),
		json.RawMessage(`{"id":7003,"name":"Nhẫn Còn Hạn","kind":4,"position":8,"main_prop1":1,"main_prop_num1":100,"stack_max":1,"color_code":2,"t":60}`),
	}); err != nil {
		t.Fatalf("load equipt: %v", err)
	}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(gd)

	expired := domainitem.NewItem(1, 7001, domainitem.ItemTypeEquipment, domainitem.SlotTypeEquipped, 0)
	expired.Properties = map[string]interface{}{
		"mainProp1":    1,
		"mainPropNum1": 500,
		"element":      1,
		"t":            now.Add(-time.Hour).UnixMilli(),
	}
	if err := repo.Create(context.Background(), expired); err != nil {
		t.Fatal(err)
	}

	perm := domainitem.NewItem(1, 7002, domainitem.ItemTypeEquipment, domainitem.SlotTypeEquipped, 2)
	perm.Properties = map[string]interface{}{
		"mainProp1":    4,
		"mainPropNum1": 200,
		"element":      2,
		"t":            "-1",
	}
	if err := repo.Create(context.Background(), perm); err != nil {
		t.Fatal(err)
	}

	valid := domainitem.NewItem(1, 7003, domainitem.ItemTypeEquipment, domainitem.SlotTypeEquipped, 7)
	valid.Properties = map[string]interface{}{
		"mainProp1":    1,
		"mainPropNum1": 100,
		"t":            now.Add(time.Hour).UnixMilli(),
	}
	if err := repo.Create(context.Background(), valid); err != nil {
		t.Fatal(err)
	}

	bonuses := svc.AggregateEquipmentStats(context.Background(), 1)
	if got := bonuses.Flat[domainchar.PropMaxHP]; got != 100 {
		t.Fatalf("PropMaxHP = %d, want 100 (expired +500 must be ignored, valid +100 kept)", got)
	}
	if got := bonuses.Flat[domainchar.PropAttack]; got != 200 {
		t.Fatalf("PropAttack = %d, want 200 (permanent item must still count)", got)
	}
	elemID, rank := svc.GetCharacterElementState(context.Background(), 1)
	if elemID != 2 || rank != 1 {
		t.Fatalf("element state = (%d, %d), want (2, 1) ignoring expired element 1", elemID, rank)
	}
}

func TestFix116RejectEquipAndReverseSwapExpired(t *testing.T) {
	now := gametime.Now()
	repo := memrepo.NewItems()
	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{
		json.RawMessage(`{"id":7001,"name":"Áo Hết Hạn","kind":3,"position":1,"stack_max":1,"color_code":2,"t":60}`),
	}); err != nil {
		t.Fatalf("load equipt: %v", err)
	}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(gd)

	bagItem := domainitem.NewItem(1, 7001, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
	bagItem.Properties = map[string]interface{}{"t": now.Add(-time.Minute).UnixMilli()}
	if err := repo.Create(context.Background(), bagItem); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.EquipItem(context.Background(), 1, bagItem.ID, domainitem.EquipSlot(0)); err == nil {
		t.Fatalf("EquipItem accepted expired item, want error")
	}
	if err := svc.validateEquipPlacement(context.Background(), 1, bagItem, 0); err == nil {
		t.Fatalf("validateEquipPlacement accepted expired item, want error")
	}
}

func TestFix116PurgeExpiredEquippedSafety(t *testing.T) {
	now := gametime.Now()
	repo := memrepo.NewItems()
	gd := gamedata.NewManager(nil, zap.NewNop())
	if err := gd.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{
		json.RawMessage(`{"id":7001,"name":"Áo Hết Hạn","kind":3,"position":1,"stack_max":1,"color_code":2,"t":60}`),
	}); err != nil {
		t.Fatalf("load equipt: %v", err)
	}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetNowFunc(func() time.Time { return now })

	makeIt := func(slotType domainitem.SlotType, slotIdx int, props map[string]interface{}) *domainitem.Item {
		it := domainitem.NewItem(1, 7001, domainitem.ItemTypeEquipment, slotType, slotIdx)
		it.Properties = props
		if err := repo.Create(context.Background(), it); err != nil {
			t.Fatal(err)
		}
		return it
	}

	expiredEq := makeIt(domainitem.SlotTypeEquipped, 0, map[string]interface{}{"t": now.Add(-time.Minute).UnixMilli()})
	noT := makeIt(domainitem.SlotTypeEquipped, 1, map[string]interface{}{})
	minusOne := makeIt(domainitem.SlotTypeEquipped, 2, map[string]interface{}{"t": "-1"})
	garbage := makeIt(domainitem.SlotTypeEquipped, 3, map[string]interface{}{"t": "not-a-timestamp"})
	future := makeIt(domainitem.SlotTypeEquipped, 4, map[string]interface{}{"t": now.Add(time.Hour).UnixMilli()})
	expiredBag := makeIt(domainitem.SlotTypeBag, 0, map[string]interface{}{"t": now.Add(-time.Minute).UnixMilli()})
	expiredBank := makeIt(domainitem.SlotTypeBank, 0, map[string]interface{}{"t": now.Add(-time.Minute).UnixMilli()})

	purged, err := svc.PurgeExpiredEquipped(context.Background(), 1)
	if err != nil {
		t.Fatalf("PurgeExpiredEquipped err: %v", err)
	}
	if len(purged) != 1 || purged[0].Item.ID != expiredEq.ID {
		t.Fatalf("purged = %+v, want only item %d", purged, expiredEq.ID)
	}
	if repo.Get(expiredEq.ID) != nil {
		t.Fatalf("expired equipped item was not deleted")
	}
	for _, keep := range []*domainitem.Item{noT, minusOne, garbage, future, expiredBag, expiredBank} {
		if repo.Get(keep.ID) == nil {
			t.Fatalf("item %d (slotType=%d props=%v) was wrongly deleted", keep.ID, keep.SlotType, keep.Properties)
		}
	}
}

type failOnceDeleteItems struct {
	*memrepo.Items
	failed bool
}

func (r *failOnceDeleteItems) Delete(ctx context.Context, id int64) error {
	if !r.failed {
		r.failed = true
		return context.DeadlineExceeded
	}
	return r.Items.Delete(ctx, id)
}

func TestFix116PurgeExpiredEquippedDeleteErrorRetry(t *testing.T) {
	now := gametime.Now()
	base := memrepo.NewItems()
	repo := &failOnceDeleteItems{Items: base}
	svc := NewService(repo, zap.NewNop())
	svc.SetNowFunc(func() time.Time { return now })

	expiredEq := domainitem.NewItem(1, 7001, domainitem.ItemTypeEquipment, domainitem.SlotTypeEquipped, 0)
	expiredEq.Properties = map[string]interface{}{"t": now.Add(-time.Minute).UnixMilli()}
	if err := base.Create(context.Background(), expiredEq); err != nil {
		t.Fatal(err)
	}

	purged, err := svc.PurgeExpiredEquipped(context.Background(), 1)
	if err != nil {
		t.Fatalf("expected nil err on single item delete error, got %v", err)
	}
	if len(purged) != 0 {
		t.Fatalf("expected no callback entry when delete failed, got %+v", purged)
	}
	if base.Get(expiredEq.ID) == nil {
		t.Fatalf("item should remain intact after delete failure")
	}

	purged, err = svc.PurgeExpiredEquipped(context.Background(), 1)
	if err != nil {
		t.Fatalf("retry err: %v", err)
	}
	if len(purged) != 1 || purged[0].Item.ID != expiredEq.ID {
		t.Fatalf("expected item %d purged on retry, got %+v", expiredEq.ID, purged)
	}
	if base.Get(expiredEq.ID) != nil {
		t.Fatalf("item should be deleted after retry")
	}
}
