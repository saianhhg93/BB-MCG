// Wedding hall booking and confession proposal domain contracts.
package marriage

import (
	"context"
	"time"
)

type WeddingBooking struct {
	ID          int64
	HostCID     int64
	PartnerCID  int64
	HostName    string
	PartnerName string
	LineID      int
	MapID       int
	WeddingType int
	ScheduledAt time.Time
	EntryFlag   int
}

type ProposalRecord struct {
	ID           int64
	SenderCID    int64
	SenderName   string
	SenderGender int
	TargetCID    int64
	TargetName   string
	TargetGender int
	Words        string
	Times        int
	CreatedAt    time.Time
}

type ProposalRankRow struct {
	RankKind   int
	Name       string
	Gender     int
	TotalScore int64
}

type WeddingRepository interface {
	UpsertBooking(ctx context.Context, booking *WeddingBooking) (int64, error)
	CancelBooking(ctx context.Context, charID int64) (bool, error)
	ListBookings(ctx context.Context) ([]*WeddingBooking, error)

	InsertProposal(ctx context.Context, prop *ProposalRecord) (int64, error)
	ListProposalsForChar(ctx context.Context, charID int64) ([]*ProposalRecord, error)
	GetProposalsRank(ctx context.Context) ([]*ProposalRankRow, error)
}
