// Shared stage run constants: K1a (Nine Floor), K1b + K6 (Trials), Corridor, and K2 boss balance table.
package stagerun

const (
	StageCorridor  = "corridor"
	StageNineFloor = "nine_floor"
	StageTrials    = "trials"

	StageMinPlayers = 1

	DualBossPct      = 70
	MinionHPPct      = 30
	MinionAtkPct     = 50
	MinionLevelDelta = 2

	NineFloorMaxFloor  = 9
	TrialsMaxFloor     = 5
	CorridorMaxFloor   = 8
	CorridorMapBase    = 78
	CorridorPortalBase = 2292
	CorridorBossBase   = 2300
	CorridorFirstBox   = 4925

	CorridorDailyBoxLow  = 4934
	CorridorDailyBoxHigh = 4935

	NineFloorItemLinhVu    = 3627
	NineFloorItemLongVu    = 3677
	NineFloorFirstLinhVu   = 2
	NineFloorFirstLongVu   = 2
	NineFloorDailyMaxClaim = 1
	NineFloorDirectGold    = 20

	TrialsMaxAttempts  = 5
	TrialsLivesDefault = 3
	TrialsStar3Score   = 70
	TrialsStar2Score   = 60
	TrialsStar1Score   = 40
	SafeReturnMapID    = 9

	PendingBagFullNotice = "Túi đồ đã đầy, quà vượt tầng được giữ lại"
	NotPartyLeaderMsg    = "Chỉ trưởng nhóm mới có thể khiêu chiến"
)

type StageFormation struct {
	Floor       int
	Name        string
	MapID       int
	NPCID       int
	DurationMin int
	Lives       int
	BossIDs     []int
	MinionIDs   []int
}

type StageBalanceConfig struct {
	TemplateCreatureID int
	MinLevel           int
	FloorPcts          []int
}

var StageBalanceConfigs = map[string]StageBalanceConfig{
	StageNineFloor: {
		TemplateCreatureID: 1307,
		MinLevel:           130,
		FloorPcts:          []int{50, 60, 75, 90, 100, 120, 150, 180, 220},
	},
	StageTrials: {
		TemplateCreatureID: 1307,
		MinLevel:           130,
		FloorPcts:          []int{60, 75, 90, 110, 140},
	},
	StageCorridor: {
		TemplateCreatureID: 2192,
		MinLevel:           0,
		FloorPcts:          []int{30, 40, 50, 60, 70, 80, 90, 100},
	},
}

var NineFloorFormations = map[int]StageFormation{
	1: {Floor: 1, Name: "Ma Chiến", NPCID: 1823, BossIDs: []int{1272}, MinionIDs: []int{1273, 1315}},
	2: {Floor: 2, Name: "Quỷ Vương", NPCID: 1824, BossIDs: []int{1274}, MinionIDs: []int{1275, 1276, 1277, 1278}},
	3: {Floor: 3, Name: "Chu Ma Vương", NPCID: 1827, BossIDs: []int{1284}, MinionIDs: []int{1285, 1286, 1287, 1288}},
	4: {Floor: 4, Name: "Ma Hồn", NPCID: 1828, BossIDs: []int{1269}, MinionIDs: []int{1292, 1293, 1294, 1295}},
	5: {Floor: 5, Name: "Avatar", NPCID: 1826, BossIDs: []int{1307}, MinionIDs: []int{1308, 1309, 1310, 1311}},
	6: {Floor: 6, Name: "Hydra", NPCID: 1830, BossIDs: []int{1300}, MinionIDs: []int{1301, 1301}},
	7: {Floor: 7, Name: "Atula Vương", NPCID: 1825, BossIDs: []int{1306}, MinionIDs: []int{1289, 1290}},
	8: {Floor: 8, Name: "Mehdi & Mehdi Em", NPCID: 1829, BossIDs: []int{1304, 1303}, MinionIDs: nil},
	9: {Floor: 9, Name: "Solomon", NPCID: 1831, BossIDs: []int{1312}, MinionIDs: []int{1313, 1316, 1317, 1318}},
}

var TrialsFormations = map[int]StageFormation{
	1: {Floor: 1, Name: "Thanatos", MapID: 561, NPCID: 2098, DurationMin: 15, Lives: TrialsLivesDefault, BossIDs: []int{1814}, MinionIDs: []int{1816, 1817, 1818, 1819}},
	2: {Floor: 2, Name: "Deeven", MapID: 559, NPCID: 2100, DurationMin: 15, Lives: TrialsLivesDefault, BossIDs: []int{1846}, MinionIDs: []int{1837, 1843, 1847, 1840}},
	3: {Floor: 3, Name: "Thánh Kiếm Orlando & Haka Leeds", MapID: 558, NPCID: 2102, DurationMin: 20, Lives: TrialsLivesDefault, BossIDs: []int{1803, 1802}, MinionIDs: []int{1794, 1795, 1796, 1797}},
	4: {Floor: 4, Name: "Pollux & Catos", MapID: 560, NPCID: 2099, DurationMin: 20, Lives: TrialsLivesDefault, BossIDs: []int{1822, 1821}, MinionIDs: []int{1827, 1828}},
	5: {Floor: 5, Name: "Tà Thần Khakass", MapID: 576, NPCID: 2101, DurationMin: 25, Lives: TrialsLivesDefault, BossIDs: []int{1833}, MinionIDs: []int{1834, 1835, 1836}},
}

func TrialsFloorByMap(mapID int) (StageFormation, bool) {
	for _, spec := range TrialsFormations {
		if spec.MapID == mapID {
			return spec, true
		}
	}
	return StageFormation{}, false
}

func TrialsFloorByNPC(npcID int) (StageFormation, bool) {
	for _, spec := range TrialsFormations {
		if spec.NPCID == npcID {
			return spec, true
		}
	}
	return StageFormation{}, false
}

func IsTrialsMap(mapID int) bool {
	_, ok := TrialsFloorByMap(mapID)
	return ok
}

func CorridorFloorByMap(mapID int) (int, bool) {
	if mapID >= CorridorMapBase+1 && mapID <= CorridorMapBase+CorridorMaxFloor {
		return mapID - CorridorMapBase, true
	}
	return 0, false
}

func CorridorMapForFloor(floor int) int {
	if floor < 1 {
		floor = 1
	}
	if floor > CorridorMaxFloor {
		floor = CorridorMaxFloor
	}
	return CorridorMapBase + floor
}
