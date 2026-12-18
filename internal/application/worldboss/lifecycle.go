// Daily ICT lifecycle scheduler methods for World Boss (20:00-20:30 ICT).
package worldboss

import (
	"context"
	"time"

	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/pkg/gametime"
)

func (s *Service) IsActive() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.active
}

func (s *Service) StartEvent(_ context.Context) {
	today := gametime.DayKey(s.nowFn())
	s.mu.Lock()
	s.progress = make(map[int64]*domaincombat.WorldBossProgress)
	s.bossHP = WorldBossMaxHP
	s.progressDate = today
	s.active = true
	s.lastStartDate = today
	b := s.broadcaster
	s.mu.Unlock()
	if b != nil {
		b.BroadcastToAll("onSystemMidMsg", "World Boss has appeared! Join now via Activity 15.")
	}
}

func (s *Service) EndEvent(_ context.Context) {
	today := gametime.DayKey(s.nowFn())
	s.mu.Lock()
	wasActive := s.active
	s.active = false
	s.lastEndDate = today
	lastHit := s.lastHitName
	b := s.broadcaster
	s.mu.Unlock()
	if wasActive && b != nil {
		b.BroadcastToAll("onUpdateWbResult", map[string]interface{}{
			"rank1":    1,
			"rank2":    1,
			"hurt":     0,
			"money":    10000,
			"exp":      5000,
			"luckyNum": 77,
			"name":     lastHit,
			"award":    worldBossAwardDTOs(BuildAwardItems(-1, -1)),
		})
		b.BroadcastToAll("onSystemMidMsg", "World Boss event has ended.")
	}
}

func (s *Service) Tick(ctx context.Context, now time.Time) {
	ict := gametime.InICT(now)
	today := ict.Format("2006-01-02")
	minuteOfDay := ict.Hour()*60 + ict.Minute()

	inWindow := minuteOfDay >= 20*60 && minuteOfDay < 20*60+30

	s.mu.RLock()
	active := s.active
	bossHP := s.bossHP
	lastStart := s.lastStartDate
	lastEnd := s.lastEndDate
	s.mu.RUnlock()

	if inWindow && !active && lastStart != today && lastEnd != today {
		s.StartEvent(ctx)
		return
	}
	if active && (minuteOfDay >= 20*60+30 || bossHP <= 0) {
		s.EndEvent(ctx)
	}
}
