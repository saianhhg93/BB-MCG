// Thế Giới Số declaration: shards of Tiểu Q, two guardians, the truth gates, dark gears, then the demon and its evolution.
//
// The leader who opens the run keeps the quests to the end. Everyone may look for Tiểu Q alone. Each Tiểu Ma Thú beaten
// on the island weakens the demon in both forms. All chosen numbers and the route of the gates are in balance_m46.go.
package dungeonrun

import "time"

const (
	DigitalWorldKey      = "the_gioi_so"
	StageKeyDigitalWorld = "dungeon_the_gioi_so"

	DigitalForestMap = 578
	DigitalTruthMap  = 579
	DigitalIslandMap = 580
	DigitalExitMap   = 88

	DigitalMinLevel    = 151
	DigitalMinPlayers  = 2
	DigitalTicketID    = 5973
	DigitalTicketName  = "Thời Không Đăng"
	DigitalOpenQuestID = 50332
	DigitalDailyTask   = "41"

	DigitalDoorNPCID        = 2411
	DigitalForestElderNPCID = 2412
	DigitalIslandElderNPCID = 2413
	DigitalSteelNPCID       = 2414
	DigitalDragonNPCID      = 2415
	DigitalImpNPCID         = 2416
	DigitalTinyQNPCID       = 2417
	DigitalDemonNPCID       = 2418
	DigitalFinalNPCID       = 2419
	DigitalForestGateNPCID  = 2420
	DigitalLightGateNPCID   = 2441
	DigitalGearNPCID        = 2442
	DigitalChestNPCID       = 2443
	DigitalGuideNPCID       = 2444
	DigitalTruthElderNPCID  = 2445

	DigitalShards = 30
	DigitalGears  = 30
)

func digitalBattles() map[int]BattleRule {
	boss := &WinShare{ExpPermille: 1000, MoneyPermille: 500}
	weaken := &WeakenRule{NPCID: DigitalImpNPCID, PerWin: M46WeakenPerWin, Max: M46WeakenMax}
	battles := map[int]BattleRule{
		DigitalTinyQNPCID: {
			MapID: DigitalForestMap, RequiredWins: DigitalShards, Rank: RankElite, CreatureID: 2154, AnyMember: true,
			Share: &WinShare{ExpPermille: 10, MoneyPermille: 10},
		},
		DigitalSteelNPCID:  {MapID: DigitalForestMap, Rank: RankMidBoss, CreatureID: 2156, Followers: []int{2160, 2160, 2160, 2160}, Share: boss},
		DigitalDragonNPCID: {MapID: DigitalForestMap, Rank: RankMidBoss, CreatureID: 2157, Followers: []int{2161, 2161, 2161, 2161}, Share: boss},
		DigitalImpNPCID: {
			MapID: DigitalIslandMap, RequiredWins: len(m46ImpSpots), Rank: RankElite, CreatureID: 2155, Followers: []int{2162, 2162},
			Share: boss, Label: "Tiểu Ma Thú",
		},
		DigitalDemonNPCID: {MapID: DigitalIslandMap, Rank: RankMidBoss, CreatureID: 2158, Followers: []int{2163, 2163, 2163, 2163}, Share: boss, Weaken: weaken},
		DigitalFinalNPCID: {MapID: DigitalIslandMap, Rank: RankFinalBoss, CreatureID: 2159, Followers: []int{2162, 2162, 2163, 2163}, Share: boss, Weaken: weaken},
	}
	for npcID, rule := range battles {
		rule.NPCID = npcID
		battles[npcID] = rule
	}
	return battles
}

func digitalGates() map[int]GateRule {
	guardians := []int{DigitalSteelNPCID, DigitalDragonNPCID}
	gates := map[int]GateRule{
		DigitalForestGateNPCID: {
			MapID: DigitalForestMap, ToMap: DigitalTruthMap, Needs: guardians, Hint: "Phải hạ Su Su Sắt và Bạo Long Thú trước.",
		},
		DigitalLightGateNPCID: {MapID: DigitalTruthMap, ToMap: DigitalIslandMap},
	}
	for npcID, point := range M46Portals {
		gates[npcID] = GateRule{MapID: DigitalTruthMap, ToMap: DigitalTruthMap, Landing: &point}
	}
	for npcID, rule := range gates {
		rule.GateID = npcID
		gates[npcID] = rule
	}
	return gates
}

func init() {
	shards, gear := []int{DigitalTinyQNPCID}, []int{DigitalGearNPCID}
	guardians, final := []int{DigitalSteelNPCID, DigitalDragonNPCID}, []int{DigitalFinalNPCID}
	RegisterSpec(DungeonSpec{
		Key: DigitalWorldKey, Name: "Thế Giới Số", StageKey: StageKeyDigitalWorld,
		Maps: []int{DigitalForestMap, DigitalTruthMap, DigitalIslandMap}, EntryMap: DigitalForestMap, ExitMap: DigitalExitMap,
		MinLevel: DigitalMinLevel, EnemyLevel: DigitalMinLevel, TicketID: DigitalTicketID, TicketName: DigitalTicketName, CheckTicketExpiry: true,
		MinPlayers: DigitalMinPlayers, Duration: 180 * time.Minute, DailyEntryLimit: 1, Difficulties: M46Difficulties,
		FixedLeader: true, DailyTask: DigitalDailyTask,
		QuestIDs: []int{50333, 50334, 50335, 50336},
		QuestNeeds: map[int]QuestNeed{
			50333: {Done: shards, Hint: "Cả nhóm chưa thu thập đủ 30 Mảnh Vỡ Thần Lực từ Tiểu Q."},
			50334: {Done: guardians, Hint: "Chưa hạ hết Su Su Sắt và Bạo Long Thú."},
			50335: {Done: gear, Hint: "Cả nhóm chưa thu thập đủ 30 Bánh Răng Hắc Ám."},
			50336: {Done: final, Hint: "Ác Ma Thú Siêu Cấp vẫn chưa bị đánh bại."},
		},
		Gates:   digitalGates(),
		Battles: digitalBattles(),
		Actions: map[int]ActionRule{
			DigitalTinyQNPCID: {
				Kind: ActionTalk, MapID: DigitalForestMap, ItemName: "Mảnh Vỡ Thần Lực", PerClaim: 1, Required: DigitalShards, Talk: M46Talk,
				Done: "Đã đủ 30 Mảnh Vỡ Thần Lực! Su Su Sắt và Bạo Long Thú đã xuất hiện trong rừng.",
			},
			DigitalGearNPCID: {
				Kind: ActionCollect, MapID: DigitalIslandMap, ItemName: "Bánh Răng Hắc Ám", PerClaim: 1, Required: DigitalGears,
				Done: "Đã đủ 30 Bánh Răng Hắc Ám! Ác Ma Thú Sơ Cấp đã xuất hiện ở (264,86).",
			},
			DigitalChestNPCID: {Kind: ActionMoneyChest, MapID: DigitalIslandMap},
		},
		Spawns: []SpawnRule{
			{NPCID: DigitalTinyQNPCID, MapID: DigitalForestMap, Points: m46ShardSpots, Standing: M46ShardStanding},
			{NPCID: DigitalSteelNPCID, MapID: DigitalForestMap, Points: m46SteelSpot, Needs: shards},
			{NPCID: DigitalDragonNPCID, MapID: DigitalForestMap, Points: m46DragonSpot, Needs: shards},
			{NPCID: DigitalForestGateNPCID, MapID: DigitalForestMap, Points: at(1817, 485), Needs: guardians},
			{NPCID: DigitalGearNPCID, MapID: DigitalIslandMap, Points: m46GearSpots, Standing: M46GearStanding},
			{NPCID: DigitalImpNPCID, MapID: DigitalIslandMap, Points: m46ImpSpots, GoneWith: final},
			{NPCID: DigitalDemonNPCID, MapID: DigitalIslandMap, Points: at(2649, 869), Needs: gear},
			{NPCID: DigitalFinalNPCID, MapID: DigitalIslandMap, Points: at(2649, 869), Needs: []int{DigitalDemonNPCID}},
			{NPCID: DigitalChestNPCID, MapID: DigitalIslandMap, Points: at(560, 1510), Needs: final},
			{NPCID: DigitalGuideNPCID, MapID: DigitalIslandMap, Points: m46GuideSpot, Needs: final},
		},
		Final: &FinalReward{
			BossNPCID: DigitalFinalNPCID, Rounds: M46FinalRounds, Percent: M46FinalPercent, OncePerDay: true,
			Drops: []RewardDrop{
				{TemplateID: 4673, Qty: M46StoneQty, IsBound: true, Rate: 1},
				{TemplateID: 4913, Qty: M46CrystalQty, Rate: 1},
				{TemplateID: M46FeatherItemID, Qty: M46FeatherQty, IsBound: true, Rate: 1},
			},
		},
	})
}
