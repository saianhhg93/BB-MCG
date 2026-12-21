// FIX_39 unit tests for Wing quality ranges, Wing of Light -10%, Bind max 21%, and Lv10 scaling.
package wing

import (
	"math"
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func TestFix39_WingQualityRangesAndLightMinus10Pct(t *testing.T) {
	standardTpl := &models.EquiptTemplateTemplate{
		ID:           1676,
		Kind:         13,
		MainProp1:    11,
		MainPropNum1: 300,
		MainProp2:    1,
		MainPropNum2: 1100,
		Prop1:        6,
		PropNum1:     2300,
		Prop2:        7,
		PropNum2:     2300,
		BindPropNum:  6,
	}
	lightTpl := &models.EquiptTemplateTemplate{
		ID:           1675,
		Kind:         13,
		MainProp1:    11,
		MainPropNum1: 270,
		MainProp2:    1,
		MainPropNum2: 990,
		Prop1:        6,
		PropNum1:     2070,
		Prop2:        7,
		PropNum2:     2070,
		BindPropNum:  6,
	}

	minM, maxM := wingQualityMultiplierRange(4)
	if minM != 2.3 || maxM != 3.5 {
		t.Fatalf("Orange range = (%v, %v), want (2.3, 3.5)", minM, maxM)
	}
	if got := int(math.Round(float64(standardTpl.MainPropNum1) * maxM)); got != 1050 {
		t.Fatalf("Standard Orange max Speed = %d, want 1050", got)
	}
	if got := int(math.Round(float64(standardTpl.MainPropNum2) * maxM)); got != 3850 {
		t.Fatalf("Standard Orange max HP = %d, want 3850", got)
	}
	if got := int(math.Round(float64(standardTpl.PropNum1) * maxM)); got != 8050 {
		t.Fatalf("Standard Orange max PhysDef = %d, want 8050", got)
	}
	if got := int(math.Round(float64(lightTpl.MainPropNum1) * maxM)); got != 945 {
		t.Fatalf("Light Orange max Speed = %d, want 945", got)
	}
	if got := int(math.Round(float64(lightTpl.MainPropNum2) * maxM)); got != 3465 {
		t.Fatalf("Light Orange max HP = %d, want 3465", got)
	}
	if got := int(math.Round(float64(lightTpl.PropNum1) * maxM)); got != 7245 {
		t.Fatalf("Light Orange max PhysDef = %d, want 7245", got)
	}
	if bindMax := wingMaxBindPercentForColor(standardTpl, 4); bindMax != 21 {
		t.Fatalf("Orange bind max = %d, want 21", bindMax)
	}
	if adv10 := wingAdvanceMultiplier(10); adv10 != 1.99 {
		t.Fatalf("Lv10 advance multiplier = %v, want 1.99", adv10)
	}
	lv10Star10Speed := int(float64(int(math.Round(864*adv10Mult()))) * 2.6)
	if lv10Star10Speed < 4460 || lv10Star10Speed > 4480 {
		t.Fatalf("Lv10 10-star Speed sample = %d, want near 4472", lv10Star10Speed)
	}
}

func adv10Mult() float64 {
	return wingAdvanceMultiplier(10)
}
