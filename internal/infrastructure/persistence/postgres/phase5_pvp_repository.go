// PostgreSQL repository for Phase 5 PVP rankings, Cross PK teams/votes, and Cross Contention map points.
package postgres

import (
	"context"
	"encoding/json"

	domainpk "mcgame-server/internal/domain/pk"
	pkgerrors "mcgame-server/pkg/errors"
)

type Phase5PVPRepository struct {
	db *Database
}

func NewPhase5PVPRepository(db *Database) *Phase5PVPRepository {
	return &Phase5PVPRepository{db: db}
}

func (r *Phase5PVPRepository) UpsertPVPRanking(ctx context.Context, entry domainpk.PVPRankingEntry) (int, error) {
	var pts int
	err := r.db.pool.QueryRow(
		ctx,
		"select player.upsert_pvp_ranking($1, $2, $3, $4, $5, $6, $7, $8, $9)",
		entry.SeasonKey,
		entry.Mode,
		entry.CharacterID,
		entry.CharName,
		entry.CharLevel,
		entry.Points,
		entry.Assassinations,
		entry.Wins,
		entry.Losses,
	).Scan(&pts)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to upsert pvp ranking")
	}
	return pts, nil
}

func (r *Phase5PVPRepository) ListPVPRankingsSafe(ctx context.Context, seasonKey, mode, nameFilter string, limit int) ([]domainpk.PVPRankingEntry, error) {
	rows, err := r.db.pool.Query(
		ctx,
		"select character_id, char_name, char_level, points, assassinations, wins, losses from player.list_pvp_rankings_safe($1, $2, $3, $4)",
		seasonKey,
		mode,
		nameFilter,
		limit,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list pvp rankings")
	}
	defer rows.Close()

	var list []domainpk.PVPRankingEntry
	for rows.Next() {
		row := domainpk.PVPRankingEntry{SeasonKey: seasonKey, Mode: mode}
		if scanErr := rows.Scan(&row.CharacterID, &row.CharName, &row.CharLevel, &row.Points, &row.Assassinations, &row.Wins, &row.Losses); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan pvp ranking")
		}
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *Phase5PVPRepository) UpsertCrossPKTeam(ctx context.Context, team domainpk.CrossPKTeamRecord) (int64, error) {
	rawMembers, err := json.Marshal(team.MemberIDs)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to marshal cross pk members")
	}
	var tid int64
	err = r.db.pool.QueryRow(
		ctx,
		"select player.upsert_cross_pk_team($1, $2, $3, $4, $5::jsonb, $6, $7, $8)",
		team.SeasonKey,
		team.GroupCode,
		team.LeaderID,
		team.TeamName,
		string(rawMembers),
		team.Status,
		team.AwardTier,
		team.AwardClaimed,
	).Scan(&tid)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to upsert cross pk team")
	}
	return tid, nil
}

func (r *Phase5PVPRepository) AddCrossPKVotes(ctx context.Context, seasonKey string, teamID, delta int64) (int64, error) {
	var votes int64
	err := r.db.pool.QueryRow(ctx, "select player.add_cross_pk_votes($1, $2, $3)", seasonKey, teamID, delta).Scan(&votes)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to add cross pk votes")
	}
	return votes, nil
}

func (r *Phase5PVPRepository) ListCrossPKVotes(ctx context.Context, seasonKey string) ([]domainpk.CrossPKTeamRecord, error) {
	rows, err := r.db.pool.Query(
		ctx,
		"select team_id, group_code, leader_id, team_name, member_ids, votes, wins, status, award_tier, award_claimed from player.list_cross_pk_votes($1)",
		seasonKey,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list cross pk votes")
	}
	defer rows.Close()

	var list []domainpk.CrossPKTeamRecord
	for rows.Next() {
		row := domainpk.CrossPKTeamRecord{SeasonKey: seasonKey}
		var rawMembers []byte
		if scanErr := rows.Scan(&row.TeamID, &row.GroupCode, &row.LeaderID, &row.TeamName, &rawMembers, &row.Votes, &row.Wins, &row.Status, &row.AwardTier, &row.AwardClaimed); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan cross pk team")
		}
		_ = json.Unmarshal(rawMembers, &row.MemberIDs)
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *Phase5PVPRepository) UpsertCrossContentionPoint(ctx context.Context, pt domainpk.CrossContentionPoint) error {
	rawMembers, err := json.Marshal(pt.Members)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to marshal contention members")
	}
	_, err = r.db.pool.Exec(
		ctx,
		"select player.upsert_cross_contention_point($1, $2, $3, $4, $5, $6::jsonb)",
		pt.MapID,
		pt.AreaID,
		pt.OSID,
		pt.State1,
		pt.State2,
		string(rawMembers),
	)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to upsert cross contention point")
	}
	return nil
}

func (r *Phase5PVPRepository) ListCrossContentionMap(ctx context.Context, mapID int) ([]domainpk.CrossContentionPoint, error) {
	rows, err := r.db.pool.Query(
		ctx,
		"select map_id, area_id, osid, state1, state2, members_json, occupied_at from player.list_cross_contention_map($1)",
		mapID,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list cross contention map")
	}
	defer rows.Close()

	var list []domainpk.CrossContentionPoint
	for rows.Next() {
		var row domainpk.CrossContentionPoint
		var rawMembers []byte
		if scanErr := rows.Scan(&row.MapID, &row.AreaID, &row.OSID, &row.State1, &row.State2, &rawMembers, &row.OccupiedAt); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan cross contention point")
		}
		_ = json.Unmarshal(rawMembers, &row.Members)
		list = append(list, row)
	}
	return list, rows.Err()
}
