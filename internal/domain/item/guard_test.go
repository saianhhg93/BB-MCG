// Tests the guard key inside the flag of a piece of gear.
package item

import (
	"strings"
	"testing"
)

func TestGuardKeepsTheOtherFlagValues(t *testing.T) {
	gear := &Item{ItemType: ItemTypeEquipment, Properties: map[string]interface{}{"flag": `{"sublimeId":3,"curRescode":"77"}`}}
	gear.SetGuarded(true)
	raw := gear.Properties["flag"].(string)
	if !gear.Guarded() || !strings.Contains(raw, `"isLock":1`) || !strings.Contains(raw, `"sublimeId":3`) || !strings.Contains(raw, `"curRescode":"77"`) {
		t.Fatalf("flag after guarding: %s", raw)
	}
	gear.SetGuarded(false)
	raw = gear.Properties["flag"].(string)
	if gear.Guarded() || strings.Contains(raw, "isLock") || !strings.Contains(raw, `"sublimeId":3`) {
		t.Fatalf("flag after releasing: %s", raw)
	}
}

func TestGuardIsOnlyForGear(t *testing.T) {
	var none *Item
	if none.Guarded() || (&Item{ItemType: ItemTypeEquipment}).Guarded() {
		t.Fatal("a missing item or flag counts as guarded")
	}
	if (&Item{ItemType: ItemTypeMaterial, Properties: map[string]interface{}{"flag": `{"isLock":1}`}}).Guarded() {
		t.Fatal("a material counts as guarded")
	}
	bare := &Item{ItemType: ItemTypeEquipment}
	bare.SetGuarded(true)
	bare.SetGuarded(false)
	if bare.Properties["flag"] != "" {
		t.Fatalf("an empty flag must stay an empty string, got %v", bare.Properties["flag"])
	}
}
