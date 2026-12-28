// The Sunken City panel: this week's curse, the player's weekly run, the team's readiness, ranking, and last week's rank gift.
package sunken

import (
	"context"

	domainpk "mcgame-server/internal/domain/pk"
)

type TeamMate struct {
	ID   int64
	Away bool
}

func giftItems(count int) []map[string]interface{} {
	if count <= 0 {
		return []map[string]interface{}{}
	}
	return []map[string]interface{}{{"tid": TopGiftItemID, "n": count}}
}

func (s *Service) Refusals(ctx context.Context, team []TeamMate) (map[int64]string, int, error) {
	ids := make([]int64, 0, len(team))
	for _, mate := range team {
		ids = append(ids, mate.ID)
	}
	used, err := s.weeks.WeekStatus(ctx, WeekKey(s.runs.Now()), ids)
	if err != nil {
		return nil, 0, err
	}
	out := make(map[int64]string)
	highest := 0
	for _, mate := range team {
		ch, err := s.chars.GetByID(ctx, mate.ID)
		if err != nil || ch == nil {
			out[mate.ID] = ErrKeyAway
			continue
		}
		highest = max(highest, ch.Level)
		if _, spent := used[mate.ID]; spent {
			out[mate.ID] = ErrKeyUsed
		} else if ch.Level < MinLevel {
			out[mate.ID] = ErrKeyLevel
		} else if mate.Away || s.runs.ActiveRunIDForChar(mate.ID) > 0 {
			out[mate.ID] = ErrKeyAway
		}
	}
	return out, highest, nil
}

func (s *Service) Panel(ctx context.Context, charID int64, team []TeamMate) (map[string]interface{}, error) {
	now := s.runs.Now()
	refused, _, err := s.Refusals(ctx, team)
	if err != nil {
		return nil, err
	}
	mine, err := s.weeks.WeekStatus(ctx, WeekKey(now), []int64{charID})
	if err != nil {
		return nil, err
	}
	rows, err := s.ranks.ListSunkenRanks(ctx, WeekKey(now), RankLimit)
	if err != nil {
		return nil, err
	}
	last, err := s.ranks.ListSunkenRanks(ctx, LastWeekKey(now), RankLimit)
	if err != nil {
		return nil, err
	}
	gifts, err := s.weeks.WeekStatus(ctx, LastWeekKey(now), []int64{charID})
	if err != nil {
		return nil, err
	}
	record, used := mine[charID]
	_, _, rejoin := s.RunOf(charID)
	mates := make([]map[string]interface{}, 0, len(team))
	for _, mate := range team {
		ch, err := s.chars.GetByID(ctx, mate.ID)
		if err != nil || ch == nil {
			continue
		}
		reason := refused[mate.ID]
		mates = append(mates, map[string]interface{}{"cid": ch.ID, "name": ch.Name, "level": ch.Level, "ok": reason == "", "reason": reason})
	}
	tops := make([]map[string]interface{}, 0, len(giftTiers))
	for _, tier := range giftTiers {
		tops = append(tops, map[string]interface{}{"from": tier.From, "to": tier.To, "items": giftItems(tier.Count)})
	}
	lastRank := rankOf(last, charID)
	return map[string]interface{}{
		"curse":   CurseOf(now),
		"resetAt": float64(NextWeek(now).UnixMilli()),
		"me":      map[string]interface{}{"used": used, "stage": record.Stages, "cleared": record.Cleared, "rejoin": rejoin},
		"cfg": map[string]interface{}{
			"minLevel": MinLevel, "teamMin": TeamMin, "teamMax": TeamMax, "lives": LivesPerRun, "minutes": RunMinutes,
			"beans": StageBeans[:], "bonus": PerfectBeans,
		},
		"team": mates,
		"rank": rankRows(rows),
		"top": map[string]interface{}{
			"week": float64(WeekStart(now).UnixMilli()), "rank": lastRank, "items": giftItems(giftFor(lastRank)), "taken": gifts[charID].GiftTaken,
		},
		"tops": tops,
	}, nil
}

func rankRows(rows []domainpk.SunkenRunRecord) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(rows))
	for i, r := range rows {
		members := make([]map[string]interface{}, 0, len(r.Members))
		for _, m := range r.Members {
			members = append(members, map[string]interface{}{"name": m.Name, "level": m.Level, "classId": m.ClassID, "gender": m.Gender})
		}
		out = append(out, map[string]interface{}{"rank": i + 1, "lives": r.Lives, "time": float64(r.DurationMs), "members": members})
	}
	return out
}
