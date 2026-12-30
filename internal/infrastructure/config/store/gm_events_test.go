// Tests that a running GM event raises what the store hands out and that an ended one leaves the settings as they were.
package store

import (
	"testing"
	"time"

	"mcgame-server/internal/domain/gmevent"
)

func TestStoreAppliesRunningEvents(t *testing.T) {
	now := time.Now()
	event := gmevent.Event{ID: 1, Message: "Cuối tuần x2", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), Exp: 2, Silver: 3, Drop: 1.5, Upgrade: 1.5, ShopDiscount: 20, Enabled: true}
	s := &Store{snap: defaultSnapshot()}
	s.write(func(snap *snapshot) { snap.ExpMultiplier, snap.Events = 1.5, []gmevent.Event{event} })
	if s.ExpMultiplier() != 3 || s.GoldMultiplier() != 3 || s.DropMultiplier() != 1.5 || s.EventEffects().ShopDiscount != 20 {
		t.Fatalf("running: exp %v silver %v drop %v", s.ExpMultiplier(), s.GoldMultiplier(), s.DropMultiplier())
	}
	rates := s.RateTuning()
	if rates.EquipStarRates[10] != 45 || rates.WingStarRates[3] != 100 || rates.JewelUpgradeBaseRate != 30 {
		t.Fatalf("running: rates %+v", rates)
	}
	notices := s.RepeatSysMsgs()
	if len(notices) != 1 || notices[0]["info"] != "Cuối tuần x2" || notices[0]["end"] != event.EndsAt.UnixMilli() {
		t.Fatalf("running: notices %v", notices)
	}

	event.EndsAt = now.Add(-time.Minute)
	s.write(func(snap *snapshot) { snap.Events = []gmevent.Event{event} })
	if s.ExpMultiplier() != 1.5 || s.GoldMultiplier() != 1 || s.RateTuning() != DefaultRateTuning() || len(s.RepeatSysMsgs()) != 0 {
		t.Fatal("an ended event still has an effect")
	}
}
