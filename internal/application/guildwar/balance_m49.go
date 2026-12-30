// M49 balance table of Bang Hội Chiến. Sourced: 25 Thăng Tinh Thạch a chest (the help promises 50 in all), and the kinds of prizes. Server
// choices, tune them here only: every chance and amount, guild EXP, consolation, length of the titles, places on the field.
package guildwar

import "time"

const (
	stoneID       = 5
	stoneCount    = 25
	chestExpMin   = 100
	chestExpMax   = 300
	chestSilver   = 100
	chestContrib  = 200
	loserExp      = 400
	loserSilver   = 100
	loserContrib  = 100
	guildExpPerLv = 50_000
	titleSpan     = 30 * 24 * time.Hour

	AttackRange = 300
)

type loot struct {
	itemID int
	count  int
	weight int
	rare   bool
}

var chestLoot = []loot{
	{1085, 2, 30, false}, {964, 3, 30, false}, {1191, 1, 12, false}, {1192, 1, 12, false}, {1367, 1, 10, false}, {2085, 1, 5, true}, {4658, 1, 1, true},
}

var Bases = [2][2]int{{180, 640}, {3490, 1710}}

var chestSpots = [][2]int{
	{810, 270}, {1610, 850}, {1280, 1560}, {1970, 1530}, {2210, 2240}, {2710, 2130}, {2880, 1800}, {2400, 910}, {3030, 980}, {3160, 630},
}
