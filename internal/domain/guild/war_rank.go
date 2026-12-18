// Guild war ranking domain types and repository contract.
package guild

import "context"

type WarRankEntry struct {
	GuildID    int64
	GuildName  string
	Level      int
	LeaderName string
	TotalTime  int64
	WinNum     int
}

type WarRankRepository interface {
	ListRanks(ctx context.Context, limit int) ([]*WarRankEntry, error)
	RecordResult(ctx context.Context, guildID int64, guildName string, level int, leaderName string, durationSec int64, won bool) error
}
