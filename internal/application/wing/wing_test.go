// Unit tests for Wing fusion, senior fusion, prefix/bind/hole/star enhancements, feathers, evolution, and dyeing.
package wing

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type wingTestItemRepo struct {
	nextID int64
	items  map[int64]*domainitem.Item
}

func (r *wingTestItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	return r.items[id], nil
}
func (r *wingTestItemRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it != nil && it.CharacterID == charID {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *wingTestItemRepo) FindEquipped(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	return r.FindByCharacterAndSlotType(context.Background(), charID, domainitem.SlotTypeEquipped)
}
func (r *wingTestItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	var out []*domainitem.Item
	for _, it := range r.items {
		if it != nil && it.CharacterID == charID && it.SlotType == st {
			out = append(out, it)
		}
	}
	return out, nil
}
func (r *wingTestItemRepo) FindBySlot(_ context.Context, charID int64, st domainitem.SlotType, idx int) (*domainitem.Item, error) {
	for _, it := range r.items {
		if it != nil && it.CharacterID == charID && it.SlotType == st && it.SlotIndex == idx {
			return it, nil
		}
	}
	return nil, nil
}
func (r *wingTestItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	if it.ID <= 0 {
		r.nextID++
		it.ID = r.nextID
	}
	r.items[it.ID] = it
	return nil
}
func (r *wingTestItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it
	return nil
}
func (r *wingTestItemRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *wingTestItemRepo) DeleteByCharacterID(context.Context, int64) error { return nil }
func (r *wingTestItemRepo) MoveItem(context.Context, int64, domainitem.SlotType, int) error {
	return nil
}
func (r *wingTestItemRepo) UpdateStack(context.Context, int64, int) error { return nil }
func (r *wingTestItemRepo) FindFirstEmptySlot(_ context.Context, charID int64, st domainitem.SlotType, maxSlots int) (int, error) {
	used := map[int]bool{}
	for _, it := range r.items {
		if it != nil && it.CharacterID == charID && it.SlotType == st {
			used[it.SlotIndex] = true
		}
	}
	for i := 0; i < maxSlots; i++ {
		if !used[i] {
			return i, nil
		}
	}
	return -1, nil
}
func (r *wingTestItemRepo) CountBySlotType(_ context.Context, charID int64, st domainitem.SlotType) (int, error) {
	n := 0
	for _, it := range r.items {
		if it != nil && it.CharacterID == charID && it.SlotType == st {
			n++
		}
	}
	return n, nil
}

type wingTestCharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *wingTestCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}
func (r *wingTestCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *wingTestCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *wingTestCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *wingTestCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *wingTestCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c
	return nil
}
func (r *wingTestCharRepo) Delete(context.Context, int64) error                { return nil }
func (r *wingTestCharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *wingTestCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *wingTestCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *wingTestCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

func loadWingTestGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	cache := mgr.GetCache()
	load := func(table string, rows ...string) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raw = append(raw, json.RawMessage(r))
		}
		if err := cache.LoadTable(table, raw); err != nil {
			t.Fatalf("LoadTable(%s): %v", table, err)
		}
	}
	load("TBL_EQUIPT_TEMPLATE",
		`{"id":8001,"name":"AngelWing","kind":13,"position":22,"color":0,"resCode":2070390001001,"resCodeMale2":2070390001002,"resCodeFemale2":2070390001003,"mainProp1":4,"mainPropNum1":100,"mainProp2":1,"mainPropNum2":200,"prop1":6,"propNum1":50,"prop2":7,"propNum2":20}`,
	)
	load("TBL_ITEM_TEMPLATE",
		`{"id":8501,"name":"RedFeather1","kind":14,"type":1401,"color":0,"i1":4,"n1":20,"nextJewelTid":8502}`,
		`{"id":8502,"name":"RedFeather2","kind":14,"type":1401,"color":1,"i1":4,"n1":40,"nextJewelTid":0}`,
		`{"id":8511,"name":"BlueFeather1","kind":14,"type":1402,"color":0,"i1":6,"n1":25}`,
		`{"id":8601,"name":"MixFormula","kind":14,"type":1400,"i1":8501,"i2":8511,"nextJewelTid":8502}`,
		`{"id":3017,"name":"MixLuck","kind":3}`,
		`{"id":2937,"name":"PrefixStone","kind":3}`,
		`{"id":2843,"name":"BindStone","kind":3}`,
		`{"id":2907,"name":"HoleStone","kind":3}`,
		`{"id":2906,"name":"StarStone","kind":3}`,
		`{"id":3627,"name":"SpiritFeather","kind":3}`,
		`{"id":3677,"name":"DyeFeather","kind":3}`,
		`{"id":3762,"name":"RMBDye","kind":3}`,
	)
	return mgr
}

func TestWingAllCoreOperations(t *testing.T) {
	ctx := context.Background()
	char := domainchar.NewCharacter(uuid.New(), "wing_hero", 1, 0)
	char.ID = 30
	char.MoneyBind = 500000
	char.Money = 50000000
	charRepo := &wingTestCharRepo{chars: map[int64]*domainchar.Character{30: char}}

	items := map[int64]*domainitem.Item{
		1:  {ID: 1, CharacterID: 30, TemplateID: 8001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, ColorCode: 0, Properties: map[string]interface{}{"mainPropNum1": 100, "mainPropNum2": 200}},
		2:  {ID: 2, CharacterID: 30, TemplateID: 8001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, ColorCode: 0},
		3:  {ID: 3, CharacterID: 30, TemplateID: 8001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 21, ColorCode: 4, IsBound: true, Properties: map[string]interface{}{"mainPropNum1": 150, "mainPropNum2": 300}},
		10: {ID: 10, CharacterID: 30, TemplateID: wingPrefixMatTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 2, StackCount: 20},
		11: {ID: 11, CharacterID: 30, TemplateID: wingBindMatTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 3, StackCount: 15},
		12: {ID: 12, CharacterID: 30, TemplateID: wingHoleMatTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 4, StackCount: 10},
		13: {ID: 13, CharacterID: 30, TemplateID: wingStarMatTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 5, StackCount: 10},
		14: {ID: 14, CharacterID: 30, TemplateID: 8501, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 6, StackCount: 6},
		15: {ID: 15, CharacterID: 30, TemplateID: 8511, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 7, StackCount: 2},
		16: {ID: 16, CharacterID: 30, TemplateID: 8601, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 8, StackCount: 1},
		17: {ID: 17, CharacterID: 30, TemplateID: 3017, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 9, StackCount: 4},
		18: {ID: 18, CharacterID: 30, TemplateID: wingFeatherFeedTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 10, StackCount: 10},
		19: {ID: 19, CharacterID: 30, TemplateID: wingDyeNormalTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 11, StackCount: 5},
		20: {ID: 20, CharacterID: 30, TemplateID: wingDyeRMBAwardTID, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 12, StackCount: 1},
	}
	for id := int64(201); id <= 210; id++ {
		items[id] = &domainitem.Item{ID: id, CharacterID: 30, TemplateID: 8001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: int(id - 180), ColorCode: 2}
	}
	for id := int64(4); id <= 6; id++ {
		items[id] = &domainitem.Item{ID: id, CharacterID: 30, TemplateID: 8001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: int(id + 50), ColorCode: 0}
	}
	items[200] = &domainitem.Item{ID: 200, CharacterID: 30, TemplateID: 8001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 40, ColorCode: 2}

	itemRepo := &wingTestItemRepo{nextID: 500, items: items}
	mgr := loadWingTestGameData(t)
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(mgr)
	svc := NewService(itemRepo, charRepo, itemSvc, mgr, zap.NewNop())

	joinRes, err := svc.WingJoin(ctx, 30, 1, []int64{2, 4, 5, 6})
	if err != nil || joinRes.Response["f"] != true || items[1].ColorCode != 1 {
		t.Fatalf("WingJoin got %+v err=%v", joinRes, err)
	}
	seniorSubs := make([]int64, 0, 10)
	for id := int64(201); id <= 210; id++ {
		seniorSubs = append(seniorSubs, id)
	}
	srRes, err := svc.WingSeniorJoin(ctx, 30, 200, seniorSubs)
	if err != nil || srRes.Response["f"] != true || items[200].ColorCode != 3 {
		t.Fatalf("WingSeniorJoin got %+v err=%v", srRes, err)
	}

	if preRes, err := svc.ChangeWingPrefix(ctx, 30, 3, 10); err != nil || preRes.Response["f"] != true {
		t.Fatalf("ChangeWingPrefix got %+v err=%v", preRes, err)
	}
	if surePre, err := svc.SureChangeWingPrefix(ctx, 30, 1); err != nil || surePre.Response["f"] != "sure" {
		t.Fatalf("SureChangeWingPrefix got %+v err=%v", surePre, err)
	}

	if bindRes, err := svc.ChangeWingBind(ctx, 30, 3, 11); err != nil || bindRes.Response["f"] != true {
		t.Fatalf("ChangeWingBind got %+v err=%v", bindRes, err)
	}
	if sureBind, err := svc.SureChangeWingBind(ctx, 30, 1); err != nil || sureBind.Response["f"] != "sure" {
		t.Fatalf("SureChangeWingBind got %+v err=%v", sureBind, err)
	}

	if hole1, err := svc.AddWingHole(ctx, 30, 3, 12); err != nil || hole1.Response["h"] != 10 {
		t.Fatalf("AddWingHole step1 got %+v err=%v", hole1, err)
	}
	if hole2, err := svc.AddWingHole(ctx, 30, 3, 12); err != nil || hole2.Response["h"] != 11 {
		t.Fatalf("AddWingHole step2 got %+v err=%v", hole2, err)
	}

	starRes, err := svc.AddWingStar(ctx, 30, 5, 3, 13, 1)
	if err != nil || starRes.Response["flag"] != true || starRes.Response["upgradeNum"] != 1 {
		t.Fatalf("AddWingStar got %+v err=%v", starRes, err)
	}

	sockCount, _, err := svc.AddWingFeather(ctx, 30, 3, map[int]FeatherSlotRef{
		1: {Idx: 14, Flag: false},
		2: {Idx: 15, Flag: false},
	})
	if err != nil || sockCount != 2 {
		t.Fatalf("AddWingFeather got %d err=%v", sockCount, err)
	}
	if fData, err := svc.GetFeatherData(ctx, 30, 3); err != nil || fData["holeNum"] != 11 {
		t.Fatalf("GetFeatherData got %+v err=%v", fData, err)
	}
	if delOk, _, err := svc.FeatherDel(ctx, 30, 3, 2); err != nil || !delOk {
		t.Fatalf("FeatherDel got %v err=%v", delOk, err)
	}

	updRes, err := svc.FeatherUpdate(ctx, 30, 14, 0, 0, true, false)
	if err != nil || updRes.Response["flag"] != true || updRes.Response["finalNum"] != 1 {
		t.Fatalf("FeatherUpdate got %+v err=%v", updRes, err)
	}

	items[14] = &domainitem.Item{ID: 14, CharacterID: 30, TemplateID: 8501, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 6, StackCount: 1}
	items[15] = &domainitem.Item{ID: 15, CharacterID: 30, TemplateID: 8511, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 7, StackCount: 1}
	mixRes, err := svc.FeatherMix(ctx, 30, FeatherSlotRef{Idx: 16}, map[string]FeatherSlotRef{"1": {Idx: 14}, "2": {Idx: 15}}, 17, 4)
	if err != nil || mixRes.Response["f"] != true {
		t.Fatalf("FeatherMix got %+v err=%v", mixRes, err)
	}

	proRes, err := svc.ShowNewWingPro(ctx, 30)
	if err != nil || proRes["flag"] != true {
		t.Fatalf("ShowNewWingPro got %+v err=%v", proRes, err)
	}
	if advRes, err := svc.NewWingAdvanced(ctx, 30, false, 1); err != nil || advRes.Response["curExp"] != 10 {
		t.Fatalf("NewWingAdvanced got %+v err=%v", advRes, err)
	}
	if resSw, err := svc.ChangeWingRes(ctx, 30, 0); err != nil || resSw.Response["flag"] != true || resSw.LookCode <= 0 {
		t.Fatalf("ChangeWingRes got %+v err=%v", resSw, err)
	}
	if picks, _, err := svc.ChangeWingColor(ctx, 30, 1); err != nil || len(picks) != 2 {
		t.Fatalf("ChangeWingColor got %+v err=%v", picks, err)
	}
	if applied, err := svc.OnSureChangeWingColor(ctx, 30, "red"); err != nil || applied.LookCode <= 0 {
		t.Fatalf("OnSureChangeWingColor(red) got %v err=%v", applied, err)
	}
	if picks, _, err := svc.ChangeRMBWingColor(ctx, 30); err != nil || len(picks) != 2 || picks[0].Res != wingRMBDyeResCode {
		t.Fatalf("ChangeRMBWingColor got %+v err=%v", picks, err)
	}
	if applied, err := svc.OnSureChangeWingColor(ctx, 30, "rmb"); err != nil || applied.LookCode != wingRMBDyeResCode {
		t.Fatalf("OnSureChangeWingColor(rmb) got %+v err=%v", applied, err)
	}
}
