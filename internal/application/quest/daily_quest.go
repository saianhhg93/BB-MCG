// Type-6 (Mỗi ngày) and Type-9 (Treo thưởng) daily re-take and lm limit semantics (FIX_77 B4, B5).
package quest

import (
	"context"
	"sort"
	"time"

	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/pkg/gametime"
)

type completionDateRepository interface {
	GetCompletedQuestIDsWithDate(ctx context.Context, characterID int64) (map[int]time.Time, error)
}

type completionCountRepository interface {
	CountQuestCompletionsSince(ctx context.Context, characterID int64, since time.Time) (map[int]int, error)
}

func (s *Service) startOfToday() time.Time {
	return gametime.StartOfDay(s.now())
}

func questDailyLimit(tpl *models.QuestTemplate) int {
	if tpl == nil {
		return 1
	}
	lm := int(tpl.Lm)
	if lm >= 1 && lm <= 10 {
		return lm
	}
	return 1
}

func isDailyResetQuestType(t int) bool {
	return t == predef.QuestTypeClass || t == predef.QuestTypeDaily || t == predef.QuestTypeCallboard
}

func (s *Service) GetCompletedQuestIDs(ctx context.Context, charID int64) ([]int, error) {
	baseIDs, err := s.questRepo.GetCompletedQuestIDs(ctx, charID)
	if err != nil {
		return nil, err
	}
	if s.gameDataManager == nil {
		return baseIDs, nil
	}

	var withDates map[int]time.Time
	hasDates := false
	if provider, ok := s.questRepo.(completionDateRepository); ok {
		withDates, err = provider.GetCompletedQuestIDsWithDate(ctx, charID)
		if err != nil {
			s.logger.Warn("Failed to load dated quest completions; daily re-take gating skipped")
			withDates = nil
		} else {
			hasDates = true
		}
	}

	todayStart := s.startOfToday()
	var todayCounts map[int]int
	if hasDates {
		if counter, ok := s.questRepo.(completionCountRepository); ok {
			if counts, cErr := counter.CountQuestCompletionsSince(ctx, charID, todayStart); cErr == nil {
				todayCounts = counts
			}
		}
	}

	seen := make(map[int]bool, len(baseIDs))
	result := make([]int, 0, len(baseIDs))
	for _, id := range baseIDs {
		if tpl := s.gameDataManager.GetQuest(id); tpl != nil {
			if int(tpl.Type) == predef.QuestTypeLoop || int(tpl.Type) == predef.QuestTypeAngel {
				continue
			}
			if hasDates && isDailyResetQuestType(int(tpl.Type)) {
				continue
			}
		}
		seen[id] = true
		result = append(result, id)
	}

	if hasDates {
		for questID, completedAt := range withDates {
			if seen[questID] {
				continue
			}
			tpl := s.gameDataManager.GetQuest(questID)
			if tpl == nil || !isDailyResetQuestType(int(tpl.Type)) {
				continue
			}
			if completedAt.Before(todayStart) {
				continue
			}
			if int(tpl.Type) == predef.QuestTypeDaily {
				limit := questDailyLimit(tpl)
				if todayCounts != nil && todayCounts[questID] < limit {
					continue
				}
			}
			seen[questID] = true
			result = append(result, questID)
		}
	}

	sort.Ints(result)
	return result, nil
}
