// FIX_51: sublimation of character gear needs a bound excellent orange piece, and a failed write gives dust and gold back.
package item_test

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func sublimeBench(t *testing.T, change func(*domainitem.Item)) (*appitem.Service, *memrepo.Items, *memrepo.Characters) {
	gear := &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 500, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, StackCount: 1,
		IsBound: true, ColorCode: 5, Properties: map[string]interface{}{"q": 25, "quality": 25, "preNameType": 5}}
	change(gear)
	items := memrepo.NewItems(gear, &domainitem.Item{ID: 2, CharacterID: 1, TemplateID: appitem.SublimeDustTID, ItemType: domainitem.ItemTypeMaterial,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 1})
	chars := memrepo.NewCharacters(&domainchar.Character{ID: 1, Gold: 50})
	svc := appitem.NewService(items, zap.NewNop())
	svc.SetCharacterRepository(chars)
	svc.SetGameDataManager(memrepo.GameData(t, map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {`{"id":500,"kind":1,"position":6,"reqLevel":60}`},
		"TBL_SUBLIMATION":     {`{"id":1,"rate":100,"item_num1":2,"item_num2":1}`},
	}))
	return svc, items, chars
}

func TestFIX51_SublimeRulesAndRefund(t *testing.T) {
	ctx := context.Background()
	for name, change := range map[string]func(*domainitem.Item){
		"unbound":       func(it *domainitem.Item) { it.IsBound = false },
		"purple":        func(it *domainitem.Item) { it.ColorCode = 4 },
		"not excellent": func(it *domainitem.Item) { it.Properties["preNameType"] = 4 },
	} {
		svc, items, chars := sublimeBench(t, change)
		if _, err := svc.SublimeEquip(ctx, 1, 1, 2, true); err == nil || items.Total(appitem.SublimeDustTID) != 1 || chars.Get(1).Gold != 50 {
			t.Fatalf("%s: err=%v", name, err)
		}
	}
	for step := 1; step <= 2; step++ {
		svc, items, chars := sublimeBench(t, func(*domainitem.Item) {})
		items.FailNext(step)
		if _, err := svc.SublimeEquip(ctx, 1, 1, 2, true); err == nil || items.Total(appitem.SublimeDustTID) != 1 || chars.Get(1).Gold != 50 {
			t.Fatalf("write %d: err=%v dust=%d gold=%d", step, err, items.Total(appitem.SublimeDustTID), chars.Get(1).Gold)
		}
	}
}
