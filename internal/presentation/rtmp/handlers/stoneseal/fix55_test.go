// FIX_55: "Phong ấn thạch bia tăng": every stele stone gives its own property at once, after a relog, and is taken back when
// it leaves; a stone of the same property as the gem in the gear gives nothing, as the panel of both clients shows.
package stoneseal

import (
	"context"
	"fmt"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

const hoanMyXaoThach = 64

func (w *world) agility() int {
	hero := &domainchar.Character{Level: 1}
	hero.ApplyEquipmentBonuses(w.itemSvc.AggregateEquipmentStats(context.Background(), 1))
	return hero.Agility
}

func pushedAgility(t *testing.T, sent map[string][][]interface{}) [2]int {
	t.Helper()
	if len(sent["onUPP"]) != 1 || len(sent["onInitViewProp"]) != 1 {
		t.Fatalf("%d onUPP and %d onInitViewProp", len(sent["onUPP"]), len(sent["onInitViewProp"]))
	}
	upp := sent["onUPP"][0][0].(map[string]interface{})["property"].(map[string]interface{})
	view := sent["onInitViewProp"][0][0].(map[string]interface{})
	return [2]int{upp["finalAgility"].(int), view["finalAgility"].(int)}
}

func TestFIX55_SteleStonesCount(t *testing.T) {
	for _, protocol := range []string{"rtmp", "ws"} {
		w := newWorld(t, protocol)
		base := w.agility()
		w.call("bore", w.seal.Bore, float64(3), float64(1), float64(2), float64(20))
		_, sent := w.call("set", w.seal.SetStone, float64(3), float64(1), float64(32), false)
		with := pushedAgility(t, sent)
		if got := w.agility(); got != base+10 {
			t.Fatalf("%s: agility %d -> %d, want +10", protocol, base, got)
		}
		_, sent = w.call("remove", w.seal.RemoveStone, float64(3), float64(1))
		without := pushedAgility(t, sent)
		if w.agility() != base || with[0]-without[0] != 10 || with[1]-without[1] != 10 {
			t.Fatalf("%s: after removal %d, want %d; pushed %v then %v", protocol, w.agility(), base, with, without)
		}

		w.call("set again", w.seal.SetStone, float64(3), float64(1), float64(32), false)
		w.call("remove all", w.seal.RemoveAllStone, float64(3))
		if w.agility() != base {
			t.Fatalf("%s: quick removal leaves %d, want %d", protocol, w.agility(), base)
		}
	}
}

func TestFIX55_EveryHoleOfEveryPosition(t *testing.T) {
	w := newWorld(t, "rtmp")
	features := newFix55Features(t, func(int, int) int { return hoanMyXaoThach })
	stats := appstatfeature.NewService(features, zap.NewNop())
	stats.SetGameDataManager(w.data)
	stats.SetItemRepository(w.items)
	relogged := appitem.NewService(w.items, zap.NewNop())
	relogged.SetGameDataManager(w.data)
	relogged.SetCharacterBonusProvider(stats)
	hero := &domainchar.Character{Level: 1}
	hero.ApplyEquipmentBonuses(relogged.AggregateEquipmentStats(context.Background(), 1))
	if hero.Agility != 12*10*10 {
		t.Fatalf("120 stones give %d agility, want 1200", hero.Agility)
	}

	gear := w.items.Get(1)
	for hole := 1; hole <= 10; hole++ {
		gear.Properties[fmt.Sprintf("t%d", hole)] = hoanMyXaoThach
	}
	w.items.Put(gear)
	hero = &domainchar.Character{Level: 1}
	hero.ApplyEquipmentBonuses(relogged.AggregateEquipmentStats(context.Background(), 1))
	if hero.Agility != 1200 {
		t.Fatalf("position 1 has the same gems in the gear: %d agility, want 1200 (100 from the gems, 0 from its stones)", hero.Agility)
	}
}

func newFix55Features(t *testing.T, stone func(position, hole int) int) *memrepo.Features {
	t.Helper()
	stele := map[string]interface{}{}
	for position := 1; position <= 12; position++ {
		holes := map[string]interface{}{}
		for hole := 1; hole <= 10; hole++ {
			holes[fmt.Sprintf("s%d", hole)] = stone(position, hole)
		}
		stele[fmt.Sprint(position)] = map[string]interface{}{"lvl": 1, "data": holes}
	}
	features := memrepo.NewFeatures()
	state := &domainfeature.CharacterFeatureState{CharacterID: 1, FeatureKey: domainfeature.FeatureStoneSeal, State: map[string]interface{}{"stone": stele}}
	if err := features.UpsertCharacterFeatureState(context.Background(), state); err != nil {
		t.Fatal(err)
	}
	return features
}
