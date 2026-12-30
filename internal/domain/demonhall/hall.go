// Chu Ma Điện calendar, places and NPCs. The hall opens every day 13:00-14:00 in map 2005 on the first channel (the original used
// channel 7); times, limits and NPC ids come from the event guides and the original NPC scripts. It outlives 14:00 only for the chests.
package demonhall

import (
	"strconv"
	"time"

	"mcgame-server/internal/domain/activitytime"
	"mcgame-server/pkg/gametime"
)

const (
	MapID       = 2005
	HomeMapID   = 61
	ChannelID   = 0
	ChannelName = "kênh BB MCG 1"

	MinLevel = 120
	MinTeam  = 3
	MaxTeams = 5

	EnvoyNPC  = 1776
	KeeperNPC = 1778
	EliteNPC  = 1771
	GuardNPC  = 1772
	WarNPC    = 1773
	LeaderNPC = 1774
	KingNPC   = 1775
	ChestNPC  = 1777

	KingAchievement = 6158

	RegisterSpan = 5 * time.Minute
	MobsAfter    = 7 * time.Minute
	LeadersAfter = 15 * time.Minute
	KingAfter    = 35 * time.Minute
	HallSpan     = time.Hour
	Respawn      = 5 * time.Minute
	ChestSpan    = 5 * time.Minute

	startHour = 13
)

type Day struct {
	Start time.Time
}

func DayAt(now time.Time) Day {
	return Day{Start: gametime.StartOfDay(now).Add(startHour*time.Hour + activitytime.Shift(activitytime.DemonHall))}
}

func (d Day) Key() string { return gametime.DayKey(d.Start) }

func (d Day) Number() int {
	n, _ := strconv.Atoi(gametime.CompactDayKey(d.Start))
	return n
}

func (d Day) between(now time.Time, from, to time.Duration) bool {
	return activitytime.Enabled(activitytime.DemonHall) && !now.Before(d.Start.Add(from)) && now.Before(d.Start.Add(to))
}

func (d Day) Registering(now time.Time) bool { return d.between(now, 0, RegisterSpan) }

func (d Day) Hunting(now time.Time) bool { return d.between(now, 0, HallSpan) }

func (d Day) Ambushing(now time.Time) bool { return d.between(now, MobsAfter, LeadersAfter) }

func (d Day) ChestsOn(now, kingDown time.Time) bool {
	return !kingDown.IsZero() && !now.Before(kingDown) && now.Before(kingDown.Add(ChestSpan))
}

func (d Day) Open(now, kingDown time.Time) bool {
	if !kingDown.IsZero() {
		return d.ChestsOn(now, kingDown)
	}
	return d.Hunting(now)
}

func Sealed(mapID int) bool { return mapID == MapID }
