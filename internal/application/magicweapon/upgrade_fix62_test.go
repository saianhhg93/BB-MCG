// FIX_62(A): upgrading a main artifact from 12 to 13 writes colorCode=5 and color=4 to both column and properties.
package magicweapon

import (
	"testing"

	domainitem "mcgame-server/internal/domain/item"
)

func TestFIX62A_Upgrade12To13WritesColorCodeProperty(t *testing.T) {
	gear := &domainitem.Item{
		ID:          296,
		CharacterID: 1,
		TemplateID:  700,
		ItemType:    domainitem.ItemTypeEquipment,
		SlotType:    domainitem.SlotTypeEquipped,
		SlotIndex:   14,
		StackCount:  1,
		StarLevel:   12,
		ColorCode:   4,
		IsBound:     true,
		Durability:  intPtr(100),
		Properties:  map[string]interface{}{"color": 3, "colorCode": 4},
	}
	f := newForge(t, 100000000, gear)

	if _, err := f.svc.Upgrade(f.ctx, 1, 296); err != nil {
		t.Fatalf("Upgrade(12->13): %v", err)
	}
	reloaded, err := f.items.FindByID(f.ctx, 296)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if reloaded.StarLevel != 13 {
		t.Fatalf("StarLevel = %d, want 13", reloaded.StarLevel)
	}
	if reloaded.ColorCode != 5 {
		t.Fatalf("ColorCode = %d, want 5", reloaded.ColorCode)
	}
	if got := reloaded.Properties["color"]; got != 4 {
		t.Fatalf("properties[color] = %v, want 4", got)
	}
	if got := reloaded.Properties["colorCode"]; got != 5 {
		t.Fatalf("properties[colorCode] = %v, want 5", got)
	}
	dto := f.item.BuildClientItemDTO(reloaded)
	if dto["color"] != 4 || dto["colorCode"] != 5 {
		t.Fatalf("reload DTO color=(%v,%v), want (4,5)", dto["color"], dto["colorCode"])
	}
}

func intPtr(v int) *int { return &v }
