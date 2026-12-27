// Part E tests: immediate onUPP for couragePoint/pvePoint/stoneSealPoint and bag slot count for 3012x3 (stack_max=1).
package item

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestFIX79E_RewardCallbacksImmediateCurrencyUPP(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "PointHero", 1, 0)
	c.ID = 123
	c.CouragePoint = 30
	c.PvePoint = 500
	c.StoneSealPoint = 10

	h := &Handler{logger: zap.NewNop()}
	tr := &fix44Transport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "123", Connection: conn}

	res := map[string]interface{}{
		"granted_currencies": []appitem.GrantedCurrencyResult{
			{ClientKey: "couragePoint", Delta: 30, Total: 30, Label: "Điểm Dũng Khí"},
			{ClientKey: "pvePoint", Delta: 500, Total: 500, Label: "Điểm PVE Pet"},
			{ClientKey: "stoneSealPoint", Delta: 10, Total: 10, Label: "Điểm Ấn Thạch"},
		},
	}
	h.sendStructuredRewardCallbacks(ctx, res, c)

	addCalls := tr.all("onAddMoney")
	uppCalls := tr.all("onUPP")
	if len(addCalls) != 3 {
		t.Fatalf("expected 3 onAddMoney callbacks, got %d", len(addCalls))
	}
	if len(uppCalls) != 3 {
		t.Fatalf("expected 3 immediate onUPP callbacks, got %d", len(uppCalls))
	}
	want := map[string]int{"couragePoint": 30, "pvePoint": 500, "stoneSealPoint": 10}
	for _, args := range uppCalls {
		m, ok := args[0].(map[string]interface{})
		if !ok {
			t.Fatalf("unexpected onUPP payload: %#v", args)
		}
		for k, v := range m {
			if want[k] != v {
				t.Fatalf("onUPP %s=%v, want %d", k, v, want[k])
			}
			delete(want, k)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing onUPP keys: %#v", want)
	}
}

type bag4932Repo struct {
	nextID int64
	items  map[int64]*domainitem.Item
}

func (r *bag4932Repo) Create(_ context.Context, it *domainitem.Item) error {
	if it.ID == 0 {
		r.nextID++
		it.ID = r.nextID
	}
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *bag4932Repo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	if it := r.items[id]; it != nil {
		return it.Clone(), nil
	}
	return nil, pkgerrors.ErrItemNotFound
}
func (r *bag4932Repo) FindByCharacterID(_ context.Context, cid int64) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *bag4932Repo) FindByCharacterAndSlotType(_ context.Context, cid int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}
func (r *bag4932Repo) FindBySlot(_ context.Context, cid int64, st domainitem.SlotType, idx int) (*domainitem.Item, error) {
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st && it.SlotIndex == idx {
			return it.Clone(), nil
		}
	}
	return nil, pkgerrors.ErrItemNotFound
}
func (r *bag4932Repo) FindEquipped(context.Context, int64) ([]*domainitem.Item, error) {
	return nil, nil
}
func (r *bag4932Repo) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it.Clone()
	return nil
}
func (r *bag4932Repo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *bag4932Repo) DeleteByCharacterID(context.Context, int64) error { return nil }
func (r *bag4932Repo) MoveItem(context.Context, int64, domainitem.SlotType, int) error {
	return nil
}
func (r *bag4932Repo) UpdateStack(_ context.Context, id int64, count int) error {
	if it := r.items[id]; it != nil {
		it.StackCount = count
	}
	return nil
}
func (r *bag4932Repo) FindFirstEmptySlot(_ context.Context, cid int64, st domainitem.SlotType, maxSlots int) (int, error) {
	used := make(map[int]bool)
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			used[it.SlotIndex] = true
		}
	}
	for i := 0; i < maxSlots; i++ {
		if !used[i] {
			return i, nil
		}
	}
	return -1, pkgerrors.ErrInventoryFull
}
func (r *bag4932Repo) CountBySlotType(_ context.Context, cid int64, st domainitem.SlotType) (int, error) {
	n := 0
	for _, it := range r.items {
		if it.CharacterID == cid && it.SlotType == st {
			n++
		}
	}
	return n, nil
}

func TestFIX79R1_Bag4932RequiresThreeSeparateSlotsFor3012(t *testing.T) {
	ctx := context.Background()
	gm := gamedata.NewManager(nil, zap.NewNop())
	var tpls []json.RawMessage
	for _, spec := range []struct {
		id    int64
		stack float64
		use   float64
	}{
		{4932, 99999, 1},
		{3012, 1, 1},
		{2335, 99999, 4},
		{4758, 99999, 4},
		{3740, 99999, 4},
		{3911, 99999, 4},
		{3837, 99999, 1},
		{4979, 99999, 4},
	} {
		raw, _ := json.Marshal(models.ItemTemplateTemplate{ID: spec.id, Name: "Item", Type: 550, Kind: 5, StackMax: spec.stack, UseType: spec.use})
		tpls = append(tpls, raw)
	}
	_ = gm.GetCache().LoadTable(models.TableItemTemplate, tpls)

	var awards []json.RawMessage
	for i, a := range []struct {
		aid int64
		cnt float64
	}{{3012, 3}, {2335, 16}, {4758, 60}, {3740, 100}, {3911, 5}, {3837, 1}, {4979, 50}} {
		raw, _ := json.Marshal(models.ItemAwardTemplate{
			ID:      int64(322999 + i),
			ItemID:  4932,
			AwardID: float64(a.aid),
			Type:    29,
			Count:   a.cnt,
			Rate:    10000,
			Payload: map[string]interface{}{"guaranteed": true},
		})
		awards = append(awards, raw)
	}
	_ = gm.GetCache().LoadTable(models.TableItemAward, awards)

	repo := &bag4932Repo{nextID: 100, items: map[int64]*domainitem.Item{}}
	svc := appitem.NewService(repo, zap.NewNop())
	svc.SetGameDataManager(gm)

	c := domainchar.NewCharacter(uuid.New(), "BagHero", 1, 0)
	c.ID = 77
	maxSlots := svc.GetSlotConfig().BagSlots
	for i := 0; i < maxSlots-8; i++ {
		_ = repo.Create(ctx, &domainitem.Item{CharacterID: c.ID, TemplateID: 999, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: i, StackCount: 1})
	}
	box := &domainitem.Item{ID: 1, CharacterID: c.ID, TemplateID: 4932, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: maxSlots - 8, StackCount: 1}
	repo.items[1] = box

	if _, _, err := svc.UseItem(ctx, c, 1, nil); !errors.Is(err, pkgerrors.ErrInventoryFull) {
		t.Fatalf("with 7 free slots (8 after consuming box) expected ErrInventoryFull for 4932, got %v", err)
	}

	delete(repo.items, 101)
	delete(repo.items, 102)
	if _, _, err := svc.UseItem(ctx, c, 1, nil); err != nil {
		t.Fatalf("with 9 free slots expected 4932 to succeed, got %v", err)
	}
	count3012 := 0
	for _, it := range repo.items {
		if it.TemplateID == 3012 {
			count3012++
		}
	}
	if count3012 != 3 {
		t.Fatalf("expected 3 separate bag slots for 3012, got %d", count3012)
	}
}
