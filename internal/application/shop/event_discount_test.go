// Tests of the event discount: which slots it reaches, rounding, sales on the slot and boxes that pay out gold.
package shop

import (
	"testing"
	"time"

	"mcgame-server/internal/gamedata/models"
)

func TestEventDiscountPrices(t *testing.T) {
	percent := 20
	SetEventDiscount(nil, func() int { return percent })
	defer SetEventDiscount(nil, nil)
	low, high := 50.0, 95.0
	for name, tc := range map[string]struct {
		slot models.ShopSlotTemplate
		want int64
		sale bool
	}{
		"mall":               {models.ShopSlotTemplate{Sid: 36, Gold: 100}, 80, true},
		"rounded up":         {models.ShopSlotTemplate{Sid: 36, Gold: 3}, 3, false},
		"never free":         {models.ShopSlotTemplate{Sid: 36, Gold: 1}, 1, false},
		"other shop":         {models.ShopSlotTemplate{Sid: 12, Gold: 100}, 100, false},
		"event currency":     {models.ShopSlotTemplate{Sid: 35, Gold: 100, PType1: 29, PNum1: 5}, 100, false},
		"slot sale is lower": {models.ShopSlotTemplate{Sid: 36, Gold: 100, SalePrice: &low}, 50, true},
		"event is lower":     {models.ShopSlotTemplate{Sid: 36, Gold: 100, SalePrice: &high}, 80, true},
	} {
		gold, _, _, _, sale := EffectiveSlotComponents(&tc.slot, time.Now())
		if gold != tc.want || sale != tc.sale {
			t.Errorf("%s: gold %d sale %v, want %d %v", name, gold, sale, tc.want, tc.sale)
		}
	}
	percent = 0
	if gold, _, _, _, sale := EffectiveSlotComponents(&models.ShopSlotTemplate{Sid: 36, Gold: 100}, time.Now()); gold != 100 || sale {
		t.Fatalf("after the event: gold %d sale %v", gold, sale)
	}
}
