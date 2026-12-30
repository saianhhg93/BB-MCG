// PostgreSQL repository for Phase 5 World Boss, Bloody Battle, and Gift Code redemption functions.
package postgres

import (
	"context"
	"time"

	domaincombat "mcgame-server/internal/domain/combat"
	pkgerrors "mcgame-server/pkg/errors"
)

type Phase5PVERepository struct {
	db *Database
}

func NewPhase5PVERepository(db *Database) *Phase5PVERepository {
	return &Phase5PVERepository{db: db}
}

func (r *Phase5PVERepository) UpsertWorldBossProgress(ctx context.Context, eventDate time.Time, entry domaincombat.WorldBossProgress) (*domaincombat.WorldBossProgress, error) {
	out := entry
	out.EventDate = eventDate
	err := r.db.pool.QueryRow(
		ctx,
		"select damage, strong_level, auto_battle, award_claimed from player.upsert_world_boss_progress($1::date, $2, $3, $4, $5, $6, $7, $8)",
		eventDate.Format("2006-01-02"),
		entry.CharacterID,
		entry.CharName,
		entry.ClassID,
		entry.Damage,
		entry.StrongLevel,
		entry.AutoBattle,
		entry.AwardClaimed,
	).Scan(&out.Damage, &out.StrongLevel, &out.AutoBattle, &out.AwardClaimed)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to upsert world boss progress")
	}
	return &out, nil
}

func (r *Phase5PVERepository) ReleaseWorldBossAward(ctx context.Context, eventDate time.Time, charID int64) error {
	return releaseAward(ctx, r.db, "select player.release_world_boss_award($1::date, $2)", eventDate.Format("2006-01-02"), charID)
}

func (r *Phase5PVERepository) ListWorldBossRanks(ctx context.Context, eventDate time.Time, limit int) ([]domaincombat.WorldBossProgress, error) {
	rows, err := r.db.pool.Query(
		ctx,
		"select character_id, char_name, class_id, damage, strong_level, auto_battle, award_claimed from player.list_world_boss_ranks($1::date, $2)",
		eventDate.Format("2006-01-02"),
		limit,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list world boss ranks")
	}
	defer rows.Close()

	var list []domaincombat.WorldBossProgress
	for rows.Next() {
		var row domaincombat.WorldBossProgress
		row.EventDate = eventDate
		if scanErr := rows.Scan(&row.CharacterID, &row.CharName, &row.ClassID, &row.Damage, &row.StrongLevel, &row.AutoBattle, &row.AwardClaimed); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan world boss rank")
		}
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *Phase5PVERepository) UpsertBloodyBattleScore(ctx context.Context, sessionDate time.Time, entry domaincombat.BloodyBattleEntry) (int64, error) {
	var total int64
	err := r.db.pool.QueryRow(
		ctx,
		"select player.upsert_bloody_battle_score($1::date, $2, $3, $4, $5, $6, $7)",
		sessionDate.Format("2006-01-02"),
		entry.CharacterID,
		entry.CharName,
		entry.Score,
		entry.Kills,
		entry.Assists,
		entry.ExpEarned,
	).Scan(&total)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to upsert bloody battle score")
	}
	return total, nil
}

func (r *Phase5PVERepository) ListBloodyBattleRanks(ctx context.Context, sessionDate time.Time, limit int) ([]domaincombat.BloodyBattleEntry, error) {
	rows, err := r.db.pool.Query(
		ctx,
		"select character_id, char_name, score, kills, assists, exp_earned from player.list_bloody_battle_ranks($1::date, $2)",
		sessionDate.Format("2006-01-02"),
		limit,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list bloody battle ranks")
	}
	defer rows.Close()

	var list []domaincombat.BloodyBattleEntry
	for rows.Next() {
		var row domaincombat.BloodyBattleEntry
		row.SessionDate = sessionDate
		if scanErr := rows.Scan(&row.CharacterID, &row.CharName, &row.Score, &row.Kills, &row.Assists, &row.ExpEarned); scanErr != nil {
			return nil, pkgerrors.Wrap(scanErr, "failed to scan bloody battle rank")
		}
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *Phase5PVERepository) GetBloodyBattleScore(ctx context.Context, sessionDate time.Time, charID int64) (int64, error) {
	var score int64
	err := r.db.pool.QueryRow(
		ctx,
		"select player.get_bloody_battle_score($1::date, $2)",
		sessionDate.Format("2006-01-02"),
		charID,
	).Scan(&score)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to get bloody battle score")
	}
	return score, nil
}

func (r *Phase5PVERepository) RedeemGiftCode(ctx context.Context, code string, charID int64) (bool, error) {
	ok, _, _, _, _, err := r.RedeemGiftCodeV2(ctx, code, charID)
	return ok, err
}

func (r *Phase5PVERepository) RedeemGiftCodeV2(ctx context.Context, code string, charID int64) (bool, int64, int64, int, int, error) {
	var (
		ok        bool
		moneyBind int64
		goldBind  int64
		itemID    int
		itemQty   int
	)
	err := r.db.pool.QueryRow(
		ctx,
		"select ok, reward_money_bind, reward_gold_bind, reward_item_id, reward_item_qty from player.redeem_gift_code_v2($1, $2)",
		code,
		charID,
	).Scan(&ok, &moneyBind, &goldBind, &itemID, &itemQty)
	if err != nil {
		return false, 0, 0, 0, 0, pkgerrors.Wrap(err, "failed to redeem gift code")
	}
	return ok, moneyBind, goldBind, itemID, itemQty, nil
}
