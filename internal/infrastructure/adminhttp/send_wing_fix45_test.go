// FIX_45: a wing sent by a GM has fixed stats in range, and lines typed by the GM win over the roll.
package adminhttp

import (
	"testing"

	"mcgame-server/internal/domain/item"
)

func TestFix45_AdminWingHasFixedStats(t *testing.T) {
	tpl := &adminSendItemTemplate{ItemID: 3001, ItemType: item.ItemTypeEquipment, Kind: 13,
		MainProp1: 4, MainPropNum1: 100, MainProp2: 1, MainPropNum2: 200, Prop1: 6, PropNum1: 50, Prop2: 7, PropNum2: 20}
	for color := 0; color <= 6; color++ {
		for i := 0; i < 50; i++ {
			wing := buildAdminSendItemInstance(1, 0, 1, tpl, &adminSendItemOptions{}, false, color, "GM")
			want := item.ClampWingColor(color)
			if wing.ColorCode != want || wing.Properties["color"] != want {
				t.Fatalf("colour %d/%v, want %d", wing.ColorCode, wing.Properties["color"], want)
			}
			if wing.Properties["q"] != nil || wing.Properties["quality"] != nil {
				t.Fatal("quality left on a GM wing")
			}
			for key, base := range map[string]int{"mainPropNum1": 100, "mainPropNum2": 200, "propNum1": 50, "propNum2": 20} {
				low, high := item.WingStatRange(base, want, 1)
				if value, ok := wing.Properties[key].(int); !ok || value < low || value > high {
					t.Fatalf("colour %d %s = %v outside [%d,%d]", color, key, wing.Properties[key], low, high)
				}
			}
		}
	}
}
