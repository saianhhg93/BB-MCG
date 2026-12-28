// What a cleared stage leaves behind: weekly progress of every member, and the weekly ranking when the Sea King falls.
package sunken

import (
	"context"
	"slices"

	"mcgame-server/internal/application/dungeonrun"
	domainpk "mcgame-server/internal/domain/pk"

	"go.uber.org/zap"
)

func (s *Service) setRecorded(ctx context.Context, runID int64, from, to int) bool {
	m := &move{}
	_, err := s.play(ctx, runID, m, func(*floorRule) error {
		if m.city.Recorded != from {
			return ErrGone
		}
		m.city.Recorded = to
		return nil
	})
	return err == nil
}

func (s *Service) RecordStage(ctx context.Context, run *dungeonrun.Run) bool {
	c := CityOf(&run.Progress)
	if c == nil {
		return false
	}
	passed := c.Stage - 1
	if c.Cleared {
		passed = c.Stage
	}
	if passed <= c.Recorded || !s.setRecorded(ctx, run.ID, c.Recorded, passed) {
		return false
	}
	ids := run.ActiveMemberIDs()
	err := s.weeks.MarkStage(ctx, c.Week, ids, passed, c.Finished())
	if err == nil && c.Finished() {
		_, err = s.ranks.UpsertSunkenRun(ctx, s.rankRow(ctx, run, c, ids))
	}
	if err != nil {
		s.logger.Error("sunken stage not recorded, will retry", zap.Int64("run_id", run.ID), zap.Int("stage", passed), zap.Error(err))
		s.setRecorded(ctx, run.ID, passed, c.Recorded)
		return false
	}
	return c.Finished()
}

func (s *Service) rankRow(ctx context.Context, run *dungeonrun.Run, c *City, ids []int64) domainpk.SunkenRunRecord {
	slices.SortFunc(ids, func(a, b int64) int { return run.Members[a].JoinOrder - run.Members[b].JoinOrder })
	row := domainpk.SunkenRunRecord{
		WeekKey: c.Week, LeaderID: run.LeaderID, Stage: c.Stage, Floor: c.FloorNo(), Lives: c.Lives,
		DurationMs: c.ClearMs - run.StartedAt.UnixMilli(), Curse: c.Curse, Cleared: true,
	}
	for _, id := range ids {
		member := domainpk.SunkenMember{CID: id}
		if ch, err := s.chars.GetByID(ctx, id); err == nil && ch != nil {
			member.Name, member.Level, member.ClassID, member.Gender = ch.Name, ch.Level, ch.ClassID, ch.Gender
		}
		row.Members = append(row.Members, member)
	}
	return row
}

func rankOf(rows []domainpk.SunkenRunRecord, charID int64) int {
	return 1 + slices.IndexFunc(rows, func(r domainpk.SunkenRunRecord) bool {
		return r.Cleared && slices.ContainsFunc(r.Members, func(m domainpk.SunkenMember) bool { return m.CID == charID })
	})
}

func (s *Service) RankThisRun(ctx context.Context, c *City, charID int64) int {
	rows, err := s.ranks.ListSunkenRanks(ctx, c.Week, RankLimit)
	if err != nil {
		s.logger.Warn("sunken ranking not read", zap.Error(err))
		return 0
	}
	return rankOf(rows, charID)
}

func giftFor(rank int) int {
	for _, tier := range giftTiers {
		if rank >= tier.From && rank <= tier.To {
			return tier.Count
		}
	}
	return 0
}

func (s *Service) ClaimTopGift(ctx context.Context, charID int64) (count, rank int, week string, err error) {
	week = LastWeekKey(s.runs.Now())
	rows, err := s.ranks.ListSunkenRanks(ctx, week, RankLimit)
	if err != nil {
		return 0, 0, week, err
	}
	rank = rankOf(rows, charID)
	count = giftFor(rank)
	if count == 0 {
		return 0, rank, week, nil
	}
	ok, err := s.weeks.SetGift(ctx, week, charID, true)
	if err != nil || !ok {
		return 0, rank, week, err
	}
	return count, rank, week, nil
}

func (s *Service) ReturnTopGift(ctx context.Context, week string, charID int64) {
	if ok, err := s.weeks.SetGift(ctx, week, charID, false); err != nil || !ok {
		s.logger.Error("sunken rank gift not returned", zap.Int64("char_id", charID), zap.String("week", week), zap.Error(err))
	}
}
