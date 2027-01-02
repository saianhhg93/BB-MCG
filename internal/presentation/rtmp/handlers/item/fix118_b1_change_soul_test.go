// FIX_118 B1 tests for ChangeSoul offhand type split, uncapped ranges, and mode 2 mismatch refusal.
package item

import (
	"encoding/json"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

func loadFix118B1EquipTemplate(t *testing.T, b *fix51Bench, tpl models.EquiptTemplateTemplate) {
	t.Helper()
	raw, err := json.Marshal(tpl)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.h.gameData.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{raw}); err != nil {
		t.Fatal(err)
	}
}

func TestFix118B1_ChangeSoul_OffhandGroupsAndRanges(t *testing.T) {
	defenseTypes := []int{200, 201, 205}
	for _, eqType := range defenseTypes {
		tpl := models.EquiptTemplateTemplate{
			ID: 3100, Name: "Thuẫn", Kind: 1, Position: 7, Type: float64(eqType),
			ReqLevel: 70, StackMax: 1, ActivePropType: 3, ActivePropNum: 2,
		}
		gear := fix51Gear(20, 0, map[string]interface{}{"activeProp": 5, "activePropNum": 1})
		gear.TemplateID = 3100
		gear.SlotType, gear.SlotIndex = domainitem.SlotTypeBag, 30
		b := newFix51Bench(t, "ws", gear, fix51Mat(14, 1660, 200, 0))
		loadFix118B1EquipTemplate(t, b, tpl)

		sawHigh := false
		for i := 0; i < 120; i++ {
			b.char.Money = 1_000_000
			out := b.reply(b.h.ChangeSoul(b.ctx, []interface{}{float64(100), float64(14), float64(1)}))
			if out["f"] != true {
				t.Fatalf("type %d iter %d: refused %v", eqType, i, out)
			}
			newProp := out["apro"].(int)
			newVal := out["apropnum"].(int)
			if newProp < 5 || newProp > 8 {
				t.Fatalf("offhand defense pos=7 type=%d rolled attack soul %d", eqType, newProp)
			}
			if newVal > 4 {
				sawHigh = true
			}
		}
		if !sawHigh {
			t.Fatalf("offhand defense pos=7 type=%d never rolled above old cap 4", eqType)
		}
	}

	attackTypes := []int{202, 203, 204}
	for _, eqType := range attackTypes {
		tpl := models.EquiptTemplateTemplate{
			ID: 3101, Name: "Chủy Thủ", Kind: 1, Position: 7, Type: float64(eqType),
			ReqLevel: 70, StackMax: 1, ActivePropType: 1, ActivePropNum: 4,
		}
		gear := fix51Gear(20, 0, map[string]interface{}{"activeProp": 1, "activePropNum": 1})
		gear.TemplateID = 3101
		gear.SlotType, gear.SlotIndex = domainitem.SlotTypeBag, 30
		b := newFix51Bench(t, "ws", gear, fix51Mat(14, 1660, 200, 0))
		loadFix118B1EquipTemplate(t, b, tpl)

		sawHigh := false
		for i := 0; i < 120; i++ {
			b.char.Money = 1_000_000
			out := b.reply(b.h.ChangeSoul(b.ctx, []interface{}{float64(100), float64(14), float64(1)}))
			if out["f"] != true {
				t.Fatalf("type %d iter %d: refused %v", eqType, i, out)
			}
			newProp := out["apro"].(int)
			newVal := out["apropnum"].(int)
			if newProp < 1 || newProp > 4 {
				t.Fatalf("offhand attack pos=7 type=%d rolled defense soul %d", eqType, newProp)
			}
			if newVal > 6 {
				sawHigh = true
			}
		}
		if !sawHigh {
			t.Fatalf("offhand attack pos=7 type=%d never rolled above old cap 6", eqType)
		}
	}
}

func TestFix118B1_ChangeSoul_Mode2RefusesMismatchedGroupWithoutCost(t *testing.T) {
	tpl := models.EquiptTemplateTemplate{
		ID: 3102, Name: "Thuẫn", Kind: 1, Position: 7, Type: 200,
		ReqLevel: 70, StackMax: 1, ActivePropType: 3, ActivePropNum: 2,
	}
	gear := fix51Gear(20, 0, map[string]interface{}{"activeProp": 3, "activePropNum": 2})
	gear.TemplateID = 3102
	gear.SlotType, gear.SlotIndex = domainitem.SlotTypeBag, 30
	b := newFix51Bench(t, "ws", gear, fix51Mat(14, 1660, 5, 0))
	loadFix118B1EquipTemplate(t, b, tpl)

	out := b.reply(b.h.ChangeSoul(b.ctx, []interface{}{float64(100), float64(14), float64(2)}))
	if out["f"] != false {
		t.Fatalf("mode 2 on mismatched pos=7 type=200 soul=3 must refuse, got %v", out)
	}
	if b.items.Total(1660) != 5 {
		t.Fatalf("stones deducted on refusal: got %d, want 5", b.items.Total(1660))
	}
	if b.char.Money != 1_000_000 {
		t.Fatalf("silver deducted on refusal: got %d, want 1000000", b.char.Money)
	}
	if gotSoul, gotVal := changeSoulReadCurrentProp(b.items.Get(100)); gotSoul != 3 || gotVal != 2 {
		t.Fatalf("item soul mutated on refusal: got (%d, %d), want (3, 2)", gotSoul, gotVal)
	}
}

func TestFix118B1_ChangeSoul_Mode2ReachesNewMaxAndNeverLowers(t *testing.T) {
	tpl := models.EquiptTemplateTemplate{
		ID: 3103, Name: "Giáp", Kind: 1, Position: 2, Type: 102,
		ReqLevel: 70, StackMax: 1, ActivePropType: 8, ActivePropNum: 4,
	}
	gear := fix51Gear(20, 0, map[string]interface{}{"activeProp": 8, "activePropNum": 3})
	gear.TemplateID = 3103
	gear.SlotType, gear.SlotIndex = domainitem.SlotTypeBag, 30
	b := newFix51Bench(t, "ws", gear, fix51Mat(14, 1660, 300, 0))
	loadFix118B1EquipTemplate(t, b, tpl)

	maxSeen := 0
	for i := 0; i < 120; i++ {
		b.char.Money = 1_000_000
		prevSoul, prevVal := changeSoulReadCurrentProp(b.items.Get(100))
		out := b.reply(b.h.ChangeSoul(b.ctx, []interface{}{float64(100), float64(14), float64(2)}))
		if out["f"] != true {
			t.Fatalf("iter %d: refused %v", i, out)
		}
		rolled := out["apro"].(int)
		if out["apropnum"].(int) != prevVal {
			t.Fatalf("iter %d: mode 2 apropnum = %v, want old %d", i, out["apropnum"], prevVal)
		}
		if rolled > maxSeen {
			maxSeen = rolled
		}
		curSoul, curVal := changeSoulReadCurrentProp(b.items.Get(100))
		if curSoul != prevSoul {
			t.Fatalf("iter %d: mode 2 changed soul type from %d to %d", i, prevSoul, curSoul)
		}
		if curVal < prevVal {
			t.Fatalf("iter %d: mode 2 lowered soul value from %d to %d", i, prevVal, curVal)
		}
	}
	if maxSeen <= 6 {
		t.Fatalf("mode 2 type 8 max rolled = %d, expected > 6 (up to 16)", maxSeen)
	}
}
