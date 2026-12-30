// Tests that the crit chances of fairy growth follow the settings and that silver never gets the big crit.
package fairy

import "testing"

func TestCritRates(t *testing.T) {
	s := &Service{}
	if big, small := s.critRates(); big != 5 || small != 15 {
		t.Fatalf("original rates = %d, %d", big, small)
	}
	s.SetCritRates(func() (int, int) { return 40, 10 })
	big, small := s.critRates()
	for _, tc := range []struct {
		roll int
		gold bool
		want int
	}{{39, true, critBig}, {40, true, critSmall}, {50, true, critNone}, {9, false, critSmall}, {10, false, critNone}} {
		if got := rollCrit(tc.roll, tc.gold, big, small); got != tc.want {
			t.Errorf("roll %d gold %v = %d, want %d", tc.roll, tc.gold, got, tc.want)
		}
	}
}
