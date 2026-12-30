// GM events in the config store: loaded with the other settings, applied to the rates when they are read.
package store

import (
	"context"
	"time"

	"mcgame-server/internal/domain/gmevent"
)

const (
	TableGMEvents     = "gm_events"
	eventMsgRepeatSec = 300
)

func (s *Store) GMEvents() []gmevent.Event {
	if s == nil {
		return nil
	}
	return s.read().Events
}

func (s *Store) EventEffects() gmevent.Effects {
	return gmevent.Combine(s.GMEvents(), time.Now())
}

func (s *Store) refreshEvents(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `select id, name, message, starts_at, ends_at, repeat_days, repeat_until, exp_multiplier::float8, silver_multiplier::float8, drop_multiplier::float8, upgrade_multiplier::float8, shop_discount, enabled from public.list_gm_events()`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var events []gmevent.Event
	for rows.Next() {
		var e gmevent.Event
		if err := rows.Scan(&e.ID, &e.Name, &e.Message, &e.StartsAt, &e.EndsAt, &e.RepeatDays, &e.RepeatUntil, &e.Exp, &e.Silver, &e.Drop, &e.Upgrade, &e.ShopDiscount, &e.Enabled); err != nil {
			return err
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	s.write(func(snap *snapshot) { snap.Events = events })
	return nil
}

func (rt RateTuning) withUpgradeBonus(multiplier float64) RateTuning {
	if multiplier <= 1 {
		return rt
	}
	rt.EquipStarRates = gmevent.ScaleRates(rt.EquipStarRates, multiplier)
	rt.WingStarRates = gmevent.ScaleRates(rt.WingStarRates, multiplier)
	rt.JewelUpgradeBaseRate = min(100, rt.JewelUpgradeBaseRate*multiplier)
	return rt
}

func eventNotices(events []gmevent.Event, now time.Time) []map[string]interface{} {
	var out []map[string]interface{}
	for _, event := range gmevent.Active(events, now) {
		notice, ok := normalizeRepeatSysMsgEntry(map[string]interface{}{
			"info": event.Message, "t": eventMsgRepeatSec, "end": event.End.UnixMilli(),
		})
		if ok {
			out = append(out, notice)
		}
	}
	return out
}
