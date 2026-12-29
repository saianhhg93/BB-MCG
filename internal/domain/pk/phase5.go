// Phase 5 domain structs for PVP rankings, Cross PK, Sunken City, and Magic King.
package pk

type PVPRankingEntry struct {
	SeasonKey      string
	Mode           string
	CharacterID    int64
	CharName       string
	CharLevel      int
	Points         int
	Assassinations int
	Wins           int
	Losses         int
}

type CrossPKTeamRecord struct {
	TeamID       int64
	SeasonKey    string
	GroupCode    string
	LeaderID     int64
	TeamName     string
	MemberIDs    []int64
	Votes        int64
	Wins         int
	Status       int
	AwardTier    int
	AwardClaimed bool
}

type SunkenMember struct {
	CID     int64  `json:"cid"`
	Name    string `json:"name"`
	Level   int    `json:"level"`
	ClassID int    `json:"classId"`
	Gender  int    `json:"gender"`
}

type SunkenRunRecord struct {
	RunID           int64
	WeekKey         string
	LeaderID        int64
	Members         []SunkenMember
	Stage           int
	Floor           int
	Lives           int
	DurationMs      int64
	Curse           int
	Cleared         bool
	TopAwardClaimed bool
}

type MagicKingSeat struct {
	Pos int   `json:"pos"`
	PID int64 `json:"pid"`
}

type MagicKingEntry struct {
	SeasonKey    string
	CharacterID  int64
	GroupCode    string
	CharName     string
	CharLevel    int
	IconCode     int
	Enrolled     bool
	FightPID     int64
	Seats        []MagicKingSeat
	Swapped      bool
	Locked       bool
	AwardTier    int
	AwardClaimed bool
	WorshipCount int
}
