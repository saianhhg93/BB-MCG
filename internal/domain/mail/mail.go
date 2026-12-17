// Domain models and repository contract for the in-game player and system mail subsystem.
package mail

import (
	"context"
	"time"
)

const (
	MailTypePlayer = 0
	MailTypeSystem = 1

	DefaultUnreadDays = 30
	DefaultReadDays   = 7
	MaxInboxCount     = 100
)

type Attachment struct {
	ID         int64
	MailID     int64
	SlotIndex  int
	TemplateID int
	StackCount int
	IsBound    bool
	Properties map[string]interface{}
}

type Mail struct {
	ID                 int64
	SenderID           int64
	SenderName         string
	RecipientID        int64
	MailType           int
	Title              string
	Content            string
	Money              int64
	Gold               int
	CODPrice           int64
	CODCurrency        int
	IsRead             bool
	HasAttachments     bool
	AttachmentsClaimed bool
	CreatedAt          time.Time
	ReadAt             *time.Time
	ExpiresAt          *time.Time
	TemplateID         int
	Attachments        []Attachment
}

type Repository interface {
	ListByRecipient(ctx context.Context, recipientID int64) ([]*Mail, error)
	GetByID(ctx context.Context, mailID, recipientID int64) (*Mail, error)
	CountByRecipient(ctx context.Context, recipientID int64) (int, error)
	Create(ctx context.Context, m *Mail) (int64, error)
	MarkRead(ctx context.Context, mailID, recipientID int64) (time.Time, error)
	ClaimWithLock(ctx context.Context, mailID, recipientID int64, fn func(locked *Mail) error) (*Mail, error)
	Delete(ctx context.Context, mailID, recipientID int64) (bool, error)
}
