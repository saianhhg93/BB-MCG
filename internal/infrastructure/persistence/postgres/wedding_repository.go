// PostgreSQL repository for wedding hall bookings and confession proposals.
package postgres

import (
	"context"
	"database/sql"

	domainmarriage "mcgame-server/internal/domain/marriage"
	pkgerrors "mcgame-server/pkg/errors"
)

type WeddingRepository struct {
	db *Database
}

func NewWeddingRepository(db *Database) *WeddingRepository {
	return &WeddingRepository{db: db}
}

func (r *WeddingRepository) UpsertBooking(ctx context.Context, b *domainmarriage.WeddingBooking) (int64, error) {
	if b == nil {
		return 0, pkgerrors.ErrInvalidInput
	}
	var id int64
	err := r.db.pool.QueryRow(
		ctx,
		"select player.upsert_wedding_booking($1, $2, $3, $4, $5, $6, $7, $8, $9)",
		b.HostCID, b.PartnerCID, b.HostName, b.PartnerName,
		b.LineID, b.MapID, b.WeddingType, b.ScheduledAt, b.EntryFlag,
	).Scan(&id)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to upsert wedding booking")
	}
	return id, nil
}

func (r *WeddingRepository) CancelBooking(ctx context.Context, charID int64) (bool, error) {
	var cancelled bool
	err := r.db.pool.QueryRow(ctx, "select player.cancel_wedding_booking($1)", charID).Scan(&cancelled)
	if err != nil {
		return false, pkgerrors.Wrap(err, "failed to cancel wedding booking")
	}
	return cancelled, nil
}

func (r *WeddingRepository) ListBookings(ctx context.Context) ([]*domainmarriage.WeddingBooking, error) {
	rows, err := r.db.pool.Query(
		ctx,
		"select id, host_cid, partner_cid, host_name, partner_name, line_id, map_id, wedding_type, scheduled_at, entry_flag from player.list_wedding_bookings()",
	)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list wedding bookings")
	}
	defer rows.Close()
	out := make([]*domainmarriage.WeddingBooking, 0)
	for rows.Next() {
		b := &domainmarriage.WeddingBooking{}
		if err := rows.Scan(
			&b.ID, &b.HostCID, &b.PartnerCID, &b.HostName, &b.PartnerName,
			&b.LineID, &b.MapID, &b.WeddingType, &b.ScheduledAt, &b.EntryFlag,
		); err != nil {
			return nil, pkgerrors.Wrap(err, "failed to scan wedding booking")
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *WeddingRepository) InsertProposal(ctx context.Context, p *domainmarriage.ProposalRecord) (int64, error) {
	if p == nil {
		return 0, pkgerrors.ErrInvalidInput
	}
	var targetCID sql.NullInt64
	if p.TargetCID > 0 {
		targetCID = sql.NullInt64{Int64: p.TargetCID, Valid: true}
	}
	var id int64
	err := r.db.pool.QueryRow(
		ctx,
		"select player.insert_proposal($1, $2, $3, $4, $5, $6, $7, $8)",
		p.SenderCID, p.SenderName, p.SenderGender, targetCID, p.TargetName, p.TargetGender, p.Words, p.Times,
	).Scan(&id)
	if err != nil {
		return 0, pkgerrors.Wrap(err, "failed to insert proposal")
	}
	return id, nil
}

func (r *WeddingRepository) ListProposalsForChar(ctx context.Context, charID int64) ([]*domainmarriage.ProposalRecord, error) {
	rows, err := r.db.pool.Query(
		ctx,
		"select id, sender_cid, sender_name, sender_gender, target_cid, target_name, target_gender, words, times, created_at from player.list_proposals_for_char($1)",
		charID,
	)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to list proposals")
	}
	defer rows.Close()
	out := make([]*domainmarriage.ProposalRecord, 0)
	for rows.Next() {
		p := &domainmarriage.ProposalRecord{}
		var targetCID sql.NullInt64
		if err := rows.Scan(
			&p.ID, &p.SenderCID, &p.SenderName, &p.SenderGender,
			&targetCID, &p.TargetName, &p.TargetGender, &p.Words, &p.Times, &p.CreatedAt,
		); err != nil {
			return nil, pkgerrors.Wrap(err, "failed to scan proposal record")
		}
		if targetCID.Valid {
			p.TargetCID = targetCID.Int64
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *WeddingRepository) GetProposalsRank(ctx context.Context) ([]*domainmarriage.ProposalRankRow, error) {
	rows, err := r.db.pool.Query(ctx, "select rank_kind, name, gender, total_score from player.get_proposals_rank()")
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to get proposals rank")
	}
	defer rows.Close()
	out := make([]*domainmarriage.ProposalRankRow, 0, 3)
	for rows.Next() {
		row := &domainmarriage.ProposalRankRow{}
		if err := rows.Scan(&row.RankKind, &row.Name, &row.Gender, &row.TotalScore); err != nil {
			return nil, pkgerrors.Wrap(err, "failed to scan proposal rank row")
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
