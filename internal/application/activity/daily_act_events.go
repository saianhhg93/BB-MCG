// DailyAct session online-time tracking and EventBus task listeners.
package activity

import (
	"context"
	"time"

	"mcgame-server/pkg/gametime"
)

func (s *DailyActService) OnDisconnect(ctx context.Context, characterID int64) error {
	if s == nil || s.repo == nil || characterID <= 0 {
		return nil
	}
	return s.flushSession(ctx, characterID, s.currentNow(), false)
}

func (s *DailyActService) flushSession(ctx context.Context, characterID int64, now time.Time, startNew bool) error {
	dayStart := gametime.StartOfDay(now)
	var delta int

	s.sessionMu.Lock()
	if prev, ok := s.sessionStarts[characterID]; ok {
		effectiveStart := prev
		if effectiveStart.Before(dayStart) {
			effectiveStart = dayStart
		}
		if secs := int(now.Sub(effectiveStart).Seconds()); secs > 0 {
			delta = secs
		}
		delete(s.sessionStarts, characterID)
	}
	if startNew {
		s.sessionStarts[characterID] = now
	}
	s.sessionMu.Unlock()

	if delta > 0 {
		if _, err := s.repo.AddOnlineSeconds(ctx, characterID, dayStart, delta); err != nil {
			return err
		}
	}
	return nil
}

func (s *DailyActService) RecordTask(ctx context.Context, charID int64, taskID string, countDelta int) error {
	if s == nil || s.repo == nil || charID <= 0 || taskID == "" || countDelta <= 0 {
		return nil
	}
	day := s.today()
	rec, err := s.repo.Get(ctx, charID, day)
	if err != nil {
		return err
	}

	template := s.lookupDiaryTemplate(taskID)
	maxCount := 0
	actDelta := 1
	if template != nil {
		maxCount = int(template.Max)
		if template.Act > 0 {
			actDelta = int(template.Act)
		}
	}

	curCount := rec.TaskCounts[taskID]
	if maxCount > 0 {
		if curCount >= maxCount {
			return nil
		}
		if curCount+countDelta > maxCount {
			countDelta = maxCount - curCount
		}
	}

	newCount, vitality, _, err := s.repo.IncrementTask(ctx, charID, day, taskID, countDelta, actDelta*countDelta)
	if err != nil {
		return err
	}
	s.broadcastUpdate(charID, taskID, newCount, vitality, actDelta*countDelta)
	return nil
}

func (s *DailyActService) OnMonsterKilled(ctx context.Context, charID, _ int64, count int) error {
	return s.RecordTask(ctx, charID, "1", count)
}

func (s *DailyActService) OnBattleEnded(ctx context.Context, charID int64, _ int, won bool) error {
	if !won {
		return nil
	}
	return s.RecordTask(ctx, charID, "3", 1)
}

func (s *DailyActService) OnQuestFinished(ctx context.Context, charID, _ int64) error {
	return s.RecordTask(ctx, charID, "4", 1)
}

func (s *DailyActService) OnGearStrengthened(ctx context.Context, charID int64, _, _ int) error {
	return s.RecordTask(ctx, charID, "5", 1)
}

func (s *DailyActService) OnItemUsed(ctx context.Context, charID, _ int64, qty int) error {
	if qty <= 0 {
		qty = 1
	}
	return s.RecordTask(ctx, charID, "6", qty)
}
