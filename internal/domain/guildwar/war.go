// Bang Hội Chiến calendar, places and limits. Guild leaders sign up on Wednesday and Thursday, pairs are drawn at 0:00 on Friday, the
// field opens at 19:45, fighting runs 20:00-20:50, the winner is decided at 20:55 and the field closes at 21:00. Every moment of a
// war is counted from its Friday. Sources: the event guide and node 0904 of the client help.
package guildwar

import (
	"time"

	"mcgame-server/internal/domain/activitytime"
	"mcgame-server/pkg/gametime"
)

const (
	MapID     = 54
	HomeMapID = 9

	RegistrarNPC = 211
	HealerNPC    = 388
	ChestNPC     = 1804

	MinLevel  = 2
	MinFunds  = int64(20_000_000)
	Fee       = int64(3_000_000)
	MaxGuilds = 16

	FullPoints  = 100
	FightCost   = 5
	DeathCost   = 20
	LevelGap    = 30
	MaxFighters = 5
	ChestsEach  = 2

	LeaderTitle = 203
	MemberTitle = 202

	Protection  = time.Minute
	AwayGrace   = 3 * time.Minute
	ClaimPeriod = 3 * 24 * time.Hour

	gatherAt = 19*time.Hour + 45*time.Minute
	fightAt  = 20 * time.Hour
	truceAt  = 20*time.Hour + 50*time.Minute
	decideAt = 20*time.Hour + 55*time.Minute
	closeAt  = 21 * time.Hour
)

type War struct {
	Friday time.Time
}

func WarOf(now time.Time) War {
	return War{Friday: activitytime.DayOfWeek(gametime.StartOfWeekMonday(now), activitytime.GuildWar)}
}

func Latest(now time.Time) War {
	w := WarOf(now)
	if !w.Started(now) {
		w.Friday = w.Friday.AddDate(0, 0, -7)
	}
	return w
}

func (w War) at(offset time.Duration) time.Time {
	return w.Friday.Add(offset + activitytime.Shift(activitytime.GuildWar))
}

func (w War) Key() string { return gametime.DayKey(w.Friday) }

func (w War) Month() string { return gametime.DayKey(w.Friday.AddDate(0, 0, 1-w.Friday.Day())) }

func (w War) LastOfMonth() bool { return w.Friday.AddDate(0, 0, 7).Month() != w.Friday.Month() }

func (w War) FightStart() time.Time { return w.at(fightAt) }

func (w War) Close() time.Time { return w.at(closeAt) }

func (w War) between(now, from, to time.Time) bool {
	return activitytime.Enabled(activitytime.GuildWar) && !now.Before(from) && now.Before(to)
}

func (w War) Registering(now time.Time) bool {
	return w.between(now, w.Friday.AddDate(0, 0, -2), w.Friday)
}

func (w War) Drawn(now time.Time) bool { return !now.Before(w.Friday) }

func (w War) Gathering(now time.Time) bool {
	return w.between(now, w.at(gatherAt), w.FightStart())
}

func (w War) Fighting(now time.Time) bool {
	return w.between(now, w.FightStart(), w.at(truceAt))
}

func (w War) Started(now time.Time) bool { return !now.Before(w.FightStart()) }

func (w War) Deciding(now time.Time) bool { return !now.Before(w.at(decideAt)) }

func (w War) FieldOpen(now time.Time) bool {
	return w.between(now, w.at(gatherAt), w.Close())
}

func (w War) Claiming(now time.Time) bool {
	return !now.Before(w.FightStart()) && now.Before(w.Close().Add(ClaimPeriod))
}

func (w War) ClaimingTitle(now time.Time) bool {
	return w.LastOfMonth() && !now.Before(w.Close()) && now.Before(w.Close().Add(ClaimPeriod))
}

func Sealed(mapID int) bool { return mapID == MapID }
