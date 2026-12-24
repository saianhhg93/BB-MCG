// FIX_50: prefix wash, lock wash, holes, stars and feathers. Every operation spends exactly its price, gives it back
// when storage fails, and cannot be run twice at once with the same materials.
package wing

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type fix50World struct {
	t    *testing.T
	svc  *Service
	repo *fusionRepo
	char *domainchar.Character
	roll int
}

func newFix50World(t *testing.T) *fix50World {
	t.Helper()
	data := gamedata.NewManager(nil, zap.NewNop())
	tables := map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {
			`{"id":1675,"kind":13,"position":22,"resCode":2070390001001,"mainProp1":11,"mainPropNum1":270,"mainProp2":1,"mainPropNum2":990,"prop1":6,"propNum1":2070,"prop2":7,"propNum2":2070,"bindPropNum":6}`,
			`{"id":1676,"kind":13,"position":22,"resCode":2070390004001,"mainProp1":11,"mainPropNum1":300,"mainProp2":1,"mainPropNum2":1100,"prop1":6,"propNum1":2300,"prop2":7,"propNum2":2300,"bindPropNum":6}`,
			`{"id":1677,"kind":13,"position":22,"resCode":2070390003001,"mainProp1":11,"mainPropNum1":300,"mainProp2":1,"mainPropNum2":1100,"prop1":6,"propNum1":2300,"prop2":7,"propNum2":2300,"bindPropNum":6}`,
			`{"id":1678,"kind":13,"position":22,"resCode":2070390002001,"mainProp1":11,"mainPropNum1":300,"mainProp2":1,"mainPropNum2":1100,"prop1":6,"propNum1":2300,"prop2":7,"propNum2":2300,"bindPropNum":6}`,
			`{"id":1911,"kind":13,"position":22,"resCode":2070390033003,"mainProp1":11,"mainPropNum1":300,"mainProp2":1,"mainPropNum2":1100,"prop1":6,"propNum1":2300,"prop2":7,"propNum2":2300,"bindPropNum":6}`,
		},
		"TBL_ITEM_TEMPLATE": {
			`{"id":8501,"kind":14,"type":1401,"color":0,"i1":1,"n1":20,"nextJewelTid":8502,"stackMax":99999}`,
			`{"id":8502,"kind":14,"type":1401,"color":3,"i1":1,"n1":40,"stackMax":99999}`,
			`{"id":8511,"kind":14,"type":1402,"color":0,"i1":7,"n1":25,"stackMax":99999}`,
			`{"id":8521,"kind":14,"type":1404,"color":0,"i1":9,"n1":5,"stackMax":99999}`,
			`{"id":8522,"kind":14,"type":1404,"color":0,"i1":10,"n1":5,"stackMax":99999}`,
			`{"id":8523,"kind":14,"type":1404,"color":0,"i1":11,"n1":5,"stackMax":99999}`,
			`{"id":8601,"kind":14,"type":1400,"color":-1,"i1":8501,"i2":8511,"nextJewelTid":8502,"stackMax":99999}`,
		},
	}
	for table, rows := range tables {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			raw = append(raw, json.RawMessage(row))
		}
		if err := data.GetCache().LoadTable(table, raw); err != nil {
			t.Fatal(err)
		}
	}
	repo := &fusionRepo{wingTestItemRepo: &wingTestItemRepo{nextID: 1000, items: map[int64]*domainitem.Item{}}}
	items := appitem.NewService(repo, zap.NewNop())
	items.SetGameDataManager(data)
	char := &domainchar.Character{ID: 30, MoneyBind: 40000, Money: 100000000}
	w := &fix50World{t: t, repo: repo, char: char}
	w.svc = NewService(repo, &wingTestCharRepo{chars: map[int64]*domainchar.Character{30: char}}, items, data, zap.NewNop())
	w.svc.rollPercent = func() int { return w.roll }
	return w
}

func (w *fix50World) wing(tid, color int, props map[string]interface{}) *domainitem.Item {
	if props == nil {
		props = map[string]interface{}{}
	}
	for key, base := range map[string]int{"mainPropNum1": 300, "mainPropNum2": 1100, "propNum1": 2300, "propNum2": 2300} {
		if _, ok := props[key]; !ok {
			low, _ := domainitem.WingStatRange(base, color, 1)
			props[key] = low
		}
	}
	it := &domainitem.Item{ID: 1, CharacterID: 30, TemplateID: tid, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped,
		SlotIndex: 21, StackCount: 1, ColorCode: color, IsBound: true, Properties: props}
	w.repo.items[1] = it
	return it
}

func (w *fix50World) stack(id int64, tid, count int, bound bool) {
	w.repo.items[id] = &domainitem.Item{ID: id, CharacterID: 30, TemplateID: tid, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: int(id), StackCount: count, IsBound: bound}
}

func (w *fix50World) total(tid int) int {
	return w.svc.countBagItemByTID(context.Background(), 30, tid)
}

func (w *fix50World) silver() int64 {
	return w.char.Money + w.char.MoneyBind
}

func (w *fix50World) prop(key string) int {
	return wingPropInt(w.repo.items[1].Properties, key)
}

func (w *fix50World) fillBag() {
	for slot := 0; slot < domainitem.DefaultBagSlots; slot++ {
		id := int64(slot)
		if slot < 2 || w.repo.items[id] != nil {
			id += 5000
		}
		if slot >= 2 && w.repo.items[int64(slot)] != nil {
			continue
		}
		w.stack(id, 9999, 1, false)
		w.repo.items[id].SlotIndex = slot
	}
}

func TestFix50_PrefixWashRollsInsideRangeAndKeepsTheRest(t *testing.T) {
	ctx := context.Background()
	for tid, base := range map[int]int{1675: 270, 1676: 300} {
		w := newFix50World(t)
		w.wing(tid, 4, map[string]interface{}{"holeNum": 22, "t1": 8501, "bindMainPropNum1": 9, "flag": `{"level":5}`})
		w.repo.items[1].StarLevel = 7
		w.stack(10, wingPrefixMatTID, 10, false)
		w.stack(11, wingPrefixMatTID, 10, true)
		start := w.silver()
		out, err := w.svc.ChangeWingPrefix(ctx, 30, 1, 10)
		if err != nil || out.Response["f"] != true || out.Response["inum"] != 0 || len(out.Stacks) != 2 {
			t.Fatalf("wash %+v err %v", out, err)
		}
		if w.total(wingPrefixMatTID) != 5 || start-w.silver() != wingPrefixSilver || w.char.MoneyBind != 0 {
			t.Fatalf("spent wrong: %d stones left, %d silver", w.total(wingPrefixMatTID), start-w.silver())
		}
		kept, err := w.svc.SureChangeWingPrefix(ctx, 30, 1)
		if err != nil || kept.Response["f"] != "sure" || kept.Wing == nil {
			t.Fatalf("keep %+v err %v", kept, err)
		}
		low, high := domainitem.WingStatRange(base, 4, wingAdvanceMultiplier(5))
		if speed := w.prop("mainPropNum1"); speed < low || speed > high {
			t.Fatalf("speed %d outside [%d,%d]", speed, low, high)
		}
		if w.prop("holeNum") != 22 || w.prop("t1") != 8501 || w.prop("bindMainPropNum1") != 9 || w.repo.items[1].StarLevel != 7 {
			t.Fatalf("wash touched other values: %v", w.repo.items[1].Properties)
		}
	}
}

func TestFix50_PrefixRollIsDroppedWhenTheWingChanged(t *testing.T) {
	ctx := context.Background()
	w := newFix50World(t)
	wing := w.wing(1676, 3, nil)
	w.stack(10, wingPrefixMatTID, 5, false)
	if _, err := w.svc.ChangeWingPrefix(ctx, 30, 1, 10); err != nil {
		t.Fatal(err)
	}
	wing.ColorCode = 4
	if out, _ := w.svc.SureChangeWingPrefix(ctx, 30, 1); out.Response["f"] != "cancel" {
		t.Fatalf("a purple roll was stored on an orange wing: %v", out.Response)
	}
}

func TestFix50_LockWashOnlyChangesTheLockLines(t *testing.T) {
	ctx := context.Background()
	w := newFix50World(t)
	w.wing(1676, 4, map[string]interface{}{"t1": 8501, "holeNum": 10})
	before := cloneWing(w.repo.items[1])
	w.stack(10, wingBindMatTID, 10, false)
	if out, err := w.svc.ChangeWingBind(ctx, 30, 1, 10); err != nil || out.Response["f"] != true || w.total(wingBindMatTID) != 0 {
		t.Fatalf("%+v %v", out, err)
	}
	if _, err := w.svc.SureChangeWingBind(ctx, 30, 1); err != nil {
		t.Fatal(err)
	}
	b1, b2 := w.prop("bindMainPropNum1"), w.prop("bindMainPropNum2")
	if b1 < 0 || b1 > 21 || b2 < 0 || b2 > 21 || b1+b2 == 0 {
		t.Fatalf("lock %d%% %d%%", b1, b2)
	}
	for key, value := range before.Properties {
		if w.repo.items[1].Properties[key] != value {
			t.Fatalf("%s changed", key)
		}
	}
}

func TestFix50_HolesStopAtTheColourLimit(t *testing.T) {
	ctx := context.Background()
	for color, want := range map[int]struct{ holes, stones int }{2: {22, 12}, 3: {33, 62}, 4: {55, 1562}} {
		w := newFix50World(t)
		w.wing(1676, color, nil)
		w.stack(10, wingHoleMatTID, 5000, false)
		for i := 0; i < 15; i++ {
			if _, err := w.svc.AddWingHole(ctx, 30, 1, 10); err != nil {
				t.Fatal(err)
			}
		}
		if w.prop("holeNum") != want.holes || 5000-w.total(wingHoleMatTID) != want.stones {
			t.Fatalf("colour %d: holes %d, %d stones", color, w.prop("holeNum"), 5000-w.total(wingHoleMatTID))
		}
	}
}

func TestFix50_StarsSpendPerTryAndBindWithBoundStones(t *testing.T) {
	ctx := context.Background()
	w := newFix50World(t)
	w.wing(1676, 4, nil).IsBound = false
	w.stack(10, wingStarMatTID, 60, true)
	out, err := w.svc.AddWingStar(ctx, 30, 5, 1, 10, 10)
	if err != nil || out.Response["flag"] != true || out.Response["upgradeNum"] != 10 || out.Response["num"] != 10 {
		t.Fatalf("%+v %v", out, err)
	}
	if stored := w.repo.items[1]; stored.StarLevel != 10 || !stored.IsBound || out.Wing == nil {
		t.Fatalf("stored %+v", stored)
	}
	if out, _ = w.svc.AddWingStar(ctx, 30, 5, 1, 10, 0); out.Response["upgradeNum"] != 10 || w.total(wingStarMatTID) != 10 {
		t.Fatal("a ten star wing still spent stones")
	}

	w = newFix50World(t)
	w.wing(1676, 4, nil).StarLevel = 3
	w.stack(10, wingStarMatTID, 7, false)
	w.roll = 99
	if out, _ = w.svc.AddWingStar(ctx, 30, 5, 1, 10, 10); out.Response["flag"] != false || out.Response["upgradeNum"] != 3 || w.total(wingStarMatTID) != 2 {
		t.Fatalf("failed try: %v, %d stones", out.Response, w.total(wingStarMatTID))
	}
}

func TestFix50_StorageErrorGivesEverythingBack(t *testing.T) {
	ctx := context.Background()
	for name, run := range map[string]func(*Service) (*Outcome, error){
		"hole":  func(s *Service) (*Outcome, error) { return s.AddWingHole(ctx, 30, 1, 10) },
		"star":  func(s *Service) (*Outcome, error) { return s.AddWingStar(ctx, 30, 5, 1, 11, 0) },
		"level": func(s *Service) (*Outcome, error) { return s.NewWingAdvanced(ctx, 30, false, 2) },
		"feather": func(s *Service) (*Outcome, error) {
			_, out, err := s.AddWingFeather(ctx, 30, 1, map[int]FeatherSlotRef{1: {Idx: 13}})
			return out, err
		},
		"remove": func(s *Service) (*Outcome, error) {
			_, out, err := s.FeatherDel(ctx, 30, 1, 2)
			return out, err
		},
	} {
		w := newFix50World(t)
		w.wing(1676, 4, map[string]interface{}{"holeNum": 11, "t2": 8511})
		w.stack(10, wingHoleMatTID, 5, false)
		w.stack(11, wingStarMatTID, 5, false)
		w.stack(12, wingFeatherFeedTID, 10, false)
		w.stack(13, 8501, 1, false)
		w.repo.failUpdate = 1
		start := w.silver()
		_, err := run(w.svc)
		if err == nil {
			t.Fatalf("%s: storage error hidden", name)
		}
		if w.silver() != start || w.total(wingHoleMatTID) != 5 || w.total(wingStarMatTID) != 5 || w.total(wingFeatherFeedTID) != 10 || w.total(8501) != 1 || w.prop("t2") != 8511 || w.total(8511) != 0 {
			t.Fatalf("%s: items or silver lost", name)
		}
	}
}

func TestFix50_ParallelCallsSpendOnce(t *testing.T) {
	ctx := context.Background()
	w := newFix50World(t)
	w.wing(1676, 4, map[string]interface{}{"holeNum": 11, "t2": 8511})
	w.stack(10, wingStarMatTID, 5, false)
	w.stack(11, wingHoleMatTID, 5, false)
	w.stack(12, 8501, 5, false)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		for _, run := range []func(){
			func() { _, _ = w.svc.AddWingStar(ctx, 30, 5, 1, 10, 0) },
			func() { _, _ = w.svc.AddWingHole(ctx, 30, 1, 11) },
			func() { _, _ = w.svc.FeatherUpdate(ctx, 30, 12, -1, -1, true, false) },
			func() { _, _, _ = w.svc.FeatherDel(ctx, 30, 1, 2) },
		} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				run()
			}()
		}
	}
	wg.Wait()
	if w.repo.items[1].StarLevel != 1 || w.prop("holeNum") != 21 || w.total(8502) != 1 || w.total(8511) != 1 || w.prop("t2") != 0 {
		t.Fatalf("star %d holes %d upgraded %d returned %d", w.repo.items[1].StarLevel, w.prop("holeNum"), w.total(8502), w.total(8511))
	}
}

func TestFix50_NotEnoughMaterialOrSilver(t *testing.T) {
	ctx := context.Background()
	w := newFix50World(t)
	w.wing(1676, 4, nil)
	w.stack(10, wingHoleMatTID, 5, false)
	w.char.Money, w.char.MoneyBind = 0, 49999
	if out, err := w.svc.AddWingHole(ctx, 30, 1, 10); err == nil || out.Response["f"] != false || w.total(wingHoleMatTID) != 5 || w.silver() != 49999 {
		t.Fatalf("poor player: %+v %v", out, err)
	}
	w.char.Money = 100000
	if out, err := w.svc.ChangeWingBind(ctx, 30, 1, 10); err == nil || out.Response["f"] != false || w.silver() != 149999 {
		t.Fatalf("no stones: %+v %v", out, err)
	}
}
