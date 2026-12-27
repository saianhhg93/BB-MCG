// Liệt Diễm Thâm Uyên declaration: crystals and guards, patrol and Carl, fiends and Mamun, then the warlock and Abate.
//
// Points come from the original scripts and the walkable points of maps 517 and 518. Map 519 has no such list, so the nine
// fiends stand in a grid around the single point of the script.
package dungeonrun

import "time"

const (
	LietDiemKey      = "liet_diem_tham_uyen"
	StageKeyLietDiem = "dungeon_liet_diem_tham_uyen"
	LietDiemLevel    = 90

	LietDiemCrystalNPCID = 1561
	LietDiemGuardNPCID   = 1562
	LietDiemPatrolNPCID  = 1565
	LietDiemCarlNPCID    = 1566
	LietDiemFiendNPCID   = 1569
	LietDiemMamunNPCID   = 1578
	LietDiemFinalNPCID   = 1581
	LietDiemWarlockNPCID = 1582

	LietDiemCrystalsNeeded  = 30
	LietDiemCrystalPerClick = 3
	LietDiemRewardPercent   = 150
	LietDiemSpecialItem     = 5124
)

var (
	lietDiemCrystals = []Point{
		{4488, 2012}, {4745, 2145}, {4809, 1625}, {4009, 1417}, {4193, 1329},
		{3673, 1001}, {3337, 2033}, {3105, 1873}, {2857, 1985}, {4865, 1217},
	}
	lietDiemGuards = []Point{
		{4292, 1918}, {4625, 1121}, {4009, 809}, {3641, 609}, {3113, 609},
		{2937, 721}, {2697, 841}, {2465, 961}, {2200, 1057}, {1833, 841},
	}
	lietDiemPatrols = []Point{
		{4292, 1918}, {4625, 1985}, {4953, 1825}, {4305, 841}, {4321, 1281}, {3938, 1057},
		{3673, 961}, {3441, 841}, {3201, 721}, {3033, 1873}, {3281, 1985}, {2801, 2033},
	}
)

func grid(center Point, columns, rows, step int) []Point {
	out := make([]Point, 0, columns*rows)
	for row := range rows {
		for col := range columns {
			out = append(out, Point{X: center.X + (col-columns/2)*step, Y: center.Y + (row-rows/2)*step})
		}
	}
	return out
}

func lietDiemBattles() map[int]BattleRule {
	battles := map[int]BattleRule{
		LietDiemGuardNPCID:   {MapID: 517, RequiredWins: len(lietDiemGuards), Rank: RankElite, CreatureID: 961, Followers: []int{954, 955}, Label: "Lính Hộ Vệ"},
		LietDiemPatrolNPCID:  {MapID: 518, RequiredWins: len(lietDiemPatrols), Rank: RankElite, CreatureID: 960, Followers: []int{955, 956}, Label: "Linh Tuần Tra"},
		LietDiemCarlNPCID:    {MapID: 518, Rank: RankMidBoss, CreatureID: 959, Followers: []int{960, 960, 960, 960}},
		LietDiemFiendNPCID:   {MapID: 519, RequiredWins: 9, Rank: RankElite, CreatureID: 962, Followers: []int{956, 956}, Label: "Cuồng Ma Liệt Diễm"},
		LietDiemMamunNPCID:   {MapID: 519, Rank: RankMidBoss, CreatureID: 958, Followers: []int{965, 965, 965, 965}},
		LietDiemWarlockNPCID: {MapID: 520, Rank: RankElite, CreatureID: 963, Followers: []int{966, 966}},
		LietDiemFinalNPCID:   {MapID: 520, Rank: RankFinalBoss, CreatureID: 957, Followers: []int{964, 964, 964, 964}},
	}
	for npcID, rule := range battles {
		rule.NPCID = npcID
		battles[npcID] = rule
	}
	return battles
}

func init() {
	RegisterSpec(DungeonSpec{
		Key: LietDiemKey, Name: "Liệt Diễm Thâm Uyên", StageKey: StageKeyLietDiem,
		Maps: []int{517, 518, 519, 520}, EntryMap: 517, ExitMap: 23,
		MinLevel: LietDiemLevel, EnemyLevel: LietDiemLevel, TicketID: 2845, TicketName: "Truyền Thuyết Thâm Uyên",
		MinPlayers: 1, Duration: 180 * time.Minute,
		QuestIDs: []int{5185, 5186, 5187, 5188},
		QuestNeeds: map[int]QuestNeed{
			5185: {Done: []int{LietDiemCrystalNPCID}, Hint: "Cả nhóm chưa đào đủ 30 Tinh Lạp Ma Hóa từ Pha Lê Ma Hóa."},
			5186: {Done: []int{LietDiemPatrolNPCID, LietDiemCarlNPCID}, Hint: "Chưa hạ hết Linh Tuần Tra và Đội Trưởng Tuần Tra Carl."},
			5187: {Done: []int{LietDiemFiendNPCID, LietDiemMamunNPCID}, Hint: "Chưa hạ đủ 9 Cuồng Ma Liệt Diễm và Mamun."},
			5188: {Done: []int{LietDiemWarlockNPCID, LietDiemFinalNPCID}, Hint: "Địa Ngục Ma Đế Abate vẫn chưa bị đánh bại."},
		},
		Gates: map[int]GateRule{
			1563: {GateID: 1563, MapID: 517, ToMap: 518, Needs: []int{LietDiemGuardNPCID}, Hint: "Phải hạ hết Lính Hộ Vệ trước."},
			1567: {GateID: 1567, MapID: 518, ToMap: 519, Needs: []int{LietDiemCarlNPCID}, Hint: "Phải hạ Đội Trưởng Tuần Tra Carl trước."},
			1579: {GateID: 1579, MapID: 519, ToMap: 520, Needs: []int{LietDiemMamunNPCID}, Hint: "Phải hạ Mamun trước."},
		},
		Battles: lietDiemBattles(),
		Actions: map[int]ActionRule{
			LietDiemCrystalNPCID: {
				Kind: ActionCollect, MapID: 517, ItemName: "Tinh Lạp Ma Hóa", PerClaim: LietDiemCrystalPerClick, Required: LietDiemCrystalsNeeded,
				Done: "Đã đủ 30 Tinh Lạp Ma Hóa, hãy quay lại gặp Linh Hồn Công Chúa Kamera.",
			},
			1564: {Kind: ActionMoneyChest, MapID: 517},
			1583: {Kind: ActionMoneyChest, MapID: 520},
		},
		Spawns: []SpawnRule{
			{NPCID: LietDiemCrystalNPCID, MapID: 517, Points: lietDiemCrystals},
			{NPCID: LietDiemGuardNPCID, MapID: 517, Points: lietDiemGuards},
			{NPCID: 1563, MapID: 517, Points: at(1817, 485), Needs: []int{LietDiemGuardNPCID}},
			{NPCID: 1564, MapID: 517, Points: at(1753, 481), Needs: []int{LietDiemGuardNPCID}},
			{NPCID: LietDiemPatrolNPCID, MapID: 518, Points: lietDiemPatrols},
			{NPCID: LietDiemCarlNPCID, MapID: 518, Points: at(4167, 1914), Needs: []int{LietDiemPatrolNPCID}},
			{NPCID: 1567, MapID: 518, Points: at(2700, 1100), Needs: []int{LietDiemCarlNPCID}},
			{NPCID: LietDiemFiendNPCID, MapID: 519, Points: grid(Point{3095, 2034}, 3, 3, 90)},
			{NPCID: LietDiemMamunNPCID, MapID: 519, Points: at(2000, 1250), Needs: []int{LietDiemFiendNPCID}},
			{NPCID: 1579, MapID: 519, Points: at(2700, 1100), Needs: []int{LietDiemMamunNPCID}},
			{NPCID: LietDiemWarlockNPCID, MapID: 520, Points: at(875, 1936)},
			{NPCID: LietDiemFinalNPCID, MapID: 520, Points: at(2150, 262), Needs: []int{LietDiemWarlockNPCID}},
			{NPCID: 1583, MapID: 520, Points: at(2560, 1100), Needs: []int{LietDiemFinalNPCID}},
			{NPCID: 1584, MapID: 520, Points: at(2700, 1100), Needs: []int{LietDiemFinalNPCID}},
		},
		Hunts: []HuntRule{{
			CreatureIDs: []int{954, 955}, MapID: 517, NPCID: LietDiemCrystalNPCID,
			Required: LietDiemCrystalsNeeded, Label: "Tinh Lạp Ma Hóa",
		}},
		Final: &FinalReward{
			BossNPCID: LietDiemFinalNPCID, Rounds: 10, Percent: LietDiemRewardPercent, OncePerDay: true,
			Drops: []RewardDrop{
				{TemplateID: LietDiemSpecialItem, Qty: 1, Rate: 0.5},
				{TemplateID: 4673, Qty: 2, IsBound: true, Rate: 1},
				{TemplateID: 4913, Qty: 8, Rate: 1},
			},
		},
	})
}
