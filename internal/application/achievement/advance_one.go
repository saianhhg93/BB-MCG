// Advances one achievement by id, for events that know exactly which achievement they feed.
package achievement

import (
	"context"

	domainachievement "mcgame-server/internal/domain/achievement"
	"mcgame-server/pkg/gametime"
)

func (s *Service) AdvanceOne(ctx context.Context, charID, achievementID int64, by int) error {
	if s == nil || s.repo == nil || s.gameDataManager == nil || charID <= 0 || by <= 0 {
		return nil
	}
	target := 1
	for _, req := range s.gameDataManager.GetAchievementRequiresByAchievementID(int(achievementID)) {
		if req != nil {
			target = max(target, int(req.Num))
		}
	}
	rows, err := s.repo.GetProgressByCharacter(ctx, charID)
	if err != nil {
		return err
	}
	progress := by
	for _, row := range rows {
		if row == nil || row.AchievementID != achievementID {
			continue
		}
		if row.IsCompleted {
			return nil
		}
		progress += row.Progress
	}
	next := &domainachievement.Progress{CharacterID: charID, AchievementID: achievementID, Progress: min(progress, target), Target: target}
	now := gametime.Now()
	if progress >= target {
		next.IsCompleted, next.CompletedAt = true, &now
	}
	stored, err := s.repo.UpsertProgress(ctx, next)
	if err != nil || !next.IsCompleted {
		return err
	}
	if _, err := s.repo.MarkCompleted(ctx, charID, achievementID, now); err != nil {
		return err
	}
	s.pushAchievementCompleted(charID, achievementID, stored)
	return nil
}
