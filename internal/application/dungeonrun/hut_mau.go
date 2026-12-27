// Quỷ Hút Máu declaration: four soldiers, two sealed weapons with their keepers, the king, then his legion, in three difficulties.
//
// Positions are those of the original script. The two seal items had no source in the data, so the last two soldiers give them.
package dungeonrun

import "time"

const (
	HutMauKey      = "quy_hut_mau"
	StageKeyHutMau = "dungeon_quy_hut_mau"
	HutMauMap      = 69
	HutMauLevel    = 120

	HutMauGeneralNPCID        = 1736
	HutMauStrategistNPCID     = 1737
	HutMauGeneralSealNPCID    = 1738
	HutMauStrategistSealNPCID = 1739
	HutMauKingNPCID           = 1740
	HutMauFinalNPCID          = 1741

	HutMauRacketItem = 3440
	HutMauRacketName = "Vợt Muỗi Vô Ưu"
	HutMauCoilItem   = 3441
	HutMauCoilName   = "Nhang Muỗi Vô Ưu"

	HutMauRewardPercent = 200
	HutMauSpecialItem   = 5126
)

var (
	hutMauSoldiers     = []int{1732, 1733, 1734, 1735}
	hutMauDifficulties = []Difficulty{
		{Name: "Dễ", StatPct: 100, RewardPct: 100},
		{Name: "Thường", StatPct: 150, RewardPct: 125},
		{Name: "Khó", StatPct: 200, RewardPct: 150},
	}
)

func hutMauBattles() map[int]BattleRule {
	battles := map[int]BattleRule{
		1732: {Rank: RankElite, CreatureID: 1185, Followers: []int{1192, 1192}},
		1733: {Rank: RankElite, CreatureID: 1186, Followers: []int{1192, 1192}},
		1734: {Rank: RankElite, CreatureID: 1187, Followers: []int{1192, 1192}, GrantItemID: HutMauRacketItem, GrantName: HutMauRacketName},
		1735: {Rank: RankElite, CreatureID: 1188, Followers: []int{1192, 1192}, GrantItemID: HutMauCoilItem, GrantName: HutMauCoilName},
		HutMauGeneralNPCID: {
			Rank: RankMidBoss, CreatureID: 1189, Followers: []int{1192, 1192, 1192, 1192},
			Needs: []int{HutMauGeneralSealNPCID}, Hint: "Phong ấn còn che chở Muỗi Tướng Quân. Hãy hóa giải Thần Khí bên cạnh trước.",
		},
		HutMauStrategistNPCID: {
			Rank: RankMidBoss, CreatureID: 1190, Followers: []int{1192, 1192, 1192, 1192},
			Needs: []int{HutMauStrategistSealNPCID}, Hint: "Phong ấn còn che chở Muỗi Quân Sư. Hãy hóa giải Thần Khí bên cạnh trước.",
		},
		HutMauKingNPCID:  {Rank: RankMidBoss, CreatureID: 1191, Followers: []int{1192, 1192, 1192, 1192}},
		HutMauFinalNPCID: {Rank: RankFinalBoss, CreatureID: 1191, Followers: []int{1189, 1190, 1192, 1192}},
	}
	for npcID, rule := range battles {
		rule.NPCID, rule.MapID = npcID, HutMauMap
		battles[npcID] = rule
	}
	return battles
}

func init() {
	RegisterSpec(DungeonSpec{
		Key: HutMauKey, Name: "Quỷ Hút Máu", StageKey: StageKeyHutMau,
		Maps: []int{HutMauMap}, EntryMap: HutMauMap, ExitMap: 67,
		MinLevel: HutMauLevel, EnemyLevel: HutMauLevel, TicketID: 3444, TicketName: "Thư Cầu Cứu Kỳ Quái",
		MinPlayers: 1, Duration: 180 * time.Minute, Difficulties: hutMauDifficulties,
		QuestIDs: []int{5448, 5449, 5450, 5451, 5452},
		QuestNeeds: map[int]QuestNeed{
			5448: {Done: hutMauSoldiers, Hint: "Chưa đánh đuổi hết bốn Muỗi Tiểu Binh."},
			5449: {Done: []int{HutMauGeneralNPCID, HutMauGeneralSealNPCID}, Hint: "Chưa hóa giải Vợt Muỗi và hạ Muỗi Tướng Quân."},
			5450: {Done: []int{HutMauStrategistNPCID, HutMauStrategistSealNPCID}, Hint: "Chưa hóa giải Nhang Muỗi và hạ Muỗi Quân Sư."},
			5451: {Done: []int{HutMauKingNPCID}, Hint: "Chưa đánh bại Muỗi Đại Vương."},
			5452: {Done: []int{HutMauFinalNPCID}, Hint: "Chưa đánh bại Quân Đoàn Muỗi."},
		},
		Battles: hutMauBattles(),
		Actions: map[int]ActionRule{
			HutMauGeneralSealNPCID: {
				Kind: ActionStele, MapID: HutMauMap, ItemID: HutMauRacketItem,
				Missing: "Cần [" + HutMauRacketName + "] để hóa giải phong ấn. Muỗi Tiểu Binh Bính đang giữ nó.",
				Success: "Phong ấn đã được hóa giải, Muỗi Tướng Quân không còn được che chở!",
			},
			HutMauStrategistSealNPCID: {
				Kind: ActionStele, MapID: HutMauMap, ItemID: HutMauCoilItem,
				Missing: "Cần [" + HutMauCoilName + "] để hóa giải phong ấn. Muỗi Tiểu Binh Đinh đang giữ nó.",
				Success: "Phong ấn đã được hóa giải, Muỗi Quân Sư không còn được che chở!",
			},
			1744: {Kind: ActionMoneyChest, MapID: HutMauMap},
		},
		Spawns: []SpawnRule{
			{NPCID: 1732, MapID: HutMauMap, Points: at(640, 260)},
			{NPCID: 1733, MapID: HutMauMap, Points: at(880, 260)},
			{NPCID: 1734, MapID: HutMauMap, Points: at(1170, 300)},
			{NPCID: 1735, MapID: HutMauMap, Points: at(1330, 370)},
			{NPCID: HutMauGeneralNPCID, MapID: HutMauMap, Points: at(450, 700), Needs: hutMauSoldiers},
			{NPCID: HutMauGeneralSealNPCID, MapID: HutMauMap, Points: at(400, 630), Needs: hutMauSoldiers},
			{NPCID: HutMauStrategistNPCID, MapID: HutMauMap, Points: at(720, 1430), Needs: hutMauSoldiers},
			{NPCID: HutMauStrategistSealNPCID, MapID: HutMauMap, Points: at(740, 1330), Needs: hutMauSoldiers},
			{NPCID: HutMauKingNPCID, MapID: HutMauMap, Points: at(1400, 1385), Needs: []int{HutMauGeneralNPCID, HutMauStrategistNPCID}},
			{NPCID: HutMauFinalNPCID, MapID: HutMauMap, Points: at(2050, 1050), Needs: []int{HutMauKingNPCID}},
			{NPCID: 1743, MapID: HutMauMap, Points: at(1550, 1030), Needs: []int{HutMauFinalNPCID}},
			{NPCID: 1744, MapID: HutMauMap, Points: at(650, 280), Needs: []int{HutMauFinalNPCID}},
			{NPCID: 1745, MapID: HutMauMap, Points: at(530, 230), Needs: []int{HutMauFinalNPCID}},
		},
		Final: &FinalReward{
			BossNPCID: HutMauFinalNPCID, Rounds: 10, Percent: HutMauRewardPercent, OncePerDay: true,
			Drops: []RewardDrop{
				{TemplateID: HutMauSpecialItem, Qty: 1, Rate: 0.5},
				{TemplateID: 4673, Qty: 3, IsBound: true, Rate: 1},
				{TemplateID: 4913, Qty: 12, Rate: 1},
			},
		},
	})
}
