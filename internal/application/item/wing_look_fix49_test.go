// FIX_49 regression test of the wing model a character shows: the saved look in any number form, or the wing's own model
// when the saved one was never published.
package item

import (
	"fmt"
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func TestFix49_WingLookFallsBackToAnExistingModel(t *testing.T) {
	own := map[string]float64{"light": 2070390001001, "peacock": 2070390061003}
	for _, tc := range []struct {
		wing, saved string
		want        int64
	}{
		{"light", `{"curRescode":2070390001002}`, 2070390001002},
		{"light", `{"curRescode":"2070390001003"}`, 2070390001003},
		{"light", `{"curRescode":0}`, 2070390001001},
		{"light", `{"level":3}`, 2070390001001},
		{"light", ``, 2070390001001},
		{"peacock", `{"curRescode":2070390061004}`, 2070390061003},
		{"peacock", `{"curRescode":2070390033003}`, 2070390033003},
		{"peacock", `{"curRescode":"abc"}`, 2070390061003},
	} {
		t.Run(fmt.Sprint(tc.wing, tc.saved), func(t *testing.T) {
			tpl := &models.EquiptTemplateTemplate{ResCode: own[tc.wing]}
			if got := resolveWingAppearanceResCode(map[string]interface{}{"flag": tc.saved}, tpl); got != tc.want {
				t.Fatalf("wing shows %d, want %d", got, tc.want)
			}
		})
	}
}
