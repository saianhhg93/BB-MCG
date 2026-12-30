// Weekly ICT schedule windows and season settlement logic for Magic King (Activity 84).
package magicking

import (
	"context"
	"sort"
	"time"

	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

func (s *Service) buildWeeklySchedule(now time.Time) (int, map[string]interface{}) {
	mon := gametime.StartOfWeekMonday(now)
	enrollEnd := mon.AddDate(0, 0, 4).Add(20 * time.Hour)
	draw := mon.AddDate(0, 0, 4).Add(20*time.Hour + 30*time.Minute)
	enter := mon.AddDate(0, 0, 5).Add(19*time.Hour + 30*time.Minute)
	fight := mon.AddDate(0, 0, 5).Add(20*time.Hour + 30*time.Minute)
	finalEnter := mon.AddDate(0, 0, 6).Add(19*time.Hour + 30*time.Minute)
	final := mon.AddDate(0, 0, 6).Add(20*time.Hour + 30*time.Minute)

	ictNow := gametime.InICT(now)
	state := 6
	switch {
	case ictNow.Before(enrollEnd):
		state = 1
	case ictNow.Before(draw):
		state = 2
	case ictNow.Before(enter):
		state = 3
	case ictNow.Before(fight):
		state = 4
	case ictNow.Before(finalEnter):
		state = 5
	default:
		state = 6
	}

	times := map[string]interface{}{
		"enrollEnd":  float64(enrollEnd.UnixMilli()),
		"draw":       float64(draw.UnixMilli()),
		"enter":      float64(enter.UnixMilli()),
		"fight":      float64(fight.UnixMilli()),
		"finalEnter": float64(finalEnter.UnixMilli()),
		"final":      float64(final.UnixMilli()),
	}
	return state, times
}

func (s *Service) Tick(ctx context.Context, now time.Time) {
	if s.repo == nil {
		return
	}
	ictNow := gametime.InICT(now)
	mon := gametime.StartOfWeekMonday(ictNow)
	finalAt := mon.AddDate(0, 0, 6).Add(20*time.Hour + 30*time.Minute)
	if ictNow.Before(finalAt) {
		return
	}
	season := gametime.ISOWeekKey(ictNow)

	s.settledMu.Lock()
	already := s.settledSeason == season
	s.settledMu.Unlock()
	if already {
		return
	}

	settled := true
	for _, group := range []string{"A", "B", "C"} {
		entries, err := s.repo.ListMagicKingEntries(ctx, season, group)
		if err != nil {
			s.logger.Error("magic king group not settled, trying again", zap.String("group", group), zap.Error(err))
			settled = false
			continue
		}
		sort.SliceStable(entries, func(i, j int) bool {
			if entries[i].WorshipCount != entries[j].WorshipCount {
				return entries[i].WorshipCount > entries[j].WorshipCount
			}
			if entries[i].CharLevel != entries[j].CharLevel {
				return entries[i].CharLevel > entries[j].CharLevel
			}
			return entries[i].CharacterID < entries[j].CharacterID
		})
		for idx, e := range entries {
			if !e.Enrolled {
				continue
			}
			tier := 5
			switch {
			case idx == 0:
				tier = 1
			case idx == 1:
				tier = 2
			case idx < 4:
				tier = 3
			case idx < 8:
				tier = 4
			}
			e.Locked = true
			e.AwardTier = tier
			if err := s.repo.UpsertMagicKingEntry(ctx, e, 0); err != nil {
				s.logger.Error("magic king tier not saved, trying again", zap.Int64("char_id", e.CharacterID), zap.Error(err))
				settled = false
			}
		}
	}

	if !settled {
		return
	}
	s.settledMu.Lock()
	s.settledSeason = season
	s.settledMu.Unlock()
}
