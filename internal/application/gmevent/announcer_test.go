// Tests that start, end and price changes are told once, and nothing is told for events found at server start.
package gmevent

import (
	"slices"
	"testing"
	"time"

	domain "mcgame-server/internal/domain/gmevent"
	"mcgame-server/pkg/gametime"
)

func TestAnnouncer(t *testing.T) {
	open := time.Date(2027, 1, 2, 8, 0, 0, 0, gametime.ICT)
	events := []domain.Event{{ID: 1, Name: "Giảm giá", StartsAt: open, EndsAt: open.Add(time.Hour), Exp: 1, Silver: 1, Drop: 1, Upgrade: 1, ShopDiscount: 20, Enabled: true}}
	var said []string
	pushed := 0
	watch := func() *Announcer {
		said, pushed = nil, 0
		return &Announcer{Events: func() []domain.Event { return events }, Say: func(s string) { said = append(said, s) }, PushPrices: func() { pushed++ }}
	}

	a := watch()
	for _, at := range []time.Duration{-time.Minute, 0, time.Minute, time.Hour, 2 * time.Hour} {
		a.Tick(open.Add(at))
	}
	want := []string{"Sự kiện Giảm giá đã bắt đầu! (đến 09:00 02/01)", "Sự kiện Giảm giá đã kết thúc. Cảm ơn các bạn đã tham gia!"}
	if !slices.Equal(said, want) || pushed != 2 {
		t.Fatalf("said %q, prices pushed %d times", said, pushed)
	}

	a = watch()
	a.Tick(open.Add(time.Minute))
	if len(said) != 0 || pushed != 0 {
		t.Fatalf("restart during an event: said %q, pushed %d", said, pushed)
	}
	events[0].ShopDiscount = 30
	a.Tick(open.Add(2 * time.Minute))
	if len(said) != 0 || pushed != 1 {
		t.Fatalf("changed discount: said %q, pushed %d", said, pushed)
	}
	events[0].Enabled = false
	a.Tick(open.Add(3 * time.Minute))
	if len(said) != 1 || pushed != 2 {
		t.Fatalf("switched off: said %q, pushed %d", said, pushed)
	}
}
