// Phase 5 domain structs for World Boss and Bloody Battle persistence.
package combat

import "time"

type WorldBossProgress struct {
	EventDate    time.Time
	CharacterID  int64
	CharName     string
	ClassID      int
	Damage       int64
	StrongLevel  int
	AutoBattle   bool
	AwardClaimed bool
}

type BloodyBattleEntry struct {
	SessionDate time.Time
	CharacterID int64
	CharName    string
	Score       int64
	Kills       int
	Assists     int
	ExpEarned   int64
}
