// Postgres repository adapter calling player.*_instance_run* functions.
package postgres

import (
	"context"
	"encoding/json"
	"time"

	"mcgame-server/internal/application/dungeonrun"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DungeonRunRepository struct {
	pool *pgxpool.Pool
}

func NewDungeonRunRepository(db *Database) *DungeonRunRepository {
	return &DungeonRunRepository{pool: db.Pool()}
}

func NewDungeonRunRepositoryFromPool(pool *pgxpool.Pool) *DungeonRunRepository {
	return &DungeonRunRepository{pool: pool}
}

func (r *DungeonRunRepository) CreateRun(
	ctx context.Context,
	dungeon string,
	leaderID int64,
	channelID int,
	difficulty int,
	startedAt time.Time,
	endAt time.Time,
	memberIDs []int64,
) (int64, error) {
	var runID int64
	err := r.pool.QueryRow(
		ctx,
		"select player.create_instance_run($1, $2, $3, $4, $5, $6, $7)",
		dungeon, leaderID, channelID, difficulty, startedAt, endAt, memberIDs,
	).Scan(&runID)
	if err != nil {
		return 0, err
	}
	return runID, nil
}

func (r *DungeonRunRepository) ListActiveRuns(ctx context.Context) ([]*dungeonrun.Run, error) {
	rows, err := r.pool.Query(ctx, "select * from player.list_active_instance_runs()")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var runs []*dungeonrun.Run
	for rows.Next() {
		var run dungeonrun.Run
		var progressRaw []byte
		var membersRaw []byte
		if err := rows.Scan(
			&run.ID,
			&run.Dungeon,
			&run.LeaderID,
			&run.ChannelID,
			&run.Difficulty,
			&run.StartedAt,
			&run.EndAt,
			&run.Status,
			&progressRaw,
			&membersRaw,
		); err != nil {
			return nil, err
		}
		run.Progress = dungeonrun.ParseProgress(progressRaw)
		run.Members = make(map[int64]*dungeonrun.Member)
		var memberList []*dungeonrun.Member
		if len(membersRaw) > 0 {
			if err := json.Unmarshal(membersRaw, &memberList); err != nil {
				return nil, err
			}
			for _, m := range memberList {
				if m != nil {
					run.Members[m.CharacterID] = m
				}
			}
		}
		runs = append(runs, &run)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return runs, nil
}

func (r *DungeonRunRepository) UpdateProgress(ctx context.Context, runID int64, progress dungeonrun.Progress) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(
		ctx,
		"select player.update_instance_run_progress($1, $2)",
		runID, progress.Marshal(),
	).Scan(&ok)
	return ok, err
}

func (r *DungeonRunRepository) MarkMemberLeft(ctx context.Context, runID, charID int64) (bool, int64, bool, error) {
	var marked bool
	var newLeaderID int64
	var runEnded bool
	err := r.pool.QueryRow(
		ctx,
		"select marked, new_leader_id, run_ended from player.mark_instance_run_member_left($1, $2)",
		runID, charID,
	).Scan(&marked, &newLeaderID, &runEnded)
	return marked, newLeaderID, runEnded, err
}

func (r *DungeonRunRepository) SetLeader(ctx context.Context, runID, newLeaderID int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(
		ctx,
		"select player.set_instance_run_leader($1, $2)",
		runID, newLeaderID,
	).Scan(&ok)
	return ok, err
}

func (r *DungeonRunRepository) EndRun(ctx context.Context, runID int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(
		ctx,
		"select player.end_instance_run($1)",
		runID,
	).Scan(&ok)
	return ok, err
}

func (r *DungeonRunRepository) SetMemberPendingReward(ctx context.Context, runID, charID int64, reward dungeonrun.PendingReward) (bool, error) {
	raw, err := json.Marshal(reward)
	if err != nil {
		return false, err
	}
	var ok bool
	err = r.pool.QueryRow(
		ctx,
		"select player.set_instance_run_member_pending_reward($1, $2, $3)",
		runID, charID, raw,
	).Scan(&ok)
	return ok, err
}

func (r *DungeonRunRepository) SetMemberDailyReward(ctx context.Context, runID, charID int64, reward dungeonrun.PendingReward, day string) (bool, error) {
	raw, err := json.Marshal(reward)
	if err != nil {
		return false, err
	}
	var ok bool
	err = r.pool.QueryRow(
		ctx,
		"select player.set_instance_run_member_daily_reward($1, $2, $3, $4::text::date)",
		runID, charID, raw, day,
	).Scan(&ok)
	return ok, err
}

func (r *DungeonRunRepository) ListDailyRewarded(ctx context.Context, dungeon, day string, charIDs []int64) ([]int64, error) {
	rows, err := r.pool.Query(ctx, "select player.list_instance_daily_rewarded($1, $2::text::date, $3)", dungeon, day, charIDs)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[int64])
}

func (r *DungeonRunRepository) ReserveAutoDungeon(ctx context.Context, charID int64, dungeon, day string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(
		ctx,
		"select player.reserve_auto_dungeon($1, $2, $3::text::date)",
		charID, dungeon, day,
	).Scan(&ok)
	return ok, err
}

func (r *DungeonRunRepository) ReleaseAutoDungeon(ctx context.Context, charID int64, dungeon, day string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(
		ctx,
		"select player.release_auto_dungeon($1, $2, $3::text::date)",
		charID, dungeon, day,
	).Scan(&ok)
	return ok, err
}

func (r *DungeonRunRepository) HasClearedDungeon(ctx context.Context, charID int64, dungeon string, minDifficulty int) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(
		ctx,
		"select player.has_cleared_dungeon($1, $2, $3)",
		charID, dungeon, minDifficulty,
	).Scan(&ok)
	return ok, err
}

func (r *DungeonRunRepository) ClaimMemberReward(ctx context.Context, runID, charID int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(
		ctx,
		"select player.claim_instance_run_member_reward($1, $2)",
		runID, charID,
	).Scan(&ok)
	return ok, err
}

func (r *DungeonRunRepository) RevertMemberRewardPending(ctx context.Context, runID, charID int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(
		ctx,
		"select player.revert_instance_run_member_reward_pending($1, $2)",
		runID, charID,
	).Scan(&ok)
	return ok, err
}

func (r *DungeonRunRepository) ListPendingRewards(ctx context.Context, charID int64) ([]dungeonrun.PendingRewardRecord, error) {
	rows, err := r.pool.Query(ctx, "select run_id, dungeon, reward from player.list_pending_instance_run_rewards($1)", charID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []dungeonrun.PendingRewardRecord
	for rows.Next() {
		var rec dungeonrun.PendingRewardRecord
		var raw []byte
		if err := rows.Scan(&rec.RunID, &rec.Dungeon, &raw); err != nil {
			return nil, err
		}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &rec.Reward); err != nil {
				return nil, err
			}
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
