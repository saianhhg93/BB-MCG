// FIX_115 Part A test: non-equipment negative ColorCode must serialize as color 0 so Flash/H5 auto-slot materials match q6=0.
package item

import "testing"

func TestFix115_MaterialNegativeColorNormalizedToZeroInDTO(t *testing.T) {
	mat := &Item{
		ID:         1,
		TemplateID: 16,
		ItemType:   ItemTypeMaterial,
		SlotType:   SlotTypeBag,
		SlotIndex:  0,
		StackCount: 5,
		ColorCode:  -1,
		Properties: map[string]interface{}{},
	}
	dto := mat.ToDTO()
	if got, ok := dto["color"].(int); !ok || got != 0 {
		t.Fatalf("expected dto[\"color\"] == 0 for material with ColorCode=-1, got %#v", dto["color"])
	}
}
