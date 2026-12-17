// PostgreSQL repository for persistent async voice messages.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type StoredVoiceMessage struct {
	ID          string
	CharacterID int64
	Mime        string
	DurationSec int
	SizeBytes   int
	AudioData   []byte
	ExpiresAt   time.Time
}

type VoiceRepository struct {
	db *Database
}

func NewVoiceRepository(db *Database) *VoiceRepository {
	return &VoiceRepository{db: db}
}

func (r *VoiceRepository) SaveMessage(ctx context.Context, msg *StoredVoiceMessage) error {
	if msg == nil {
		return pkgerrors.ErrInvalidInput
	}
	_, err := r.db.pool.Exec(
		ctx,
		"select player.save_voice_message($1, $2, $3, $4::smallint, $5, $6, $7)",
		msg.ID, msg.CharacterID, msg.Mime, int16(msg.DurationSec), msg.SizeBytes, msg.AudioData, msg.ExpiresAt,
	)
	if err != nil {
		return pkgerrors.Wrap(err, "failed to save voice message")
	}
	return nil
}

func (r *VoiceRepository) GetMessage(ctx context.Context, id string) (*StoredVoiceMessage, error) {
	msg := &StoredVoiceMessage{}
	var dur int16
	err := r.db.pool.QueryRow(
		ctx,
		"select id, character_id, mime, duration_sec, size_bytes, audio_data, expires_at from player.get_voice_message($1)",
		id,
	).Scan(&msg.ID, &msg.CharacterID, &msg.Mime, &dur, &msg.SizeBytes, &msg.AudioData, &msg.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to get voice message")
	}
	msg.DurationSec = int(dur)
	return msg, nil
}

func (r *VoiceRepository) CountRecentMessages(ctx context.Context, charID int64) (int64, *time.Time, error) {
	var cnt int64
	var latest sql.NullTime
	err := r.db.pool.QueryRow(ctx, "select recent_count, latest_created_at from player.count_recent_voice_messages($1)", charID).
		Scan(&cnt, &latest)
	if err != nil {
		return 0, nil, pkgerrors.Wrap(err, "failed to count recent voice messages")
	}
	if latest.Valid {
		t := latest.Time
		return cnt, &t, nil
	}
	return cnt, nil, nil
}

func (r *VoiceRepository) SaveVoiceMessage(ctx context.Context, id string, charID int64, mime string, durSec int, sizeBytes int, data []byte, expiresAt time.Time) error {
	return r.SaveMessage(ctx, &StoredVoiceMessage{
		ID:          id,
		CharacterID: charID,
		Mime:        mime,
		DurationSec: durSec,
		SizeBytes:   sizeBytes,
		AudioData:   data,
		ExpiresAt:   expiresAt,
	})
}

func (r *VoiceRepository) GetVoiceMessage(ctx context.Context, id string) ([]byte, string, bool, error) {
	msg, err := r.GetMessage(ctx, id)
	if err != nil || msg == nil {
		return nil, "", false, err
	}
	return msg.AudioData, msg.Mime, true, nil
}

func (r *VoiceRepository) CountRecentVoiceMessages(ctx context.Context, charID int64) (int64, *time.Time, error) {
	return r.CountRecentMessages(ctx, charID)
}
