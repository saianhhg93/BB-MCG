// DailyAct session online-time tracking and EventBus task listeners.
package activity

import (
	"context"
	"strings"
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
	if err := s.RecordTask(ctx, charID, "30", count); err != nil {
		return err
	}
	return s.RecordTask(ctx, charID, "31", count)
}

func (s *DailyActService) OnBattleEnded(_ context.Context, _ int64, _ int, _ bool) error {
	return nil
}

func (s *DailyActService) OnQuestFinished(ctx context.Context, charID, questID int64) error {
	taskID := s.classifyQuestDiaryTask(int(questID))
	if taskID == "" {
		return nil
	}
	return s.RecordTask(ctx, charID, taskID, 1)
}

func (s *DailyActService) classifyQuestDiaryTask(questID int) string {
	if s.gameData == nil || questID <= 0 {
		return ""
	}
	q := s.gameData.GetQuest(questID)
	if q == nil {
		return ""
	}
	lowerName := strings.ToLower(q.Name)
	switch {
	case strings.Contains(lowerName, "gia tộc"):
		return "1"
	case strings.Contains(lowerName, "treo thưởng"):
		return "2"
	case strings.Contains(lowerName, "tu hành"):
		return "3"
	case strings.Contains(lowerName, "thần tu"):
		return "4"
	case strings.Contains(lowerName, "bang hội"):
		return "5"
	case strings.Contains(lowerName, "hồ đông huyền") || int(q.FinishNPC) == 280:
		if strings.Contains(lowerName, "pet") {
			return "20"
		}
		return "6"
	case strings.Contains(lowerName, "tiệm thuốc") || int(q.FinishNPC) == 412:
		return "7"
	case strings.Contains(lowerName, "nông trường") || int(q.FinishNPC) == 1263:
		return "8"
	case strings.Contains(lowerName, "trừ ma") || int(q.FinishNPC) == 3:
		return "17"
	case strings.Contains(lowerName, "trị an") || int(q.FinishNPC) == 277:
		return "19"
	case strings.Contains(lowerName, "rèn luyện pet"):
		return "20"
	default:
		return ""
	}
}

func (s *DailyActService) OnGearStrengthened(_ context.Context, _ int64, _, _ int) error {
	return nil
}

func (s *DailyActService) OnItemUsed(_ context.Context, _ int64, _ int64, _ int) error {
	return nil
}
