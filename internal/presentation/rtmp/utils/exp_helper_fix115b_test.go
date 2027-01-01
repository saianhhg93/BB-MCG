// FIX_115 Track B test verifying level-up emits onUPP once and includes onInitViewProp.
package utils

import (
	"testing"

	domainchar "mcgame-server/internal/domain/character"
)

func TestFIX115B_SendExpAndLevelUpCallbacks_EmitsSingleUPPAndInitViewProp(t *testing.T) {
	char := &domainchar.Character{
		ID:         7,
		Level:      20,
		Strength:   30,
		MaxVigor:   120,
		AttrPoints: 5,
		Ee:         "6",
		En:         4,
		Ef:         false,
	}
	bonuses := domainchar.NewEquipmentStatBonuses()
	bonuses.AddFlat(domainchar.PropAttack, 50)

	sender := &expTestSender{}
	SendExpAndLevelUpCallbacksWithEquipment(sender, char, 0, true, &bonuses)

	uppCount := 0
	initViewCount := 0
	var uppProps map[string]interface{}
	var initProps map[string]interface{}

	for _, call := range sender.calls {
		switch call.method {
		case "onUPP":
			uppCount++
			if body, ok := call.args[0].(map[string]interface{}); ok {
				if p, ok := body["property"].(map[string]interface{}); ok {
					uppProps = p
				}
			}
		case "onInitViewProp":
			initViewCount++
			if p, ok := call.args[0].(map[string]interface{}); ok {
				initProps = p
			}
		}
	}

	if uppCount != 1 {
		t.Fatalf("onUPP count = %d, want 1", uppCount)
	}
	if initViewCount != 1 {
		t.Fatalf("onInitViewProp count = %d, want 1", initViewCount)
	}
	if uppProps == nil || initProps == nil {
		t.Fatalf("missing property maps: upp=%v init=%v", uppProps != nil, initProps != nil)
	}
	if uppProps["finalAttack"] != initProps["finalAttack"] {
		t.Fatalf("finalAttack mismatch: onUPP=%v onInitViewProp=%v", uppProps["finalAttack"], initProps["finalAttack"])
	}
}
