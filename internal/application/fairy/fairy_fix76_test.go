// FIX_76: every function of the Tiểu Tinh Linh panel against the client tables: repair of old rows, both feeding tabs,
// cultivation, books, battle order, looks, guarding and two calls sent at once.
package fairy

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainfairy "mcgame-server/internal/domain/fairy"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix76Env struct {
	svc      *Service
	features *memrepo.Features
	chars    *memrepo.Characters
	items    *memrepo.Items
	clock    *fakeClock
	roll     int
}

func fix76Data(t *testing.T) *gamedata.Manager {
	tables := memrepo.FairyTables(t)
	tables["TBL_ITEM_TEMPLATE"] = []string{
		`{"id":7,"type":601,"stackMax":999}`, `{"id":18,"type":605,"stackMax":999}`, `{"id":3390,"type":501,"stackMax":99999}`,
		`{"id":3577,"type":521,"reqLevel":11,"stackMax":99}`, `{"id":3583,"type":501,"stackMax":99}`, `{"id":6885,"type":501,"stackMax":99}`,
	}
	return memrepo.GameData(t, tables)
}

func newFix76Env(t *testing.T) *fix76Env {
	data := fix76Data(t)
	env := &fix76Env{
		features: memrepo.NewFeatures(), items: memrepo.NewItems(), roll: 99,
		chars: memrepo.NewCharacters(&domainchar.Character{ID: 1, Name: "hero", Level: 80, Gold: 5000, Money: 1000000}),
		clock: &fakeClock{t: time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC)},
	}
	itemSvc := appitem.NewService(env.items, zap.NewNop())
	itemSvc.SetGameDataManager(data)
	env.svc = NewService(env.features, env.chars, itemSvc, data, zap.NewNop())
	env.svc.SetSkillData(data)
	env.svc.clock = env.clock
	env.svc.roll = func(int) int { return env.roll }
	if _, err := env.svc.Adopt(context.Background(), 1, 11); err != nil {
		t.Fatal(err)
	}
	return env
}

func (e *fix76Env) stored(t *testing.T) *Fairy {
	t.Helper()
	state, err := e.svc.loadState(context.Background(), 1)
	if err != nil || state.Fairies[1] == nil {
		t.Fatalf("roster: %v %v", state, err)
	}
	return state.Fairies[1]
}

func (e *fix76Env) edit(t *testing.T, change func(*Fairy)) {
	t.Helper()
	state, err := e.svc.loadState(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	change(state.Fairies[1])
	if err := e.svc.saveState(context.Background(), 1, state); err != nil {
		t.Fatal(err)
	}
}

func (e *fix76Env) put(id int64, templateID, count int) {
	e.items.Put(&domainitem.Item{ID: id, CharacterID: 1, TemplateID: templateID, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: int(id), StackCount: count})
}

func TestFIX76_NewAndOldFairiesShowNoNegativeExp(t *testing.T) {
	env := newFix76Env(t)
	ctx := context.Background()
	if f := env.stored(t); f.Exp != 1 || f.Gexp != 500 || f.Ener != 15 {
		t.Fatalf("new fairy %+v", f)
	}
	old := map[string]interface{}{"fairy": map[string]interface{}{"1": map[string]interface{}{"id": 1, "tid": 11, "exp": -1, "gexp": 0, "doh": -4, "flag": map[string]interface{}{"gnum": 3, "en": 2, "rs": env.svc.today()}}}}
	if err := env.features.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{CharacterID: 1, FeatureKey: rosterFeatureKey, State: old}); err != nil {
		t.Fatal(err)
	}
	roster, err := env.svc.Roster(ctx, 1)
	entry, _ := roster["1"].(map[string]interface{})
	if err != nil || entry["exp"] != int64(1) || entry["gexp"] != int64(500) || entry["doh"] != 0 {
		t.Fatalf("%v %v", entry, err)
	}
	states, _ := env.features.ListCharacterFeatureStates(ctx, 1)
	saved := states[0].State["fairy"].(map[string]interface{})["1"].(map[string]interface{})
	if number, _ := int64From(saved["exp"]); number != 1 {
		t.Fatalf("the repaired exp is not stored: %v", saved)
	}
}

func TestFIX76_SatietyTakesOnlyMaterials(t *testing.T) {
	env := newFix76Env(t)
	ctx := context.Background()
	env.put(1, 7, 3)
	env.put(2, 3390, 5)
	res, err := env.svc.Raise(ctx, 1, 1, 1, 1)
	if err != nil || !res.F || res.Num != 2 || env.stored(t).Doh != 100 || env.items.Total(7) != 2 {
		t.Fatalf("%+v %v", res, err)
	}
	if res, err := env.svc.Raise(ctx, 1, 1, 2, 1); err == nil || res.Code != "item" || env.items.Total(3390) != 5 {
		t.Fatalf("a fruit fills satiety: %+v", res)
	}
	if res, err := env.svc.Raise(ctx, 1, 1, 1, 9); err == nil || res.Code != "num" || env.items.Total(7) != 2 {
		t.Fatalf("more than the stack: %+v", res)
	}
	env.edit(t, func(f *Fairy) { f.Doh = 9950 })
	if res, err := env.svc.Raise(ctx, 1, 1, 1, 2); err != nil || res.Num != 1 || env.stored(t).Doh != 10000 {
		t.Fatalf("only one is needed: %+v %v", res, err)
	}
	if res, err := env.svc.Raise(ctx, 1, 1, 1, 1); !errors.Is(err, ErrSatietyFull) || res.Code != "full" || env.items.Total(7) != 1 {
		t.Fatalf("full: %+v %v", res, err)
	}
}

func TestFIX76_FruitsRaiseSeveralLevelsAndStopAtTheDailyLimit(t *testing.T) {
	env := newFix76Env(t)
	ctx := context.Background()
	env.put(1, 3390, 1)
	env.put(2, 3390, 100)
	res, err := env.svc.AddExp(ctx, 1, 1, []int64{1, 2}, 1)
	if err != nil || res.Num != 1 || res.En != 9 || env.items.Total(3390) != 100 || env.items.Get(1) != nil {
		t.Fatalf("one fruit from two stacks: %+v %v left %d", res, err, env.items.Total(3390))
	}
	if f := env.stored(t); f.Exp != 226 || domainfairy.Level(f.Exp) != 2 {
		t.Fatalf("%+v", f)
	}
	res, err = env.svc.AddExp(ctx, 1, 1, []int64{2}, 50)
	if err != nil || res.Num != 9 || res.En != 0 || env.items.Total(3390) != 91 || domainfairy.Level(env.stored(t).Exp) != 5 {
		t.Fatalf("rest of the day: %+v %v level %d", res, err, domainfairy.Level(env.stored(t).Exp))
	}
	if res, err := env.svc.AddExp(ctx, 1, 1, []int64{2}, 1); !errors.Is(err, ErrNoFeeds) || res.Code != "out" || env.items.Total(3390) != 91 {
		t.Fatalf("over the limit: %+v %v", res, err)
	}
	env.clock.t = time.Date(2026, 12, 26, 16, 59, 0, 0, time.UTC)
	if _, err := env.svc.AddExp(ctx, 1, 1, []int64{2}, 1); !errors.Is(err, ErrNoFeeds) {
		t.Fatalf("23:59 in Vietnam is still the same day: %v", err)
	}
	env.clock.t = time.Date(2026, 12, 26, 17, 1, 0, 0, time.UTC)
	if res, err := env.svc.AddExp(ctx, 1, 1, []int64{2}, 1); err != nil || res.En != 9 {
		t.Fatalf("00:01 in Vietnam: %+v %v", res, err)
	}
	env.edit(t, func(f *Fairy) { f.Exp = 123499 })
	if res, err := env.svc.AddExp(ctx, 1, 1, []int64{2}, 5); err != nil || res.Num != 1 || env.stored(t).Exp != 123500 {
		t.Fatalf("last level: %+v %v", res, err)
	}
	if res, err := env.svc.AddExp(ctx, 1, 1, []int64{2}, 1); !errors.Is(err, ErrMaxLevel) || res.Code != "max" {
		t.Fatalf("max: %+v %v", res, err)
	}
}

func TestFIX76_CultivationPricesAndCrits(t *testing.T) {
	for _, tc := range []struct {
		name            string
		kind, roll, cri int
		gain, gold, sil int64
	}{
		{"silver", 0, 99, 0, 50, 0, 100000}, {"silver small crit", 0, 0, 1, 500, 0, 100000},
		{"gold", 1, 99, 0, 50, 39, 0}, {"gold small crit", 1, 5, 1, 500, 39, 0}, {"gold big crit", 1, 0, 2, 1000, 39, 0},
	} {
		env := newFix76Env(t)
		env.roll = tc.roll
		res, err := env.svc.GrowUp(context.Background(), 1, 1, tc.kind)
		hero := env.chars.Get(1)
		if err != nil || res.Cri != tc.cri || res.Exp != tc.gain || res.Gnum != 19 || hero.Gold != 5000-tc.gold || hero.Money != 1000000-tc.sil || env.stored(t).Gexp != 500+tc.gain {
			t.Errorf("%s: %+v %v gold %d silver %d", tc.name, res, err, hero.Gold, hero.Money)
		}
	}
	env := newFix76Env(t)
	res, err := env.svc.GrowUp(context.Background(), 1, 1, GrowTypeGoldBatch)
	if err != nil || res.Iterations != 20 || res.Gnum != 0 || env.chars.Get(1).Gold != 5000-780 {
		t.Fatalf("batch: %+v %v gold %d", res, err, env.chars.Get(1).Gold)
	}
	if res, err := env.svc.GrowUp(context.Background(), 1, 1, GrowTypeGold); err == nil || res.Code != "out" || env.chars.Get(1).Gold != 4220 {
		t.Fatalf("no tries left: %+v", res)
	}
	env.edit(t, func(f *Fairy) { f.Gnum, f.Gexp = 20, domainfairy.GrowExp[49] })
	if res, err := env.svc.GrowUp(context.Background(), 1, 1, GrowTypeGold); err == nil || res.Code != "lv" {
		t.Fatalf("highest growth: %+v", res)
	}
}

func TestFIX76_BooksAreLearnedOnceAndRaisedToThree(t *testing.T) {
	env := newFix76Env(t)
	ctx := context.Background()
	env.put(1, 3577, 3)
	if res, err := env.svc.OnSkill(ctx, 1, 1, 1); !errors.Is(err, ErrGrowLevelLow) || res.Code != 1 || env.items.Total(3577) != 3 {
		t.Fatalf("growth 1: %+v %v", res, err)
	}
	env.edit(t, func(f *Fairy) { f.Gexp = domainfairy.GrowExp[10] })
	learned, err := env.svc.OnSkill(ctx, 1, 1, 1)
	if err != nil || !learned.Flag || learned.Sindex != "s1" || env.items.Total(3577) != 2 {
		t.Fatalf("%+v %v", learned, err)
	}
	if res, err := env.svc.UpSkill(ctx, 1, 1, 1); err == nil || res.Code != 2 || env.stored(t).SkillFlag["s1"] != learned.Skill {
		t.Fatalf("without books: %+v", res)
	}
	env.put(2, 3583, 1)
	env.put(3, 3583, 2)
	env.put(4, 3583, 2)
	for level, left := range []int{4, 1} {
		if res, err := env.svc.UpSkill(ctx, 1, 1, 1); err != nil || res.Skill != learned.Skill+level+1 || env.items.Total(3583) != left {
			t.Fatalf("raise %d: %+v %v left %d", level, res, err, env.items.Total(3583))
		}
	}
	if _, err := env.svc.UpSkill(ctx, 1, 1, 1); !errors.Is(err, ErrSkillMaxLevel) {
		t.Fatal(err)
	}
	if _, err := env.svc.OnSkill(ctx, 1, 1, 1); !errors.Is(err, ErrSkillDuplicate) || env.items.Total(3577) != 2 {
		t.Fatalf("known at a higher level: %v", err)
	}
	if env.stored(t).SkillFlag["s1"] != learned.Skill+2 {
		t.Fatal("not stored")
	}
}

func TestFIX76_BattleOrderFollowsTheLearnedLevel(t *testing.T) {
	env := newFix76Env(t)
	ctx := context.Background()
	env.edit(t, func(f *Fairy) {
		f.State = fairyStateGuard
		f.SkillFlag = map[string]int{"s1": 6251, "s2": 5917, "s3": 6230}
	})
	list := map[string]interface{}{"c0": 6251.0, "c1": 5917.0, "c2": 6275.0, "c3": 6251.0, "c4": 6230.0}
	if err := env.svc.SetSkillConfig(ctx, 1, 1, map[string]interface{}{"0": list, "select": 0.0, "junk": 5.0}); err != nil {
		t.Fatal(err)
	}
	if got := env.svc.BattleSkills(ctx, 1); len(got) != 5 || got[0] != 6251 || got[1] != 0 || got[2] != 0 || got[3] != 0 || got[4] != 6230 {
		t.Fatalf("%v", got)
	}
	if _, junk := env.stored(t).Config["junk"]; junk {
		t.Fatal("unknown keys are stored")
	}
	env.edit(t, func(f *Fairy) { f.SkillFlag["s1"] = 6253 })
	if got := env.svc.BattleSkills(ctx, 1); got[0] != 6253 {
		t.Fatalf("raised skill: %v", got)
	}
	if err := env.svc.SetSkillConfig(ctx, 1, 1, map[string]interface{}{"0": list, "select": -1.0}); err != nil {
		t.Fatal(err)
	}
	if got := env.svc.BattleSkills(ctx, 1); got != nil {
		t.Fatalf("no list chosen: %v", got)
	}
}

func TestFIX76_LooksCostGoldOrTheirItem(t *testing.T) {
	env := newFix76Env(t)
	ctx := context.Background()
	if res, err := env.svc.SetRes(ctx, 1, 11, SetFairyResShow); err != nil || res.Tid != 11 {
		t.Fatalf("the look of an owned fairy: %v", err)
	}
	for _, tid := range []int{8, 9, 12, 13, 14, 99, 0} {
		if _, err := env.svc.SetResList(ctx, 1, tid); !errors.Is(err, ErrSkinNotOnSale) {
			t.Errorf("look %d: %v", tid, err)
		}
	}
	if _, err := env.svc.SetResList(ctx, 1, 11); !errors.Is(err, ErrSkinOwned) {
		t.Fatal(err)
	}
	if _, err := env.svc.SetResList(ctx, 1, 15); !errors.Is(err, ErrItemNotFound) {
		t.Fatal(err)
	}
	env.put(1, 6885, 1)
	before := *env.stored(t)
	if res, err := env.svc.SetResList(ctx, 1, 15); err != nil || res.Gold != 0 || env.items.Total(6885) != 0 || res.State["actFairyList"] != "15" {
		t.Fatalf("%+v %v", res, err)
	}
	if res, err := env.svc.SetResList(ctx, 1, 5); err != nil || res.Gold != 550 || env.chars.Get(1).Gold != 4450 || !strings.Contains(res.State["actFairyList"].(string), "5") {
		t.Fatalf("%+v %v", res, err)
	}
	after := env.stored(t)
	if before.Exp != after.Exp || before.Gexp != after.Gexp || before.Tid != after.Tid {
		t.Fatal("a look changed the fairy")
	}
}

func TestFIX76_TwoCallsAtOnceSpendOneItemOnce(t *testing.T) {
	env := newFix76Env(t)
	ctx := context.Background()
	env.put(1, 3390, 4)
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(3)
		go func() { defer wg.Done(); _, _ = env.svc.AddExp(ctx, 1, 1, []int64{1}, 1) }()
		go func() { defer wg.Done(); _, _ = env.svc.GrowUp(ctx, 1, 1, GrowTypeGold) }()
		go func() { defer wg.Done(); _, _ = env.svc.Roster(ctx, 1) }()
	}
	wg.Wait()
	f := env.stored(t)
	if f.Exp != 1+4*225 || f.En != 6 || f.Gnum != 8 || env.items.Total(3390) != 0 || env.chars.Get(1).Gold != 5000-12*39 {
		t.Fatalf("%+v fruits %d gold %d", f, env.items.Total(3390), env.chars.Get(1).Gold)
	}
}
