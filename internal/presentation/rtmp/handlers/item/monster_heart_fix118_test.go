// FIX_118 Part A handler tests: UseItem and UseMultiItem push updateMonsterHeartPanel on Flash and H5.
package item

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/testsupport/memrepo"
)

type fix118HandlerMHGranter struct {
	count int
}

func (g *fix118HandlerMHGranter) AddHeartToBag(_ context.Context, _ int64, heartType, heartID, count int) (map[string]interface{}, error) {
	g.count += count
	return map[string]interface{}{
		"bag": map[string]interface{}{
			"lon": map[string]interface{}{
				fmt.Sprint(heartID): map[string]interface{}{
					"itemId": heartID,
					"n":      g.count,
				},
			},
		},
		"data": map[string]interface{}{},
	}, nil
}

func (g *fix118HandlerMHGranter) RemoveHeartFromBag(_ context.Context, _ int64, _, _, count int) error {
	g.count -= count
	return nil
}

func TestFIX118_MonsterHeartKeyPushFlashAndH5(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		char := &domainchar.Character{ID: 1, Name: "MH", Level: 100}
		key := &domainitem.Item{
			ID:          700,
			CharacterID: 1,
			TemplateID:  5834,
			ItemType:    domainitem.ItemTypeConsumable,
			SlotType:    domainitem.SlotTypeBag,
			SlotIndex:   0,
			StackCount:  5,
		}
		repo := memrepo.NewItems(key)
		h, ctx := buildItemTestHandlerWithRepo(t, char, repo)
		out := &fix44Transport{kind: protocol}
		ctx.Connection.SetTransport(out)
		h.sendCallbackFn = nil

		rawItem, _ := json.Marshal(map[string]interface{}{
			"id": 5834, "name": "Ma Tâm (Bảo Thạch Tử Vong) [Đỏ]", "type": 550, "use_type": 1, "propl_num": 1896, "color": 5, "description": "Túi Ma Tâm",
		})
		rawHeart, _ := json.Marshal(map[string]interface{}{
			"id": 1896, "name": "Bảo Thạch Địa Ngục (Tử Thần)", "type": 6, "color": 5,
		})
		_ = h.gameData.GetCache().LoadTable("TBL_ITEM_TEMPLATE", []json.RawMessage{rawItem})
		_ = h.gameData.GetCache().LoadTable("TBL_CREATUREH_HEART", []json.RawMessage{rawHeart})

		granter := &fix118HandlerMHGranter{}
		h.itemService.SetMonsterHeartService(granter)

		if _, err := h.UseItem(ctx, []interface{}{float64(1), float64(-1), float64(key.ID)}); err != nil {
			t.Fatalf("UseItem error = %v", err)
		}
		if granter.count != 1 {
			t.Fatalf("after UseItem: heart count=%d, want 1", granter.count)
		}
		pushes := out.all("updateMonsterHeartPanel")
		if len(pushes) != 1 {
			t.Fatalf("after UseItem (%s): expected 1 updateMonsterHeartPanel push, got %d", protocol, len(pushes))
		}

		if _, err := h.UseMultiItem(ctx, []interface{}{float64(1), float64(-1), float64(key.ID), float64(3)}); err != nil {
			t.Fatalf("UseMultiItem error = %v", err)
		}
		if granter.count != 4 {
			t.Fatalf("after UseMultiItem(3): heart count=%d, want 4", granter.count)
		}
		left, _ := repo.FindByID(context.Background(), key.ID)
		if left == nil || left.StackCount != 1 {
			t.Fatalf("after UseMultiItem(3): key remaining=%+v, want 1", left)
		}
		pushes = out.all("updateMonsterHeartPanel")
		if len(pushes) != 2 {
			t.Fatalf("after UseMultiItem (%s): expected 2 updateMonsterHeartPanel pushes, got %d", protocol, len(pushes))
		}
		lastWire, _ := pushes[1][0].(map[string]interface{})
		bag, _ := lastWire["bag"].(map[string]interface{})
		lon, _ := bag["lon"].(map[string]interface{})
		entry, _ := lon["1896"].(map[string]interface{})
		if entry["n"] != 4 {
			t.Fatalf("final updateMonsterHeartPanel count=%v, want 4", entry["n"])
		}
	})
}
