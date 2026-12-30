// GM events: a time window, optionally repeated every day or every week, during which rates go up, the gold malls get
// cheaper or a message is shown. Nothing is written back to the game settings, the effects are worked out from the
// clock whenever a rate is read, so an event ends by itself even when the server was down at that moment. Events that
// overlap do not stack: for each effect the strongest one counts.
package gmevent

import (
	"math"
	"time"
)

type Event struct {
	ID           int64
	Name         string
	Message      string
	StartsAt     time.Time
	EndsAt       time.Time
	RepeatDays   int
	RepeatUntil  *time.Time
	Exp          float64
	Silver       float64
	Drop         float64
	Upgrade      float64
	ShopDiscount int
	Enabled      bool
}

type Running struct {
	Event
	Start time.Time
	End   time.Time
}

type Effects struct {
	Exp          float64
	Silver       float64
	Drop         float64
	Upgrade      float64
	ShopDiscount int
}

func (e Event) Window(now time.Time) (start, end time.Time, ok bool) {
	if !e.Enabled || now.Before(e.StartsAt) || !e.EndsAt.After(e.StartsAt) {
		return time.Time{}, time.Time{}, false
	}
	start, end = e.StartsAt, e.EndsAt
	if e.RepeatDays > 0 {
		period := time.Duration(e.RepeatDays) * 24 * time.Hour
		shift := now.Sub(start) / period * period
		start, end = start.Add(shift), end.Add(shift)
		if e.RepeatUntil != nil && end.After(*e.RepeatUntil) {
			end = *e.RepeatUntil
		}
	}
	return start, end, now.Before(end) && start.Before(end)
}

func Active(events []Event, now time.Time) []Running {
	var out []Running
	for _, event := range events {
		if start, end, ok := event.Window(now); ok {
			out = append(out, Running{Event: event, Start: start, End: end})
		}
	}
	return out
}

func Combine(events []Event, now time.Time) Effects {
	total := Effects{Exp: 1, Silver: 1, Drop: 1, Upgrade: 1}
	for _, event := range Active(events, now) {
		total.Exp = max(total.Exp, event.Exp)
		total.Silver = max(total.Silver, event.Silver)
		total.Drop = max(total.Drop, event.Drop)
		total.Upgrade = max(total.Upgrade, event.Upgrade)
		total.ShopDiscount = min(90, max(total.ShopDiscount, event.ShopDiscount))
	}
	return total
}

func ScaleRates(rates [11]int, multiplier float64) [11]int {
	if multiplier <= 1 {
		return rates
	}
	for i, rate := range rates {
		rates[i] = min(100, int(math.Round(float64(rate)*multiplier)))
	}
	return rates
}
