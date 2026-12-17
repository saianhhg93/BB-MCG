// PostgreSQL repository for player.mails and player.mail_attachments backed by schema-qualified DB functions.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	domainmail "mcgame-server/internal/domain/mail"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MailRepository struct {
	pool *pgxpool.Pool
}

func NewMailRepository(db *Database) *MailRepository {
	return &MailRepository{pool: db.Pool()}
}

func (r *MailRepository) ListByRecipient(ctx context.Context, recipientID int64) ([]*domainmail.Mail, error) {
	rows, err := r.pool.Query(ctx, `select * from player.list_character_mails($1)`, recipientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mails []*domainmail.Mail
	var mailIDs []int64
	for rows.Next() {
		m, scanErr := scanMailRow(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		mails = append(mails, m)
		if m.HasAttachments {
			mailIDs = append(mailIDs, m.ID)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(mailIDs) > 0 {
		attMap, attErr := r.loadAttachments(ctx, r.pool, mailIDs)
		if attErr != nil {
			return nil, attErr
		}
		for _, m := range mails {
			m.Attachments = attMap[m.ID]
		}
	}
	return mails, nil
}

func (r *MailRepository) GetByID(ctx context.Context, mailID, recipientID int64) (*domainmail.Mail, error) {
	row := r.pool.QueryRow(ctx, `select * from player.get_mail_for_recipient($1, $2)`, mailID, recipientID)
	m, err := scanMailRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if m.HasAttachments {
		attMap, attErr := r.loadAttachments(ctx, r.pool, []int64{m.ID})
		if attErr != nil {
			return nil, attErr
		}
		m.Attachments = attMap[m.ID]
	}
	return m, nil
}

func (r *MailRepository) CountByRecipient(ctx context.Context, recipientID int64) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx, `select player.count_character_mails($1)`, recipientID).Scan(&count)
	return count, err
}

func (r *MailRepository) Create(ctx context.Context, m *domainmail.Mail) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var senderID interface{}
	if m.SenderID > 0 {
		senderID = m.SenderID
	}
	var tplID interface{}
	if m.TemplateID > 0 {
		tplID = m.TemplateID
	}
	var mailID int64
	err = tx.QueryRow(ctx,
		`select player.insert_mail($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		senderID,
		m.SenderName,
		m.RecipientID,
		m.MailType,
		m.Title,
		m.Content,
		m.Money,
		m.Gold,
		m.CODPrice,
		m.CODCurrency,
		len(m.Attachments) > 0,
		m.ExpiresAt,
		tplID,
	).Scan(&mailID)
	if err != nil {
		return 0, err
	}

	for idx, att := range m.Attachments {
		propsJSON := []byte("{}")
		if len(att.Properties) > 0 {
			b, marshalErr := json.Marshal(att.Properties)
			if marshalErr != nil {
				return 0, marshalErr
			}
			propsJSON = b
		}
		slotIdx := att.SlotIndex
		if slotIdx <= 0 && idx > 0 {
			slotIdx = idx
		}
		var attID int64
		err = tx.QueryRow(ctx,
			`select player.insert_mail_attachment($1, $2, $3, $4, $5, $6)`,
			mailID, slotIdx, att.TemplateID, att.StackCount, att.IsBound, propsJSON,
		).Scan(&attID)
		if err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	m.ID = mailID
	return mailID, nil
}

func (r *MailRepository) MarkRead(ctx context.Context, mailID, recipientID int64) (time.Time, error) {
	var readAt time.Time
	err := r.pool.QueryRow(ctx, `select player.mark_mail_read($1, $2)`, mailID, recipientID).Scan(&readAt)
	return readAt, err
}

func (r *MailRepository) ClaimWithLock(ctx context.Context, mailID, recipientID int64, fn func(locked *domainmail.Mail) error) (*domainmail.Mail, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	row := tx.QueryRow(ctx, `select * from player.claim_mail_for_update($1, $2)`, mailID, recipientID)
	locked, err := scanMailRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if locked.HasAttachments {
		attMap, attErr := r.loadAttachments(ctx, tx, []int64{locked.ID})
		if attErr != nil {
			return nil, attErr
		}
		locked.Attachments = attMap[locked.ID]
	}

	if fn != nil {
		if err := fn(locked); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return locked, nil
}

func (r *MailRepository) Delete(ctx context.Context, mailID, recipientID int64) (bool, error) {
	var deleted bool
	err := r.pool.QueryRow(ctx, `select player.delete_mail_for_recipient($1, $2)`, mailID, recipientID).Scan(&deleted)
	return deleted, err
}

type mailQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (r *MailRepository) loadAttachments(ctx context.Context, q mailQuerier, mailIDs []int64) (map[int64][]domainmail.Attachment, error) {
	rows, err := q.Query(ctx, `select * from player.list_mail_attachments($1)`, mailIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make(map[int64][]domainmail.Attachment)
	for rows.Next() {
		var att domainmail.Attachment
		var propsBytes []byte
		if err := rows.Scan(&att.ID, &att.MailID, &att.SlotIndex, &att.TemplateID, &att.StackCount, &att.IsBound, &propsBytes); err != nil {
			return nil, err
		}
		if len(propsBytes) > 0 {
			_ = json.Unmarshal(propsBytes, &att.Properties)
		}
		res[att.MailID] = append(res[att.MailID], att)
	}
	return res, rows.Err()
}

type mailRowScanner interface {
	Scan(dest ...any) error
}

func scanMailRow(row mailRowScanner) (*domainmail.Mail, error) {
	var m domainmail.Mail
	var senderID pgtype.Int8
	var content pgtype.Text
	var readAt pgtype.Timestamptz
	var expiresAt pgtype.Timestamptz
	var tplID pgtype.Int4

	err := row.Scan(
		&m.ID,
		&senderID,
		&m.SenderName,
		&m.RecipientID,
		&m.MailType,
		&m.Title,
		&content,
		&m.Money,
		&m.Gold,
		&m.CODPrice,
		&m.CODCurrency,
		&m.IsRead,
		&m.HasAttachments,
		&m.AttachmentsClaimed,
		&m.CreatedAt,
		&readAt,
		&expiresAt,
		&tplID,
	)
	if err != nil {
		return nil, err
	}
	if senderID.Valid {
		m.SenderID = senderID.Int64
	}
	if content.Valid {
		m.Content = content.String
	}
	if readAt.Valid {
		t := readAt.Time
		m.ReadAt = &t
	}
	if expiresAt.Valid {
		t := expiresAt.Time
		m.ExpiresAt = &t
	}
	if tplID.Valid {
		m.TemplateID = int(tplID.Int32)
	}
	return &m, nil
}
