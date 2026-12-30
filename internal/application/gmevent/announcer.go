// Announcer watches the GM events and tells the players when one starts or ends, and pushes the mall prices again
// whenever the event discount changes. The first look after a start of the server is silent: players who log in read
// the messages and prices themselves.
package gmevent

import (
	"fmt"
	"strings"
	"time"

	domain "mcgame-server/internal/domain/gmevent"
	"mcgame-server/pkg/gametime"
)

type Announcer struct {
	Events     func() []domain.Event
	Say        func(text string)
	PushPrices func()

	started  bool
	running  map[string]domain.Running
	discount int
}

func (a *Announcer) Tick(now time.Time) {
	events := a.Events()
	running := make(map[string]domain.Running)
	for _, event := range domain.Active(events, now) {
		running[fmt.Sprint(event.ID, "@", event.Start.Unix())] = event
	}
	discount := domain.Combine(events, now).ShopDiscount
	before, oldDiscount, quiet := a.running, a.discount, !a.started
	a.running, a.discount, a.started = running, discount, true
	if quiet {
		return
	}
	for key, event := range running {
		if _, known := before[key]; !known {
			a.Say(startText(event))
		}
	}
	for key, event := range before {
		if _, still := running[key]; !still {
			a.Say("Sự kiện " + event.Name + " đã kết thúc. Cảm ơn các bạn đã tham gia!")
		}
	}
	if discount != oldDiscount {
		a.PushPrices()
	}
}

func startText(event domain.Running) string {
	text := strings.TrimSpace(event.Message)
	if text == "" {
		text = "Sự kiện " + event.Name + " đã bắt đầu!"
	}
	return text + " (đến " + gametime.InICT(event.End).Format("15:04 02/01") + ")"
}
