// M46 balance table: every number and route of Thế Giới Số that no source gives. Tune the dungeon here only.
//
// From the original scripts: 30 shards, 30 gears, full EXP and half silver per boss, 1% for a Tiểu Q fight, the spot of
// Ác Ma Thú. From the article of 112529: level 151, 2 players, 180 minutes, once a day, three difficulties. The original
// strength of the enemies, the odds of Tiểu Q, the last reward and the ends of the 25 gates were never published.
package dungeonrun

const (
	M46ShardStanding = 9
	M46GearStanding  = 7

	M46WeakenPerWin = 5
	M46WeakenMax    = 25

	M46FinalRounds   = 10
	M46FinalPercent  = 250
	M46StoneQty      = 4
	M46CrystalQty    = 15
	M46FeatherQty    = 5
	M46FeatherItemID = 3021
)

var (
	M46Difficulties = []Difficulty{
		{Name: "Đơn giản", StatPct: 100, RewardPct: 100},
		{Name: "Thường", StatPct: 150, RewardPct: 125},
		{Name: "Khó", StatPct: 200, RewardPct: 150},
	}

	M46Talk = []TalkOutcome{
		{Kind: TalkGift, Weight: 50},
		{Kind: TalkFight, Weight: 25, Text: "Muốn lấy Mảnh Vỡ Thần Lực à? Thắng ta đã!"},
		{Kind: TalkBless, Weight: 15, HPPct: 30, Text: "Tiểu Q chúc phúc, bạn hồi 30% sinh lực. Nó chạy đi mất rồi!"},
		{Kind: TalkPrank, Weight: 10, HPPct: -20, Text: "Tiểu Q trêu chọc, bạn mất 20% sinh lực. Nó chạy đi mất rồi!"},
	}

	m46ShardSpots = []Point{
		{640, 890}, {350, 1330}, {1540, 1203}, {1529, 577}, {2314, 535}, {2179, 1153},
		{555, 636}, {1450, 1489}, {1071, 1124}, {681, 1433}, {616, 725}, {672, 949},
		{265, 1337}, {1581, 1443}, {1276, 539}, {2159, 389}, {1811, 1042}, {1801, 991},
	}
	m46GearSpots = []Point{
		{498, 1772}, {457, 912}, {738, 542}, {2442, 2009}, {2781, 1912}, {1483, 240}, {145, 1165},
		{1171, 1096}, {687, 253}, {849, 596}, {1065, 529}, {1327, 598}, {2525, 2037}, {2562, 1356},
	}
	m46ImpSpots = []Point{{1561, 483}, {1973, 624}, {1861, 1658}, {1277, 1255}, {2220, 2046}}

	m46SteelSpot  = at(1996, 890)
	m46DragonSpot = at(2195, 1321)
	m46GuideSpot  = at(663, 1401)

	m46Start  = Point{2620, 1750}
	m46Bread  = Point{1290, 690}
	m46Blank  = Point{2345, 900}
	m46Pyoco  = Point{3440, 840}
	m46Tiger  = Point{740, 1510}
	m46Shroom = Point{3510, 2325}
	m46Light  = Point{1700, 2350}

	M46Portals = map[int]Point{
		2434: m46Bread, 2435: m46Pyoco, 2436: m46Tiger,
		2421: m46Light, 2422: m46Blank, 2447: m46Start, 2448: m46Pyoco,
		2424: m46Pyoco, 2425: m46Tiger, 2426: m46Start,
		2427: m46Shroom, 2428: m46Blank, 2429: m46Bread, 2430: m46Start,
		2431: m46Start, 2432: m46Shroom, 2433: m46Bread,
		2438: m46Blank, 2439: m46Bread, 2440: m46Tiger, 2423: m46Start,
		2437: m46Shroom, 2449: m46Start, 2450: m46Blank,
	}
)
