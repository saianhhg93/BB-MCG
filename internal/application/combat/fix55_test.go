// FIX_55: a battle starts with the vitals the character had and with the stele stones, both gear sets and the artifact
// passives in its stats.
package combat

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appmw "mcgame-server/internal/application/magicweapon"
	appskill "mcgame-server/internal/application/skill"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX55_BattleReadsStonesSetsAndArtifacts(t *testing.T) {
	ctx := context.Background()
	data := memrepo.GameData(t, map[string][]string{
		"TBL_ITEM_TEMPLATE":   {`{"id":64,"type":503,"propType":2,"proplNum":10,"color":4,"stackMax":99}`},
		"TBL_EQUIPT_TEMPLATE": {`{"id":1418,"kind":8,"type":801,"position":16,"color":0,"artifactSkill":"7-11","stackMax":1}`},
		"TBL_SKILL":           {`{"id":4918,"kind":2,"level":1,"use_env":5,"buff_id":1649}`},
		"TBL_BUFF":            {`{"id":1649,"kind":3,"percent_flag":1,"prop1":1,"prop_num1":7}`},
	})
	items := memrepo.NewItems()
	gear := func(star int) {
		for slot := 0; slot < 12; slot++ {
			props := map[string]interface{}{"maker": "Thợ", "q": 25}
			if slot == 0 {
				props["mainProp1"], props["mainPropNum1"] = 1, 100000
			}
			items.Put(&domainitem.Item{ID: int64(slot + 1), CharacterID: 1, TemplateID: 5000 + slot, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped,
				SlotIndex: slot, StackCount: 1, StarLevel: star, ColorCode: 5, Properties: props})
		}
	}
	chars := memrepo.NewCharacters(&domainchar.Character{ID: 1, Name: "hero", Level: 80, CurrentHP: 90000, CurrentMP: 7})
	features := memrepo.NewFeatures()
	stats := appstatfeature.NewService(features, zap.NewNop())
	stats.SetGameDataManager(data)
	stats.SetItemRepository(items)
	itemSvc := appitem.NewService(items, zap.NewNop())
	itemSvc.SetGameDataManager(data)
	itemSvc.SetCharacterBonusProvider(stats)
	itemSvc.AddCharacterBonusProvider(appmw.NewSkillGranter(itemSvc, appskill.NewService(memrepo.NewSkills(1), zap.NewNop()), data, zap.NewNop()))
	battles := NewService(newTestBattleRepo(), &testBattleLogRepo{}, nil, chars, nil, &testPetRepo{}, zap.NewNop())
	battles.SetEquipmentStatsProvider(itemSvc)

	total := func(star, percent int) int {
		hero := chars.Get(1)
		hero.RecalculateStats()
		flat := hero.MaxHP + int(100000*map[int]float64{0: 1, 10: 2.6}[star])
		return flat + flat*percent/100
	}
	enter := func(step string, wantHP int) int {
		t.Helper()
		hero, err := battles.buildPlayerParticipant(ctx, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		if hero.MaxHP != wantHP || hero.CurrentHP != 90000 {
			t.Fatalf("%s: %d/%d hp, want 90000/%d", step, hero.CurrentHP, hero.MaxHP, wantHP)
		}
		return hero.Speed
	}

	gear(0)
	speed := enter("signature set", total(0, 40))
	gear(10)
	enter("signature and shining set", total(10, 70))
	items.Put(&domainitem.Item{ID: 20, CharacterID: 1, TemplateID: 1418, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, SlotIndex: 15,
		StackCount: 1, Properties: map[string]interface{}{"t1": 4918}})
	enter("with a sub artifact", total(10, 77))
	if err := items.Delete(ctx, 20); err != nil {
		t.Fatal(err)
	}
	enter("artifact taken off", total(10, 70))

	stele := map[string]interface{}{"1": map[string]interface{}{"lvl": 1, "data": map[string]interface{}{"s1": 64}}}
	if err := features.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{CharacterID: 1, FeatureKey: domainfeature.FeatureStoneSeal, State: map[string]interface{}{"stone": stele}}); err != nil {
		t.Fatal(err)
	}
	before, after := chars.Get(1), chars.Get(1)
	before.RecalculateStats()
	after.Agility += 10
	after.RecalculateStats()
	if got := enter("with a stele stone", total(10, 70)); got-speed != after.Speed-before.Speed || got == speed {
		t.Fatalf("speed %d -> %d, want +%d from 10 agility", speed, got, after.Speed-before.Speed)
	}
}
