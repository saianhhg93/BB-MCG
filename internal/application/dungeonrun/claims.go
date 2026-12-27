// Per-member claims and debts of one run, the once-a-day final reward, and marks such as filled steles.
package dungeonrun

import (
	"context"

	"mcgame-server/pkg/gametime"
)

func (s *Service) setFinalReward(ctx context.Context, spec DungeonSpec, runID, charID int64, reward PendingReward) (bool, error) {
	if !spec.Final.OncePerDay {
		return s.SetPendingReward(ctx, runID, charID, reward)
	}
	if s.repo == nil {
		return false, ErrRunNotFound
	}
	ok, err := s.repo.SetMemberDailyReward(ctx, runID, charID, reward, gametime.DayKey(s.Now()))
	if err != nil || !ok {
		return ok, err
	}
	s.cachePendingReward(runID, charID, reward)
	return true, nil
}

func (s *Service) RewardedToday(ctx context.Context, spec DungeonSpec, charIDs []int64) ([]int64, error) {
	if spec.Final == nil || !spec.Final.OncePerDay || s.repo == nil {
		return nil, nil
	}
	return s.repo.ListDailyRewarded(ctx, spec.Key, gametime.DayKey(s.Now()), charIDs)
}

func (s *Service) mutateFlag(ctx context.Context, runID int64, fn func(p *Progress) bool) (bool, error) {
	changed := false
	_, err := s.MutateProgress(ctx, runID, func(p *Progress) bool {
		changed = fn(p)
		return changed
	})
	return changed && err == nil, err
}

func (s *Service) Claim(ctx context.Context, runID int64, npcID int, charID int64) (bool, error) {
	return s.mutateFlag(ctx, runID, func(p *Progress) bool { return setMemberFlag(&p.Claims, npcID, charID) })
}

func (s *Service) Unclaim(ctx context.Context, runID int64, npcID int, charID int64) error {
	_, err := s.mutateFlag(ctx, runID, func(p *Progress) bool { return clearMemberFlag(p.Claims, npcID, charID) })
	return err
}

func (s *Service) TakeOwed(ctx context.Context, runID int64, npcID int, charID int64) (bool, error) {
	return s.mutateFlag(ctx, runID, func(p *Progress) bool {
		if !clearMemberFlag(p.Owed, npcID, charID) {
			return false
		}
		setMemberFlag(&p.Claims, npcID, charID)
		return true
	})
}

func (s *Service) RestoreOwed(ctx context.Context, runID int64, npcID int, charID int64) error {
	_, err := s.mutateFlag(ctx, runID, func(p *Progress) bool {
		clearMemberFlag(p.Claims, npcID, charID)
		return setMemberFlag(&p.Owed, npcID, charID)
	})
	return err
}

func (s *Service) Mark(ctx context.Context, runID int64, npcID int) (bool, error) {
	return s.mutateFlag(ctx, runID, func(p *Progress) bool { return setFlag(&p.Marks, npcID) })
}
