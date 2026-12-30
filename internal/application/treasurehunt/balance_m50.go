// M50 balance table of Đoạt Bảo Kỳ Binh. Sourced: 45 treasures every five minutes (NPC 138) and what they hold (plan 5-2 of the game data);
// the spots are those of map 101, sorted by their distance from (190,130) where the guide puts the treasure. Server choices, tune them
// here only: number and strength of the guardians, digs for each winner, where the teams start, which finds are announced.
package treasurehunt

import "mcgame-server/internal/application/dungeonrun"

const (
	beastsEach    = 15
	beastCreature = 66
	treasuresEach = 45
	treasurePlan  = "5-2"
	planKind      = 5

	DigsEach = 10

	rareRate = 0.002
)

var beastScale = dungeonrun.StatScale{HP: 5, Atk: 7, Def: 8}

var (
	Bases = [2][2]int{{180, 640}, {3490, 1710}}
	Gate  = [2]int{2600, 760}
)

var spots = [][2]int{
	{1970, 1530}, {2060, 1070}, {1670, 890}, {1400, 1390}, {1610, 850}, {2480, 1280}, {1390, 1580}, {1770, 1900}, {2400, 910}, {1230, 1300}, {1280, 1560}, {1810, 630},
	{1430, 1950}, {2270, 2050}, {2680, 960}, {1050, 1520}, {2620, 1830}, {1900, 2210}, {960, 1150}, {1050, 850}, {2040, 2260}, {2210, 2240}, {2210, 350}, {930, 1650},
	{1140, 590}, {2520, 440}, {840, 1350}, {810, 1420}, {2880, 1800}, {2710, 2130}, {760, 1570}, {3030, 980}, {1160, 370}, {2690, 390}, {700, 1030}, {3170, 1120},
	{730, 730}, {3210, 1450}, {600, 1560}, {570, 1350}, {3160, 630}, {800, 360}, {410, 1310}, {810, 270}, {410, 870}, {3450, 950}, {420, 590}, {3490, 1710},
	{210, 1020}, {3560, 1810}, {3630, 920}, {120, 1320}, {90, 1130}, {120, 850}, {150, 730}, {180, 640}, {3760, 1320}, {3800, 1080}, {3820, 1470}, {3890, 940},
}
