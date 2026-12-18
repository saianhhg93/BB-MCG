// Achievement progression engine implementing EventBus listeners and completion callbacks.
package achievement

import (
	"context"
	"strconv"
	"time"

	domainachievement "mcgame-server/internal/domain/achievement"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"
)

var levelAchievementTargets = map[int64]int{
	1001: 10,
	1002: 50,
	1003: 100,
	1004: 140,
}

func (s *Service) OnLogin(ctx context.Context, charID int64) error {
	if s == nil || s.repo == nil || s.gameDataManager == nil || charID <= 0 {
		return nil
	}
	if s.charRepo != nil {
		if ch, err := s.charRepo.FindByID(ctx, charID); err == nil && ch != nil && ch.Level > 0 {
			_ = s.OnLevelUp(ctx, charID, 0, ch.Level)
		}
	}
	today := gametime.Now().Format("2006-01-02")
	s.loginDaysMu.Lock()
	if s.lastLoginDay == nil {
		s.lastLoginDay = make(map[int64]string)
	}
	alreadyRecorded := s.lastLoginDay[charID] == today
	if !alreadyRecorded {
		s.lastLoginDay[charID] = today
	}
	s.loginDaysMu.Unlock()
	if !alreadyRecorded {
		_ = s.advanceByTypes(ctx, charID, map[int]bool{8: true}, 1, false)
	}
	return nil
}

func (s *Service) OnLevelUp(ctx context.Context, charID int64, _, newLevel int) error {
	if newLevel <= 0 {
		return nil
	}
	return s.advanceAchievements(ctx, charID, map[int]bool{4: true}, newLevel, true, func(aid int64) bool {
		_, isLevelAid := levelAchievementTargets[aid]
		return isLevelAid
	})
}

func (s *Service) OnMonsterKilled(ctx context.Context, charID, _ int64, count int) error {
	if s == nil || charID <= 0 || count <= 0 {
		return nil
	}
	return nil
}

func (s *Service) OnBattleEnded(ctx context.Context, charID int64, _ int, won bool) error {
	if !won {
		return nil
	}
	return s.advanceByTypes(ctx, charID, map[int]bool{20: true, 25: true, 26: true, 42: true}, 1, false)
}

func (s *Service) OnQuestFinished(ctx context.Context, charID, questID int64) error {
	reqTypes := map[int]bool{1: true}
	if s != nil && s.gameDataManager != nil && questID > 0 {
		if tpl := s.gameDataManager.GetQuest(int(questID)); tpl != nil && (tpl.Type == 7 || tpl.Type == 5) {
			reqTypes[16] = true
		}
	}
	return s.advanceByTypes(ctx, charID, reqTypes, 1, false)
}

func (s *Service) OnGearStrengthened(ctx context.Context, charID int64, _, level int) error {
	if s == nil || charID <= 0 || level <= 0 {
		return nil
	}
	return nil
}

func (s *Service) OnItemUsed(ctx context.Context, charID, _ int64, qty int) error {
	if qty <= 0 {
		qty = 1
	}
	return s.advanceByTypes(ctx, charID, map[int]bool{9: true}, qty, false)
}

func (s *Service) advanceByTypes(ctx context.Context, charID int64, reqTypes map[int]bool, value int, absolute bool) error {
	return s.advanceAchievements(ctx, charID, reqTypes, value, absolute, nil)
}

func (s *Service) advanceAchievements(ctx context.Context, charID int64, reqTypes map[int]bool, value int, absolute bool, filter func(aid int64) bool) error {
	if s == nil || s.repo == nil || s.gameDataManager == nil || charID <= 0 || value <= 0 {
		return nil
	}
	existingRows, err := s.repo.GetProgressByCharacter(ctx, charID)
	if err != nil {
		return err
	}
	existingByAid := make(map[int64]*domainachievement.Progress, len(existingRows))
	for _, r := range existingRows {
		if r != nil {
			existingByAid[r.AchievementID] = r
		}
	}

	now := gametime.Now()
	allAchievements := s.gameDataManager.GetAllAchievements()
	for _, tpl := range allAchievements {
		if tpl == nil || tpl.Enable == 0 {
			continue
		}
		aid := tpl.ID
		if filter != nil && !filter(aid) {
			continue
		}
		cur := existingByAid[aid]
		if cur != nil && cur.IsCompleted {
			continue
		}
		reqs := s.gameDataManager.GetAchievementRequiresByAchievementID(int(aid))
		matched, target := matchRequirements(aid, reqs, reqTypes)
		if !matched || target <= 0 {
			continue
		}

		nextProg := value
		if !absolute && cur != nil {
			nextProg = cur.Progress + value
		}
		if absolute && cur != nil && cur.Progress >= nextProg {
			continue
		}
		completed := nextProg >= target
		if completed && nextProg > target {
			nextProg = target
		}

		var completedAt *time.Time
		if completed {
			t := now
			completedAt = &t
		}
		upserted, err := s.repo.UpsertProgress(ctx, &domainachievement.Progress{
			CharacterID:   charID,
			AchievementID: aid,
			Progress:      nextProg,
			Target:        target,
			IsCompleted:   completed,
			CompletedAt:   completedAt,
		})
		if err != nil {
			continue
		}
		if completed {
			_, _ = s.repo.MarkCompleted(ctx, charID, aid, now)
			s.pushAchievementCompleted(charID, aid, upserted)
		}
	}
	return nil
}

func matchRequirements(aid int64, reqs []*models.AchievementRequireTemplate, reqTypes map[int]bool) (bool, int) {
	matched := false
	target := 0
	for _, r := range reqs {
		if r == nil || !reqTypes[int(r.Type)] {
			continue
		}
		matched = true
		reqTarget := int(r.Num)
		if int(r.Type) == 4 && reqTarget == 0 {
			if fallback, ok := levelAchievementTargets[aid]; ok {
				reqTarget = fallback
			}
		}
		if reqTarget > target {
			target = reqTarget
		}
	}
	return matched, target
}

func (s *Service) pushAchievementCompleted(charID, achievementID int64, p *domainachievement.Progress) {
	if s.pusher == nil {
		return
	}
	ts := s.resolveCompletionTimestamp(p)
	s.pusher.SendToCharacter(charID, "updateAchieveLog", map[string]interface{}{
		strconv.FormatInt(achievementID, 10): ts,
	})
}
