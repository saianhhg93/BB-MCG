// Tests for FIX_62(A) display-name prefix helpers skipping magic weapon artifacts (kind = 8).
package item

import "testing"

func TestFIX62A_FormatEquipmentDisplayNameForKind(t *testing.T) {
	if got := FormatEquipmentDisplayNameForKind("Thần Khí", 5, MagicWeaponKind); got != "Thần Khí" {
		t.Fatalf("artifact name = %q, want %q", got, "Thần Khí")
	}
	if got := FormatEquipmentDisplayNameWithCurrentForKind("Thần Khí", 4, 5, MagicWeaponKind); got != "Thần Khí" {
		t.Fatalf("artifact name with current = %q, want %q", got, "Thần Khí")
	}
	if got := FormatEquipmentDisplayNameFromQualityForKind("Thần Khí", 25, MagicWeaponKind); got != "Thần Khí" {
		t.Fatalf("artifact name from quality = %q, want %q", got, "Thần Khí")
	}
	if got := FormatEquipmentDisplayNameForKind("Kiếm Sắt", 5, 1); got != "Trác Việt Kiếm Sắt" {
		t.Fatalf("normal gear name = %q, want %q", got, "Trác Việt Kiếm Sắt")
	}
}

func TestFIX62A_ToDTOColumnColorCodeWins(t *testing.T) {
	it := &Item{
		ID:         296,
		TemplateID: 2300,
		ItemType:   ItemTypeEquipment,
		SlotType:   SlotTypeEquipped,
		SlotIndex:  14,
		StarLevel:  13,
		ColorCode:  5,
		IsBound:    true,
		Properties: map[string]interface{}{
			"color":       3,
			"colorCode":   4,
			"preNameType": 4,
			"t1":          4802,
			"t2":          4808,
			"t3":          4867,
		},
	}

	dto := it.ToDTO()
	if got := displayIntValue(dto["colorCode"]); got != 5 {
		t.Fatalf("dto[colorCode] = %v, want 5", dto["colorCode"])
	}
	if got := displayIntValue(dto["t1"]); got != 4802 {
		t.Fatalf("dto[t1] = %v, want 4802", dto["t1"])
	}
	if got := displayIntValue(dto["t2"]); got != 4808 {
		t.Fatalf("dto[t2] = %v, want 4808", dto["t2"])
	}
	if got := displayIntValue(dto["t3"]); got != 4867 {
		t.Fatalf("dto[t3] = %v, want 4867", dto["t3"])
	}
}
