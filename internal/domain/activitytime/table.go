// Opening times of the scheduled activities. The original times are the defaults; the dashboard may move the start, the weekday or switch an
// activity off (setting activity_schedule). Every phase inside an activity keeps its distance from the start. Days count from 1 (Monday) to
// 7 (Sunday), 0 is every day. dashboard/src/lib/activity-schedule.ts holds the same list, a test compares them.
package activitytime

import "time"

const (
	DoubleExp    = "double_exp"
	WorldBoss    = "world_boss"
	BloodyBattle = "bloody_battle"
	DXD          = "dxd"
	MatDao       = "mat_dao"
	DemonHall    = "demon_hall"
	GuildWar     = "guild_war"
	Achilles     = "achilles"
	Asura        = "asura"
	TreasureHunt = "treasure_hunt"
	Fishing      = "fishing"
	Mirage       = "mirage"

	earliest = 10 * time.Minute
	day      = 24 * time.Hour
)

type Spec struct {
	Start    time.Duration
	Span     time.Duration
	Day      int
	MovesDay bool
}

var table = map[string]Spec{
	DoubleExp:    {Start: 18 * time.Hour, Span: 4 * time.Hour},
	WorldBoss:    {Start: 20 * time.Hour, Span: 30 * time.Minute},
	BloodyBattle: {Start: 19*time.Hour + 30*time.Minute, Span: 30 * time.Minute},
	DXD:          {Start: 19*time.Hour + 30*time.Minute, Span: time.Hour},
	MatDao:       {Start: 21 * time.Hour, Span: time.Hour},
	DemonHall:    {Start: 13 * time.Hour, Span: time.Hour},
	GuildWar:     {Start: 19*time.Hour + 45*time.Minute, Span: 75 * time.Minute, Day: 5},
	Achilles:     {Start: 19 * time.Hour, Span: 3 * time.Hour, Day: 6, MovesDay: true},
	Asura:        {Start: 15*time.Hour + 30*time.Minute, Span: 150 * time.Minute, Day: 6, MovesDay: true},
	TreasureHunt: {Start: 19 * time.Hour, Span: 70 * time.Minute, Day: 6, MovesDay: true},
	Fishing:      {Start: 14 * time.Hour, Span: time.Hour, Day: 7},
	Mirage:       {Start: 15 * time.Hour, Span: 2 * time.Hour, Day: 7},
}
