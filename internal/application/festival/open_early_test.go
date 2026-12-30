// Tests the play-test switch of the Tet event: it opens today, keeps the real lucky money claim and does nothing once the event runs.
package festival

import (
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

func TestOpenEarly(t *testing.T) {
	real := DefaultTetConfig()
	now := time.Date(2027, 1, 5, 15, 30, 0, 0, gametime.ICT)
	test := real.OpenEarly(now)
	if real.IsExchangeOpen(now) || !test.IsExchangeOpen(now) || !test.IsDropAndLuckyMoneyOpen(now) {
		t.Fatal("the switch must open a closed event")
	}
	if !test.LuckyMoneyBatchDay.Equal(time.Date(2027, 1, 5, 0, 0, 0, 0, gametime.ICT)) {
		t.Fatalf("test claims use the batch of %v", test.LuckyMoneyBatchDay)
	}
	if !test.DropEndAt.Equal(real.DropEndAt) || !test.ExchangeEndAt.Equal(real.ExchangeEndAt) {
		t.Fatal("the switch must not move the end of the event")
	}
	for _, at := range []time.Time{real.StartAt, real.StartAt.Add(48 * time.Hour), real.ExchangeEndAt.Add(time.Hour)} {
		if real.OpenEarly(at) != real {
			t.Fatalf("the switch changed the event at %v", at)
		}
	}
}
