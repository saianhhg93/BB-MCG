// FIX_78 Part C handler tests (#12, #13): C1 calibration message and C2 RepairAll missing-stone notice.
package magicweapon

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	appmw "mcgame-server/internal/application/magicweapon"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX78C2_RepairAllReportsMissingStones(t *testing.T) {
	data := memrepo.GameData(t, map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {
			`{"id":1349,"kind":8,"type":800,"position":15,"mainProp1":1,"mainPropNum1":1114,"mainProp2":11,"mainPropNum2":46}`,
		},
		"TBL_ITEM_TEMPLATE": {
			`{"id":2330,"kind":5,"stackMax":999}`,
		},
	})
	dLow, dMax := 10, 100
	var seedItems []*domainitem.Item
	var itemIDs []interface{}
	for i := 1; i <= 6; i++ {
		cur := dLow
		seedItems = append(seedItems, &domainitem.Item{
			ID: int64(i), CharacterID: 1, TemplateID: 1349, ItemType: domainitem.ItemTypeEquipment,
			SlotType: domainitem.SlotTypeBag, SlotIndex: i - 1, StackCount: 1,
			Durability: &cur, MaxDurability: &dMax,
		})
		itemIDs = append(itemIDs, float64(i))
	}
	full := dMax
	seedItems = append(seedItems, &domainitem.Item{
		ID: 7, CharacterID: 1, TemplateID: 1349, ItemType: domainitem.ItemTypeEquipment,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 6, StackCount: 1,
		Durability: &full, MaxDurability: &dMax,
	})
	itemIDs = append(itemIDs, float64(7))
	seedItems = append(seedItems, &domainitem.Item{
		ID: 50, CharacterID: 1, TemplateID: domainmw.StoneRepair, ItemType: domainitem.ItemTypeConsumable,
		SlotType: domainitem.SlotTypeBag, SlotIndex: 7, StackCount: 1,
	})

	chars := memrepo.NewCharacters(&domainchar.Character{ID: 1, Level: 100, BagSlotNum: 1})
	itemSvc := appitem.NewService(memrepo.NewItems(seedItems...), zap.NewNop())
	itemSvc.SetCharacterRepository(chars)
	itemSvc.SetGameDataManager(data)
	mwSvc := appmw.NewService(itemSvc, data, zap.NewNop())
	h := NewHandler(mwSvc, itemSvc, appchar.NewService(chars, zap.NewNop()), data, zap.NewNop())

	w := newCountWire("rtmp")
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(w)
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn}

	_, err := h.MagicWeaponAllRepair(ctx, []interface{}{itemIDs, []interface{}{float64(50)}})
	if err != nil {
		t.Fatalf("MagicWeaponAllRepair err: %v", err)
	}
	wantMsg := "Không đủ đá, còn 5 Thần khí chưa sửa."
	found := false
	for _, args := range w.all["onSystemMidMsgOrNote"] {
		if len(args) > 0 && args[0] == wantMsg {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected notice %q, got %#v", wantMsg, w.all["onSystemMidMsgOrNote"])
	}
}
