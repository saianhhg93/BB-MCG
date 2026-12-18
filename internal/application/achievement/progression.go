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

func (s *Service) OnLogin(ctx context.Context, charID int64) error {
	if s == nil || s.repo == nil || s.gameDataManager == nil || charID <= 0 {
		return nil
	}
	if s.charRepo != nil {
		if ch, err := s.charRepo.FindByID(ctx, charID); err == nil && ch != nil && ch.Level > 0 {
			_ = s.OnLevelUp(ctx, charID, 0, ch.Level)
		}
	}
	return nil
}

func (s *Service) OnLevelUp(ctx context.Context, charID int64, _, newLevel int) error {
	return s.advanceByTypes(ctx, charID, map[int]bool{4: true}, newLevel, true)
}

func (s *Service) OnMonsterKilled(ctx context.Context, charID, _ int64, count int) error {
	if count <= 0 {
		count = 1
	}
	return s.advanceByTypes(ctx, charID, map[int]bool{1: true, 16: true}, count, false)
}

func (s *Service) OnBattleEnded(ctx context.Context, charID int64, _ int, won bool) error {
	if !won {
		return nil
	}
	return s.advanceByTypes(ctx, charID, map[int]bool{12: true, 17: true}, 1, false)
}

func (s *Service) OnQuestFinished(ctx context.Context, charID, _ int64) error {
	return s.advanceByTypes(ctx, charID, map[int]bool{5: true, 6: true}, 1, false)
}

func (s *Service) OnGearStrengthened(ctx context.Context, charID int64, _, level int) error {
	return s.advanceByTypes(ctx, charID, map[int]bool{7: true, 8: true}, level, true)
}

func (s *Service) advanceByTypes(ctx context.Context, charID int64, reqTypes map[int]bool, value int, absolute bool) error {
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
		cur := existingByAid[aid]
		if cur != nil && cur.IsCompleted {
			continue
		}
		reqs := s.gameDataManager.GetAchievementRequiresByAchievementID(int(aid))
		matched, target := matchRequirements(reqs, reqTypes)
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

func matchRequirements(reqs []*models.AchievementRequireTemplate, reqTypes map[int]bool) (bool, int) {
	matched := false
	target := 0
	for _, r := range reqs {
		if r == nil || !reqTypes[int(r.Type)] {
			continue
		}
		matched = true
		if int(r.Num) > target {
			target = int(r.Num)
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
