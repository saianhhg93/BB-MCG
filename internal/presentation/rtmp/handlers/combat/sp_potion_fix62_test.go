// FIX_62(B): SP potions resolve exact SP amounts (2427/2430/2431/2568/2569) and drop the dangerous i1/i2 fallback.
package combat

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX62B_SPPotionsAndNoI1I2Fallback(t *testing.T) {
	items := memrepo.NewItems(
		&domainitem.Item{ID: 1, CharacterID: 7, TemplateID: 2427, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, StackCount: 2},
		&domainitem.Item{ID: 2, CharacterID: 7, TemplateID: 2430, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, StackCount: 2},
		&domainitem.Item{ID: 3, CharacterID: 7, TemplateID: 2431, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, StackCount: 2},
		&domainitem.Item{ID: 4, CharacterID: 7, TemplateID: 2568, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, StackCount: 2},
		&domainitem.Item{ID: 5, CharacterID: 7, TemplateID: 2569, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, StackCount: 2},
		&domainitem.Item{ID: 6, CharacterID: 7, TemplateID: 2435, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, StackCount: 2},
	)
	itemSvc := appitem.NewService(items, zap.NewNop())
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":2427,"name":"Kỳ Tích Thủy","type":501,"i1":2494,"i2":2492}`,
			`{"id":2430,"name":"Minh Tinh Dược Thủy","type":501,"i1":2495,"i2":2494}`,
			`{"id":2431,"name":"Ma Năng Dược Tễ","type":501,"i1":2495,"i2":2491}`,
			`{"id":2568,"name":"Địa Tinh Ma Tễ","type":501,"i1":0,"i2":0}`,
			`{"id":2569,"name":"Tinh Tinh Dược Thủy","type":501,"i1":0,"i2":0}`,
			`{"id":2435,"name":"Khu Thiên Tán","type":501,"i1":2498,"i2":2496}`,
		},
	})
	h := newBattleItemHandler(context.Background(), 7, itemSvc, gd, zap.NewNop())
	target := &combatdomain.Participant{ID: "7", Level: 50, MaxHP: 1000, MaxMP: 500, MaxSP: 150}

	want := map[int]int{1: 15, 2: 20, 3: 25, 4: 35, 5: 50}
	for itemID, wantSP := range want {
		res := h.ExecuteItemUse(combatdomain.ItemUseRequest{
			OwnerID:      7,
			OwnerAlive:   true,
			BattleActive: true,
			Target:       target,
			ItemID:       itemID,
		})
		if !res.Consumed || res.HPRestored != 0 || res.MPRestored != 0 || res.SPRestored != wantSP {
			t.Fatalf("item %d: got %+v, want sp=%d consumed=true", itemID, res, wantSP)
		}
	}

	res := h.ExecuteItemUse(combatdomain.ItemUseRequest{
		OwnerID:      7,
		OwnerAlive:   true,
		BattleActive: true,
		Target:       target,
		ItemID:       6,
	})
	if res.Consumed || res.HPRestored != 0 || res.MPRestored != 0 || res.SPRestored != 0 {
		t.Fatalf("item 2435 (i1/i2 fallback): got %+v, want all zero and not consumed", res)
	}
	reloaded, err := items.FindByID(context.Background(), 6)
	if err != nil || reloaded.StackCount != 2 {
		t.Fatalf("item 2435 stack = %d err=%v, want untouched stack=2", reloaded.StackCount, err)
	}
}
