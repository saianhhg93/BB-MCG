// FIX_118 B1 test verifying RefreshAndPushCharacterStats applies soul types 1-8 including new uncapped values.
package item

import (
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func TestFix118B1_RefreshAndPushCharacterStats_SoulTypes1To8(t *testing.T) {
	cases := []struct {
		name      string
		soulType  int
		soulValue int
		checkKey  string
		wantDelta float64
	}{
		{"atk_pct_14", 1, 14, "finalAttack", 1},
		{"matk_pct_14", 2, 14, "finalMAttack", 1},
		{"crit_6", 3, 6, "finalCritical", 6},
		{"defy_6", 4, 6, "finalDefy", 6},
		{"reduce1_14", 5, 14, "finalReduceHurt1", 14},
		{"reduce2_14", 6, 14, "finalReduceHurt2", 14},
		{"reduce_all_8", 7, 8, "finalReduceHurt1", 8},
		{"hp_pct_16", 8, 16, "finalHp", 1},
	}

	toFloat := func(v interface{}) float64 {
		switch n := v.(type) {
		case int:
			return float64(n)
		case int64:
			return float64(n)
		case float64:
			return n
		default:
			return 0
		}
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gear := fix51Gear(20, 0, map[string]interface{}{
				"mainProp1": 4, "mainPropNum1": 100,
				"mainProp2": 5, "mainPropNum2": 100,
				"activeProp": tc.soulType, "activePropNum": tc.soulValue,
			})
			gear.TemplateID = 3200
			gear.SlotType, gear.SlotIndex = domainitem.SlotTypeEquipped, 5

			baseGear := gear.Clone()
			delete(baseGear.Properties, "activeProp")
			delete(baseGear.Properties, "activePropNum")

			tpl := models.EquiptTemplateTemplate{
				ID: 3200, Name: "SoulGear", Kind: 1, Position: 6, ReqLevel: 70, StackMax: 1, ActiveEquipID: 0,
			}

			bBase := newFix51Bench(t, "rtmp", baseGear)
			loadFix118B1EquipTemplate(t, bBase, tpl)
			bBase.char.Strength, bBase.char.Intelligence, bBase.char.Stamina = 20, 20, 20
			bBase.char.RecalculateStats()
			baseWire := &fix115bWire{}
			bBase.ctx.Connection.SetTransport(baseWire)
			rtmputils.RefreshAndPushCharacterStats(bBase.ctx, bBase.h.itemService, bBase.char)

			bSoul := newFix51Bench(t, "rtmp", gear)
			loadFix118B1EquipTemplate(t, bSoul, tpl)
			bSoul.char.Strength, bSoul.char.Intelligence, bSoul.char.Stamina = 20, 20, 20
			bSoul.char.RecalculateStats()
			soulWire := &fix115bWire{}
			bSoul.ctx.Connection.SetTransport(soulWire)
			rtmputils.RefreshAndPushCharacterStats(bSoul.ctx, bSoul.h.itemService, bSoul.char)

			viewOf := func(w *fix115bWire) map[string]interface{} {
				for _, call := range w.calls {
					if call.method == "onInitViewProp" && len(call.args) > 0 {
						if m, ok := call.args[0].(map[string]interface{}); ok {
							return m
						}
					}
				}
				t.Fatalf("missing onInitViewProp callback")
				return nil
			}

			baseProps := viewOf(baseWire)
			soulProps := viewOf(soulWire)
			gotDelta := toFloat(soulProps[tc.checkKey]) - toFloat(baseProps[tc.checkKey])
			if tc.soulType == 1 || tc.soulType == 2 || tc.soulType == 8 {
				if gotDelta <= 0 {
					t.Fatalf("soul %d=%d: %s base=%v withSoul=%v expected increase", tc.soulType, tc.soulValue, tc.checkKey, baseProps[tc.checkKey], soulProps[tc.checkKey])
				}
			} else {
				if gotDelta != tc.wantDelta {
					t.Fatalf("soul %d=%d: %s delta=%v, want %v (base=%v soul=%v)", tc.soulType, tc.soulValue, tc.checkKey, gotDelta, tc.wantDelta, baseProps[tc.checkKey], soulProps[tc.checkKey])
				}
			}
			if tc.soulType == 7 {
				d2 := toFloat(soulProps["finalReduceHurt2"]) - toFloat(baseProps["finalReduceHurt2"])
				if d2 != float64(tc.soulValue) {
					t.Fatalf("soul 7=%d: finalReduceHurt2 delta=%v, want %d", tc.soulValue, d2, tc.soulValue)
				}
			}
		})
	}
}
