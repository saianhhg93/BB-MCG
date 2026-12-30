// Đấu Trường Tu La calendar, places and rewards. Every Saturday players from level 80 gather on map 78 from 15:30, are split into two camps
// at 16:00 and fight over three lanes until a main city falls, at the latest at 18:00. Sources: DOTA_PANEL[36] of the client (18:00 is the
// decision U5), item texts 4751-4757, NPCs 2145-2165.
package asura

import (
	"time"

	"mcgame-server/internal/domain/activitytime"
	"mcgame-server/pkg/gametime"
)

const (
	MapID     = 78
	HomeMapID = 9

	WestGate = 2164
	EastGate = 2165

	MinLevel   = 80
	Crowd      = 60
	MinPlayers = 2
	MaxArenas  = 2

	Alliance = 1
	Demons   = 2

	SoldierPoints = 1
	TowerPoints   = 20
	RankPoints    = 30
	RankSize      = 10

	WinPack  = 4751
	LossPack = 4752

	Protected = 15 * time.Second
	DrawGrace = 2 * time.Minute
	waveGap   = 3 * time.Minute

	openAt  = 15*time.Hour + 30*time.Minute
	startAt = 16 * time.Hour
	closeAt = 18 * time.Hour
)

type Contest struct {
	Saturday time.Time
}

func latest(now time.Time, from time.Duration) Contest {
	c := Contest{Saturday: activitytime.DayOfWeek(gametime.StartOfWeekMonday(now), activitytime.Asura)}
	if now.Before(c.at(from)) {
		c.Saturday = c.Saturday.AddDate(0, 0, -7)
	}
	return c
}

func Latest(now time.Time) Contest { return latest(now, openAt) }

func Fought(now time.Time) Contest { return latest(now, startAt) }

func (c Contest) at(offset time.Duration) time.Time {
	return c.Saturday.Add(offset + activitytime.Shift(activitytime.Asura))
}

func (c Contest) Key() string { return gametime.DayKey(c.Saturday) }

func (c Contest) between(now time.Time, from, to time.Duration) bool {
	return activitytime.Enabled(activitytime.Asura) && !now.Before(c.at(from)) && now.Before(c.at(to))
}

func (c Contest) Lobby(now time.Time) bool { return c.between(now, openAt, startAt) }

func (c Contest) Fighting(now time.Time) bool { return c.between(now, startAt, closeAt) }

func (c Contest) Drawing(now time.Time) bool { return c.between(now, startAt, startAt+DrawGrace) }

func (c Contest) Over(now time.Time) bool { return !now.Before(c.at(closeAt)) }

func (c Contest) Wave(now time.Time) int { return int(now.Sub(c.at(startAt)) / waveGap) }

func RankPack(rank, score int) int {
	switch {
	case score < RankPoints || rank < 1 || rank > RankSize:
		return 0
	case rank <= 3:
		return 4753 + rank
	}
	return 4757
}

func Foe(side int) int { return Alliance + Demons - side }

func Sealed(mapID int) bool { return mapID == MapID }
