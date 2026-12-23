// Arena boards: one ranking list per level group, ordered by rating. Ranks are 0-based on the wire.
package petarena

import (
	"context"
	"sort"
	"time"

	"mcgame-server/internal/domain/petarena"
)

const (
	boardLimit         = 5000
	rankPanelRows      = 50
	challengeWindow    = 11
	challengersAbove   = 8
	streakAnnouncement = 3
)

type boardRow struct {
	entry   *petarena.Entry
	ranking *petarena.ArenaRanking
}

func (s *Service) board(ctx context.Context, season, region int) ([]boardRow, error) {
	entries, err := s.arenaRepo.ListEntries(ctx, season, boardLimit)
	if err != nil {
		return nil, err
	}
	rankings, err := s.arenaRepo.GetTopRankings(ctx, season, boardLimit, 0)
	if err != nil {
		return nil, err
	}
	byChar := make(map[int64]*petarena.ArenaRanking, len(rankings))
	for _, ranking := range rankings {
		byChar[ranking.CharacterID] = ranking
	}
	rows := make([]boardRow, 0, len(entries))
	for _, entry := range entries {
		if ranking := byChar[entry.CharacterID]; ranking != nil && entryInt(entry, entryRegionKey) == region {
			rows = append(rows, boardRow{entry: entry, ranking: ranking})
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i].ranking, rows[j].ranking
		if a.Rating != b.Rating {
			return a.Rating > b.Rating
		}
		if a.Wins != b.Wins {
			return a.Wins > b.Wins
		}
		return a.CharacterID < b.CharacterID
	})
	return rows, nil
}

func boardIndex(rows []boardRow, charID int64) int {
	for i, row := range rows {
		if row.entry.CharacterID == charID {
			return i
		}
	}
	return -1
}

func (s *Service) lastRank(ctx context.Context, charID int64, now time.Time, activity bool) int {
	_, rank := s.lastPlacement(ctx, charID, now, activity)
	return rank
}

func (s *Service) lastPlacement(ctx context.Context, charID int64, now time.Time, activity bool) (int, int) {
	season := previousSeason(now, activity)
	entry, err := s.arenaRepo.GetEntry(ctx, charID, season)
	if err != nil || entry == nil {
		return 0, -1
	}
	region := entryInt(entry, entryRegionKey)
	rows, err := s.board(ctx, season, region)
	if err != nil {
		return region, -1
	}
	rank := boardIndex(rows, charID)
	if rank >= awardedRanks(activity) {
		return region, -1
	}
	return region, rank
}

func (s *Service) Enemies(ctx context.Context, charID int64, activity bool) ([]map[string]interface{}, error) {
	season, err := currentSeason(s.now(), activity)
	if err != nil {
		return nil, err
	}
	entry, err := s.loadEntry(ctx, charID, season)
	if err != nil {
		return nil, err
	}
	rows, err := s.board(ctx, season, entryInt(entry, entryRegionKey))
	if err != nil {
		return nil, err
	}
	self := boardIndex(rows, charID)
	if self < 0 {
		return nil, ErrNotRegistered
	}
	points := 0
	if char, err := s.character(ctx, charID); err == nil {
		points = arenaPoints(char, activity)
	}
	start := max(min(self-challengersAbove, len(rows)-challengeWindow), 0)
	end := min(start+challengeWindow, len(rows))
	result := make([]map[string]interface{}, 0, end-start)
	for i := start; i < end; i++ {
		row := enemyRow(rows[i], i)
		if i == self {
			addSelfFields(row, entry, rows[i].ranking, points)
		}
		result = append(result, row)
	}
	return result, nil
}

func (s *Service) RankPanel(ctx context.Context, charID int64, activity bool) (map[string]interface{}, error) {
	payload := map[string]interface{}{"r": []map[string]interface{}{}, "c": []map[string]interface{}{}}
	season, err := currentSeason(s.now(), activity)
	if err != nil {
		return payload, nil
	}
	char, err := s.character(ctx, charID)
	if err != nil {
		return nil, err
	}
	region := levelRegion(char.Level)
	if entry, err := s.loadEntry(ctx, charID, season); err == nil {
		region = entryInt(entry, entryRegionKey)
	}
	rows, err := s.board(ctx, season, region)
	if err != nil {
		return nil, err
	}
	payload["r"] = rankRows(rows, rankPanelRows)
	streaks := append([]boardRow(nil), rows...)
	sort.SliceStable(streaks, func(i, j int) bool {
		return streaks[i].ranking.MaxWinStreak > streaks[j].ranking.MaxWinStreak
	})
	payload["c"] = streakRows(streaks, rankPanelRows)
	return payload, nil
}

func (s *Service) LastRanks(ctx context.Context) (map[string]interface{}, error) {
	return s.seasonGroups(ctx, previousSeason(s.now(), false), awardedRanks(false))
}

func (s *Service) LastActivityRanks(ctx context.Context) (map[string]interface{}, error) {
	weeks := make(map[string]interface{}, activityWeeks)
	season := previousSeason(s.now(), true)
	for i := 0; i < activityWeeks; i++ {
		groups, err := s.seasonGroups(ctx, season, awardedRanks(true))
		if err != nil {
			return nil, err
		}
		weeks[string(rune('0'+activityWeek(season-activitySeasonOffset)))] = groups
		season--
		for activityWeek(season-activitySeasonOffset) >= activityWeeks {
			season--
		}
	}
	return weeks, nil
}

func (s *Service) seasonGroups(ctx context.Context, season, limit int) (map[string]interface{}, error) {
	groups := make(map[string]interface{}, arenaRegions)
	for region := 0; region < arenaRegions; region++ {
		rows, err := s.board(ctx, season, region)
		if err != nil {
			return nil, err
		}
		groups[string(rune('0'+region))] = rankRows(rows, limit)
	}
	return groups, nil
}

func (s *Service) SystemMessage(ctx context.Context, region int, activity bool) (map[string]interface{}, error) {
	season, err := currentSeason(s.now(), activity)
	if err != nil || region < 0 || region >= arenaRegions {
		return map[string]interface{}{}, nil
	}
	rows, err := s.board(ctx, season, region)
	if err != nil {
		return nil, err
	}
	var best *boardRow
	for i := range rows {
		if best == nil || rows[i].ranking.MaxWinStreak > best.ranking.MaxWinStreak {
			best = &rows[i]
		}
	}
	if best == nil || best.ranking.MaxWinStreak < streakAnnouncement {
		return map[string]interface{}{}, nil
	}
	return map[string]interface{}{
		"id":   best.ranking.ID,
		"data": []interface{}{1, float64(best.entry.CharacterID), entryText(best.entry, entryNameKey), best.ranking.MaxWinStreak},
	}, nil
}
