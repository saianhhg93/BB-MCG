// DailyAct session online-time tracking and EventBus task listeners (updated FIX_77 D2, D3).
package activity

import (
	"context"
	"fmt"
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

func (s *DailyActService) OnMonsterKilled(_ context.Context, _, _ int64, _ int) error {
	return nil
}

func (s *DailyActService) RecordEventMonsterKill(ctx context.Context, charID int64, taskID string, count int) error {
	if taskID != "30" && taskID != "31" {
		return fmt.Errorf("unsupported event monster task %q", taskID)
	}
	return s.RecordTask(ctx, charID, taskID, count)
}

func (s *DailyActService) OnBattleEnded(_ context.Context, _ int64, _ int, _ bool) error {
	return nil
}

func (s *DailyActService) OnQuestFinished(ctx context.Context, charID, questID int64) error {
	if s.gameData != nil && questID > 0 {
		if q := s.gameData.GetQuest(int(questID)); q != nil && int(q.Type) == 7 {
			return nil
		}
	}
	taskID := s.classifyQuestDiaryTask(int(questID), 0)
	if taskID == "" {
		return nil
	}
	return s.RecordTask(ctx, charID, taskID, 1)
}

func (s *DailyActService) OnLoopQuestFinished(ctx context.Context, charID, questID int64, _ int, round int) error {
	taskID := s.classifyQuestDiaryTask(int(questID), round)
	if taskID == "" {
		return nil
	}
	return s.RecordTask(ctx, charID, taskID, 1)
}

func (s *DailyActService) classifyQuestDiaryTask(questID int, loopRound int) string {
	if s.gameData == nil || questID <= 0 {
		return ""
	}
	q := s.gameData.GetQuest(questID)
	if q == nil {
		return ""
	}
	switch int(q.Type) {
	case 3:
		return "1"
	case 9:
		return "2"
	case 7:
		switch q.SubType {
		case "7-6":
			return "3"
		case "7-7":
			return "4"
		case "7-2":
			return "5"
		case "7-4":
			return "19"
		case "7-5":
			return "20"
		case "7-16":
			return "17"
		case "7-9":
			switch loopRound {
			case 50:
				return "13"
			case 100:
				return "14"
			case 150:
				return "15"
			case 200:
				return "16"
			default:
				return ""
			}
		default:
			return ""
		}
	}

	lowerName := strings.ToLower(q.Name)
	switch {
	case strings.Contains(lowerName, "hồ đông huyền") || int(q.FinishNPC) == 280:
		return "6"
	case strings.Contains(lowerName, "tiệm thuốc") || int(q.FinishNPC) == 412:
		return "7"
	case strings.Contains(lowerName, "nông trường") || int(q.FinishNPC) == 1263:
		return "8"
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
