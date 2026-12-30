// Trận Chiến Achilles calendar, places and rewards. Every Saturday from 19:00 to 22:00 the server pairs the players in the arena every two
// minutes; between those rounds a player may attack anybody with a Gai Achilles. Sources: node 1402 of the original client help, VPT article
// 4213 (one channel, five attacks on the same person, no shops, groups or trade), NPCs 1522 and 1523, map 60, item 2702 and buff 1867.
package achilles

import (
	"time"

	"mcgame-server/internal/domain/activitytime"
	"mcgame-server/pkg/gametime"
)

const (
	MapID     = 60
	HomeMapID = 30

	MasterNPC = 1522
	GateNPC   = 1523

	SpikeItem   = 2702
	FatigueBuff = 1179
	GuardBuff   = 1867

	MinLevel = 50
	Fee      = 10_000

	Fatigue  = time.Minute
	Guard    = 20 * time.Second
	RoundGap = 2 * time.Minute

	WinMedals     = 1
	LossPoints    = 2
	SpikesEach    = 5
	SpikeWinsCap  = 50
	BoardSize     = 30
	levelPerPoint = 10

	SpikeAchievement   = 4011
	DefeatAchievement  = 4014
	DefeatsAchievement = 4015

	openAt  = 19 * time.Hour
	closeAt = 22 * time.Hour
)

var WinAchievements = []int64{4012, 4013}

type Contest struct {
	Saturday time.Time
}

func Latest(now time.Time) Contest {
	c := Contest{Saturday: activitytime.DayOfWeek(gametime.StartOfWeekMonday(now), activitytime.Achilles)}
	if now.Before(c.at(openAt)) {
		c.Saturday = c.Saturday.AddDate(0, 0, -7)
	}
	return c
}

func (c Contest) at(offset time.Duration) time.Time {
	return c.Saturday.Add(offset + activitytime.Shift(activitytime.Achilles))
}

func (c Contest) Key() string { return gametime.DayKey(c.Saturday) }

func (c Contest) Open(now time.Time) bool {
	return activitytime.Enabled(activitytime.Achilles) && !now.Before(c.at(openAt)) && now.Before(c.at(closeAt))
}

func (c Contest) Round(now time.Time) int { return int(now.Sub(c.at(openAt)) / RoundGap) }

func (c Contest) NextRound(now time.Time) time.Duration {
	next := c.at(openAt + time.Duration(c.Round(now)+1)*RoundGap)
	if !c.Open(next) {
		return 0
	}
	return next.Sub(now)
}

func PointsFor(foeLevel int) int { return foeLevel / levelPerPoint }

func Sealed(mapID int) bool { return mapID == MapID }
