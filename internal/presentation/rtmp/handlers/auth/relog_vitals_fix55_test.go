// FIX_55: the login payload keeps the HP and MP of the character and only cuts them to the maximum with everything worn.
package auth

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX55_LoginKeepsVitals(t *testing.T) {
	gear := &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 5000, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeEquipped, StackCount: 1,
		Properties: map[string]interface{}{"mainProp1": 1, "mainPropNum1": 1966083, "mainProp2": 2, "mainPropNum2": 500000}}
	items := appitem.NewService(memrepo.NewItems(gear), zap.NewNop())
	for _, tc := range []struct{ hp, mp, wantHP, wantMP int }{
		{1733748, 450000, 1733748, 450000}, {1, 0, 1, 0}, {99999999, 99999999, -1, -1},
	} {
		char := &character.Character{ID: 1, Name: "hero", Level: 80, CurrentHP: tc.hp, CurrentMP: tc.mp}
		char.RecalculateStats()
		if char.MaxHP >= tc.hp && tc.hp > 1 {
			t.Fatalf("the ungeared maximum %d does not test anything", char.MaxHP)
		}
		h := &Handler{itemService: items, charService: appchar.NewService(memrepo.NewCharacters(char), zap.NewNop()), logger: zap.NewNop()}
		data := h.buildOnChooseCharactorPayload(context.Background(), char)["cData"].(map[string]interface{})
		if tc.wantHP < 0 {
			tc.wantHP, tc.wantMP = data["hpMax"].(int), data["mpMax"].(int)
		}
		if data["currentHp"] != tc.wantHP || data["currentMp"] != tc.wantMP || data["hpMax"].(int) < 1966083 {
			t.Fatalf("hp %v/%v mp %v/%v, want %d and %d", data["currentHp"], data["hpMax"], data["currentMp"], data["mpMax"], tc.wantHP, tc.wantMP)
		}
	}
}
