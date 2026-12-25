// FIX_62(N1): trade item DTO builder emits BuildClientItemDTO so artifacts (kind=8) omit preNameType and report holeNum=0.
package trade

import (
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX62N1_TradeUsesItemDTOBuilder(t *testing.T) {
	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	itemSvc.SetGameDataManager(memrepo.GameData(t, map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {`{"id":2300,"kind":8,"type":800,"position":15,"reqLevel":50,"name":"Thần Khí"}`},
	}))
	svc := NewService(nil, nil, nil, zap.NewNop())
	svc.SetItemDTOBuilder(itemSvc.BuildClientItemDTO)

	artifact := &domainitem.Item{
		ID: 296, CharacterID: 1, TemplateID: 2300, ItemType: domainitem.ItemTypeEquipment,
		SlotType: domainitem.SlotTypeBag, StackCount: 1, ColorCode: 5, StarLevel: 13, IsBound: true,
		Properties: map[string]interface{}{"preNameType": 4, "colorCode": 4, "color": 3, "t1": 4802},
	}
	list := svc.toItemDTOMapList([]*domainitem.Item{artifact})
	if len(list) != 1 {
		t.Fatalf("len = %d, want 1", len(list))
	}
	if _, hasPrefix := list[0]["preNameType"]; hasPrefix {
		t.Fatalf("trade DTO unexpectedly has preNameType=%v", list[0]["preNameType"])
	}
	if list[0]["holeNum"] != 0 || list[0]["color"] != 4 || list[0]["colorCode"] != 5 {
		t.Fatalf("trade DTO = %#v, want holeNum=0 color=4 colorCode=5", list[0])
	}
}
