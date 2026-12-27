// FIX_78 Part C tests (#12, #13): C1 free off-milestone stage calibration (keeps stones/spirit/StageAdd,
// returns real stone stack in StoneLeft, never lowers either stat), and C2 RepairAll missing-stone count.
package magicweapon

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX78C1_OffMilestoneStageCalibratesFreeAndKeepsRealStoneCount(t *testing.T) {
	data := memrepo.GameData(t, map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {
			`{"id":1349,"kind":8,"type":800,"position":15,"mainProp1":1,"mainPropNum1":1114,"mainProp2":11,"mainPropNum2":46}`,
		},
		"TBL_ITEM_TEMPLATE": {
			`{"id":4758,"kind":5,"stackMax":999}`,
		},
		"TBL_ARTIFACT": {
			`{"id":1,"tid":1349,"level":1,"item_num":10,"spirit_num":100000,"rate":100,"prop_num1":1006,"prop_num2":41}`,
			`{"id":2,"tid":1349,"level":14,"item_num":30,"spirit_num":1400000,"rate":55,"prop_num1":1111,"prop_num2":46}`,
			`{"id":3,"tid":1349,"level":15,"item_num":30,"spirit_num":1500000,"rate":50,"prop_num1":1123,"prop_num2":46}`,
			`{"id":4,"tid":1349,"level":16,"item_num":50,"spirit_num":1600000,"rate":45,"prop_num1":1139,"prop_num2":47}`,
		},
	})
	gear := &domainitem.Item{
		ID: 10, CharacterID: 1, TemplateID: 1349, ItemType: domainitem.ItemTypeEquipment,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1, IsBound: true, StarLevel: 20, ColorCode: 4,
		Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": 1114, "mainProp2": 11, "mainPropNum2": 46, "flag": `{"stageAdd":15}`},
	}
	stone := &domainitem.Item{
		ID: 20, CharacterID: 1, TemplateID: domainmw.StoneStageEight, ItemType: domainitem.ItemTypeConsumable,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 50,
	}
	asymGear := &domainitem.Item{
		ID: 11, CharacterID: 1, TemplateID: 1349, ItemType: domainitem.ItemTypeEquipment,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 2, StackCount: 1, IsBound: true, StarLevel: 20, ColorCode: 4,
		Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": 1111, "mainProp2": 11, "mainPropNum2": 47},
	}

	chars := memrepo.NewCharacters(&domainchar.Character{ID: 1, Level: 100, BagSlotNum: 1, Spirituality: "2000000"})
	items := memrepo.NewItems(gear, stone, asymGear)
	itemSvc := appitem.NewService(items, zap.NewNop())
	itemSvc.SetCharacterRepository(chars)
	itemSvc.SetGameDataManager(data)
	mwSvc := NewService(itemSvc, data, zap.NewNop())
	mwSvc.SetRoll(func() float64 { return 0 })

	ctx := context.Background()
	res, err := mwSvc.Stage(ctx, 1, 10, 20)
	if err != nil {
		t.Fatalf("calibration Stage failed: %v", err)
	}
	if !res.Success {
		t.Fatalf("calibration must report Success=true")
	}
	if domainmw.PropInt(res.Gear, domainmw.PropKeyMainPropNum1) != 1123 || domainmw.PropInt(res.Gear, domainmw.PropKeyMainPropNum2) != 46 {
		t.Fatalf("expected calibrated 1123/46, got %d/%d", domainmw.PropInt(res.Gear, domainmw.PropKeyMainPropNum1), domainmw.PropInt(res.Gear, domainmw.PropKeyMainPropNum2))
	}
	if domainmw.ParseMainFlag(res.FlagStr).StageAdd != 15 {
		t.Fatalf("calibration must preserve StageAdd=15, got %q", res.FlagStr)
	}
	if res.StoneLeft != 50 {
		t.Fatalf("calibration must return real StoneLeft=50 (not Ledger.Left 0), got %d", res.StoneLeft)
	}
	if st, _ := items.FindByID(ctx, 20); st.StackCount != 50 {
		t.Fatalf("calibration must not consume stone: got %d", st.StackCount)
	}
	if ch, _ := chars.FindByID(ctx, 1); ch.Spirituality != "2000000" {
		t.Fatalf("calibration must not consume spirit: got %q", ch.Spirituality)
	}

	res2, err := mwSvc.Stage(ctx, 1, 10, 20)
	if err != nil {
		t.Fatalf("second (paid) Stage failed: %v", err)
	}
	if res2.StoneLeft != 0 {
		t.Fatalf("paid level 16 must consume 50 stones leaving 0, got %d", res2.StoneLeft)
	}
	if ch, _ := chars.FindByID(ctx, 1); ch.Spirituality != "400000" {
		t.Fatalf("paid level 16 must consume 1600000 spirit leaving 400000, got %q", ch.Spirituality)
	}

	resAsym, err := mwSvc.Stage(ctx, 1, 11, 20)
	if err != nil {
		t.Fatalf("asymmetric calibration failed: %v", err)
	}
	if gotHP, gotSpd := domainmw.PropInt(resAsym.Gear, domainmw.PropKeyMainPropNum1), domainmw.PropInt(resAsym.Gear, domainmw.PropKeyMainPropNum2); gotHP < 1111 || gotSpd < 47 || gotHP != 1139 || gotSpd != 47 {
		t.Fatalf("asymmetric calibration must pick row 16 (1139/47) without lowering either stat, got %d/%d", gotHP, gotSpd)
	}
}
