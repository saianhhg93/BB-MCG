// Phase 4 social domain types and repository contracts for brotherhood, chat mutes, showtime votes, inviters, guild search, and reports.
package social

import (
	"context"
	"encoding/json"
	"time"
)

type Brotherhood struct {
	ID        int64
	LeaderID  int64
	Title     string
	MemberIDs []int64
}

type ChatMute struct {
	CharacterID int64
	MutedByCID  int64
	MutedByName string
	Ban12Flag   int16
	ExpiresAt   time.Time
}

type ShowtimeEntry struct {
	CandidateID int64
	Area        string
	Name        string
	Picture     string
	Votes       int64
}

type GuildSearchRow struct {
	ID            int64
	Name          string
	LeaderID      int64
	Level         int
	Population    int
	MaxPopulation int
	Announcement  string
	Description   string
}

type Phase4Repository interface {
	CreateBrotherhood(ctx context.Context, leaderID int64, memberIDs []int64) (int64, error)
	UpdateBrotherhoodTitle(ctx context.Context, charID int64, title string) (int64, []int64, error)
	GetCharacterBrotherhood(ctx context.Context, charID int64) (*Brotherhood, error)

	UpsertChatMute(ctx context.Context, mute *ChatMute) error
	GetActiveChatMute(ctx context.Context, charID int64) (*ChatMute, error)
	DeleteChatMute(ctx context.Context, charID int64) error

	SearchGuildsSafe(ctx context.Context, keyword string, limit int) ([]*GuildSearchRow, error)

	UpsertShowtimeVote(ctx context.Context, candidateID, count int64) error
	ListShowtimeVotes(ctx context.Context) ([]*ShowtimeEntry, error)

	SubmitSocialInviter(ctx context.Context, charID int64, serverID int, inviterCID int64, inviterName string) error
	CountSocialInvites(ctx context.Context, inviterCID int64) (int, error)

	InsertGMReport(ctx context.Context, charID int64, kind string, payload json.RawMessage) (int64, error)
}
