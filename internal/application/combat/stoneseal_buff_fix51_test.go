// FIX_51: a new battle reads the seal stones and exactly one buff of each cover group.
package combat

import (
	"context"
	"testing"

	appbuff "mcgame-server/internal/application/buff"
	appitem "mcgame-server/internal/application/item"
	appstatfeature "mcgame-server/internal/application/statfeature"
	appstoneseal "mcgame-server/internal/application/stoneseal"
	domainbuff "mcgame-server/internal/domain/buff"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFix51_BattleUsesSealAndOneBlessing(t *testing.T) {
	ctx := context.Background()
	data := memrepo.GameData(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":11,"type":503,"propType":1,"color":4,"stackMax":99}`,
			`{"id":12,"type":503,"propType":6,"color":4,"stackMax":99}`,
		},
		"TBL_BUFF": {
			`{"id":2507,"code_name":"BUFF114044","level":4,"percent_flag":1,"prop1":1,"prop_num1":6}`,
			`{"id":2509,"code_name":"BUFF114044","level":6,"percent_flag":1,"prop1":1,"prop_num1":8}`,
		},
	})
	items := memrepo.NewItems(
		&domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 5001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, StackCount: 1, Properties: map[string]interface{}{"t1": 11}},
		&domainitem.Item{ID: 2, CharacterID: 1, TemplateID: 12, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, StackCount: 1},
	)
	chars := memrepo.NewCharacters(&domainchar.Character{ID: 1, Name: "hero", Level: 50, Gold: 100000, BagSlotNum: 210})
	features := memrepo.NewFeatures()
	stats := appstatfeature.NewService(features, zap.NewNop())
	stats.SetGameDataManager(data)
	stats.SetItemRepository(items)
	buffRepo := memrepo.NewBuffs()
	itemSvc := appitem.NewService(items, zap.NewNop())
	itemSvc.SetGameDataManager(data)
	itemSvc.SetCharacterBonusProvider(stats)
	itemSvc.AddCharacterBonusProvider(appbuff.NewService(buffRepo, data, zap.NewNop()))
	seal := appstoneseal.NewService(features, chars, itemSvc, zap.NewNop())
	battles := NewService(newTestBattleRepo(), &testBattleLogRepo{}, nil, chars, nil, &testPetRepo{}, zap.NewNop())
	battles.SetEquipmentStatsProvider(itemSvc)
	enter := func() (int, int) {
		hero, err := battles.buildPlayerParticipant(ctx, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		return hero.Attack, hero.MaxHP
	}

	attack, hp := enter()
	if _, err := seal.Bore(ctx, 1, 1, 1, appstoneseal.PayModeGold, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := seal.SetStone(ctx, 1, 1, 1, 2, false); err != nil {
		t.Fatal(err)
	}
	for level := 2; level <= 5; level++ {
		if _, err := seal.Succinct(ctx, 1, 1, appstoneseal.PayModeGold); err != nil {
			t.Fatal(err)
		}
	}
	if sealed, _ := enter(); sealed <= attack {
		t.Fatalf("attack %d with the seal, %d without", sealed, attack)
	}
	if _, err := seal.RemoveAllStone(ctx, 1, 1); err != nil {
		t.Fatal(err)
	}
	if after, _ := enter(); after != attack {
		t.Fatalf("attack %d after removal, want %d", after, attack)
	}

	for _, id := range []int{2507, 2509} {
		if _, err := buffRepo.Upsert(ctx, &domainbuff.Buff{CharacterID: 1, BuffID: id, BuffType: domainbuff.TypePermanent}); err != nil {
			t.Fatal(err)
		}
	}
	if _, blessed := enter(); blessed != hp*108/100 || buffRepo.Count() != 1 {
		t.Fatalf("%d hp in battle, want %d (+8%%), %d buffs stored", blessed, hp*108/100, buffRepo.Count())
	}
}
