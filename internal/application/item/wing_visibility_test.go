// Unit tests for wing visibility setting parsing and appearance masking.
package item

import (
	"context"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

func TestWingHiddenFromSettingsTypes(t *testing.T) {
	cases := []struct {
		name string
		val  interface{}
		want bool
	}{
		{"bool true", true, true},
		{"bool false", false, false},
		{"int 1", 1, true},
		{"int 0", 0, false},
		{"int64 1", int64(1), true},
		{"float64 1.0", float64(1.0), true},
		{"float64 0.0", float64(0.0), false},
		{"string 1", "1", true},
		{"string true", "true", true},
		{"string empty", "", false},
		{"nil", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			settings := map[string]interface{}{"wingHide": tc.val}
			if got := WingHiddenFromSettings(settings); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			if got := DressHiddenFromSettings(map[string]interface{}{"dressHide": tc.val}); got != tc.want {
				t.Fatalf("dress got %v, want %v", got, tc.want)
			}
		})
	}
	if WingHiddenFromSettings(nil) {
		t.Fatal("nil settings must return false")
	}
	if WingHiddenFromCharacter(nil) {
		t.Fatal("nil character must return false")
	}
}

func TestApplyWingVisibilityDoesNotTouchEquipOrOtherCodes(t *testing.T) {
	orig := CharacterAppearance{
		WeaponResCode: 1001,
		DressResCode:  2002,
		FlyerResCode:  3003,
		WingResCode:   2070390001001,
		EquiptList:    map[string]interface{}{"22": map[string]interface{}{"id": 99}},
	}
	hidden := ApplyWingVisibilityToAppearance(orig, true)
	if hidden.WingResCode != 0 {
		t.Fatalf("hidden WingResCode = %d, want 0", hidden.WingResCode)
	}
	if hidden.WeaponResCode != orig.WeaponResCode || hidden.DressResCode != orig.DressResCode || hidden.FlyerResCode != orig.FlyerResCode {
		t.Fatal("non-wing appearance fields changed")
	}
	if len(hidden.EquiptList) != 1 {
		t.Fatal("EquiptList changed")
	}
	shown := ApplyWingVisibilityToAppearance(orig, false)
	if shown.WingResCode != orig.WingResCode {
		t.Fatalf("shown WingResCode = %d, want %d", shown.WingResCode, orig.WingResCode)
	}
}

func TestResolveBattleAppearanceHidesWing(t *testing.T) {
	w := newFix43World(t, nil, []models.EquiptTemplateTemplate{
		{ID: 1675, Position: equipmentPositionWing, ResCode: 2070390001001},
	}, nil)
	w.repo.items[10] = &domainitem.Item{
		ID: 10, CharacterID: w.char.ID, TemplateID: 1675,
		SlotType: domainitem.SlotTypeEquipped, SlotIndex: 0,
	}
	w.char.PMProcessData = map[string]interface{}{
		"interfaceData": map[string]interface{}{"wingHide": 1},
	}

	raw := w.svc.BuildCharacterAppearance(context.Background(), w.char.ID, w.char.Gender)
	if raw.WingResCode != 2070390001001 {
		t.Fatalf("BuildCharacterAppearance must keep real WingResCode, got %d", raw.WingResCode)
	}
	battle := w.svc.ResolveBattleAppearance(context.Background(), w.char)
	if battle.WingResCode != 0 {
		t.Fatalf("ResolveBattleAppearance must hide wing, got %d", battle.WingResCode)
	}
}
