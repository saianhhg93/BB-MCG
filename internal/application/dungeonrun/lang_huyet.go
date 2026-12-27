// Trở Về Lang Huyệt declaration: villagers' errands, timed totems, the two sides of floor 3, and the wolf demon.
//
// The spots of trees, hens and mushrooms are walkable points of map 510. The three gates that lead onward stand where the
// quest texts say; script positions are kept for every fight.
package dungeonrun

import "time"

const (
	LangHuyetKey      = "lang_huyet"
	StageKeyLangHuyet = "dungeon_lang_huyet"
	LangHuyetLevel    = 100

	LangHuyetTreeNPCID       = 1048
	LangHuyetHenNPCID        = 1041
	LangHuyetMushroomNPCID   = 1042
	LangHuyetBoarNPCID       = 1040
	LangHuyetShamanNPCID     = 1063
	LangHuyetFakeShamanNPCID = 1064
	LangHuyetFinalNPCID      = 1065
	LangHuyetFakeFinalNPCID  = 1066

	LangHuyetSeeds          = 20
	LangHuyetHens           = 15
	LangHuyetMushrooms      = 30
	LangHuyetGoats          = 25
	LangHuyetGoatCreature   = 718
	LangHuyetTotemWindow    = 5 * time.Minute
	LangHuyetFakesPerWin    = 2
	LangHuyetFakesMaxExtra  = 9
	LangHuyetFinalWins      = 2
	LangHuyetRewardPercent  = 200
	LangHuyetSpecialItem    = 5125
	langHuyetShamanFollower = 691
)

var (
	langHuyetGuards = []int{1052, 1053, 1054, 1055}
	langHuyetTotems = []int{1058, 1059, 1060, 1061, 1062}

	langHuyetTrees = []Point{{2760, 1180}, {2690, 960}, {2970, 660}, {2580, 600}, {1970, 960}}
	langHuyetHens  = []Point{
		{260, 2590}, {470, 2250}, {740, 2130}, {970, 2310}, {1070, 2670}, {1400, 2510}, {1680, 2390}, {1130, 1700},
		{580, 1790}, {400, 1560}, {1560, 1400}, {1860, 1290}, {1910, 1580}, {2500, 2260}, {2120, 2570},
	}
	langHuyetMushrooms = []Point{
		{3140, 2200}, {3640, 2560}, {3430, 1910}, {3750, 1640}, {820, 1080}, {600, 940}, {440, 400}, {770, 730}, {1130, 550}, {1440, 620},
	}
	langHuyetFakes = []Point{
		{1084, 870}, {1034, 820}, {1134, 920}, {1034, 920}, {1134, 820}, {984, 870}, {1184, 870}, {1084, 770}, {1084, 970}, {1184, 970},
	}
)

func langHuyetBattles() map[int]BattleRule {
	battles := map[int]BattleRule{
		1052: {MapID: 510, Rank: RankElite, CreatureID: 714, Followers: []int{713, 713}},
		1053: {MapID: 510, Rank: RankElite, CreatureID: 715, Followers: []int{716, 716}},
		1054: {MapID: 510, Rank: RankElite, CreatureID: 714, Followers: []int{717, 717}},
		1055: {MapID: 510, Rank: RankElite, CreatureID: 715, Followers: []int{714, 714}},
		LangHuyetShamanNPCID: {
			MapID: 513, Rank: RankMidBoss, CreatureID: 682, Followers: []int{714, 714, 715, 715},
		},
		LangHuyetFakeShamanNPCID: {
			MapID: 513, Rank: RankElite, CreatureID: 682, RequiredWins: len(langHuyetFakes), Fake: true,
			Followers: []int{langHuyetShamanFollower, langHuyetShamanFollower},
		},
		LangHuyetFinalNPCID: {
			MapID: 514, Rank: RankFinalBoss, CreatureID: 683, Followers: []int{691, 691, 692, 692},
			RequiredWins: LangHuyetFinalWins, Label: "Sói Yêu Quái",
		},
		LangHuyetFakeFinalNPCID: {
			MapID: 514, Rank: RankElite, CreatureID: 683, Followers: []int{691, 691}, Fake: true,
		},
	}
	for i, npcID := range langHuyetTotems {
		battles[npcID] = BattleRule{MapID: 511, Rank: RankElite, CreatureID: 707 + i, Followers: []int{712, 712}}
	}
	for npcID, rule := range battles {
		rule.NPCID = npcID
		battles[npcID] = rule
	}
	return battles
}

func langHuyetSpawns() []SpawnRule {
	return []SpawnRule{
		{NPCID: 1052, MapID: 510, Points: at(1144, 1110)},
		{NPCID: 1053, MapID: 510, Points: at(1294, 1029)},
		{NPCID: 1054, MapID: 510, Points: at(1504, 885)},
		{NPCID: 1055, MapID: 510, Points: at(1682, 800)},
		{NPCID: LangHuyetTreeNPCID, MapID: 510, Points: langHuyetTrees, Needs: langHuyetGuards},
		{NPCID: LangHuyetHenNPCID, MapID: 510, Points: langHuyetHens, Needs: []int{LangHuyetTreeNPCID}},
		{NPCID: LangHuyetMushroomNPCID, MapID: 510, Points: langHuyetMushrooms, Needs: []int{LangHuyetHenNPCID}},
		{NPCID: 1067, MapID: 510, Points: at(2150, 310), Needs: []int{LangHuyetMushroomNPCID}},

		{NPCID: 1058, MapID: 511, Points: at(1435, 1179)},
		{NPCID: 1059, MapID: 511, Points: at(1589, 1087)},
		{NPCID: 1060, MapID: 511, Points: at(1251, 1295)},
		{NPCID: 1061, MapID: 511, Points: at(1751, 991)},
		{NPCID: 1062, MapID: 511, Points: at(1911, 887)},
		{NPCID: 1043, MapID: 511, Points: at(2250, 570), Needs: langHuyetTotems},
		{NPCID: 1044, MapID: 511, Points: at(600, 2330), Needs: langHuyetTotems},

		{NPCID: LangHuyetShamanNPCID, MapID: 513, Points: at(904, 973)},
		{
			NPCID: LangHuyetFakeShamanNPCID, MapID: 513, Points: langHuyetFakes, GoneWith: []int{LangHuyetShamanNPCID},
			Initial: 1, PerWin: LangHuyetFakesPerWin, MaxExtra: LangHuyetFakesMaxExtra,
		},
		{NPCID: 921, MapID: 513, Points: at(540, 1920), Needs: []int{LangHuyetShamanNPCID}},

		{NPCID: 926, MapID: 512, Points: at(2050, 1290), Name: "Phía Tây Lang Huyệt Động Tầng 3 -> Tầng 2"},
		{NPCID: 1071, MapID: 512, Points: at(2320, 880), Needs: []int{LangHuyetBoarNPCID, LangHuyetShamanNPCID}, Name: "Lang Huyệt Động Tầng 3 -> Tầng 4"},

		{NPCID: LangHuyetFinalNPCID, MapID: 514, Points: at(1301, 770)},
		{NPCID: LangHuyetFakeFinalNPCID, MapID: 514, Points: at(1532, 668), GoneWith: []int{LangHuyetFinalNPCID}},
		{NPCID: 1068, MapID: 514, Points: at(1210, 890), Needs: []int{LangHuyetFinalNPCID}},
	}
}

func init() {
	RegisterSpec(DungeonSpec{
		Key: LangHuyetKey, Name: "Trở Về Lang Huyệt", StageKey: StageKeyLangHuyet,
		Maps: []int{510, 511, 512, 513, 514}, EntryMap: 510, ExitMap: 28,
		MinLevel: LangHuyetLevel, EnemyLevel: LangHuyetLevel, TicketID: 2016, TicketName: "Răng Sói Bạch Kim",
		MinPlayers: 1, Duration: 180 * time.Minute,
		QuestIDs: []int{3986, 3987, 3988, 3989, 3990, 3991, 3992},
		QuestNeeds: map[int]QuestNeed{
			3986: {Done: langHuyetGuards, Hint: "Chưa hạ hết bốn Cận Vệ canh giữ thôn dân."},
			3987: {Done: []int{LangHuyetTreeNPCID}, Hint: "Chưa gieo đủ 20 Hạt Giống Cây."},
			3988: {Done: []int{LangHuyetHenNPCID}, Hint: "Chưa tìm lại đủ 15 con Bát Vị Kê."},
			3989: {Done: []int{LangHuyetMushroomNPCID}, Hint: "Chưa hái đủ 30 Nấm Dại."},
			3990: {Done: langHuyetTotems, Hint: "Phong ấn của các Totem Cận Vệ vẫn còn."},
			3991: {Done: []int{LangHuyetShamanNPCID, LangHuyetBoarNPCID}, Hint: "Phải hạ Sói Phù Thủy ở phía Đông và 25 Dê Sói ở phía Tây tầng 3."},
			3992: {Done: []int{LangHuyetFinalNPCID}, Hint: "Sói Yêu Quái thật vẫn chưa bị đánh bại."},
		},
		Gates: map[int]GateRule{
			1067: {GateID: 1067, MapID: 510, ToMap: 511, Needs: []int{LangHuyetMushroomNPCID}, Hint: "Hãy giúp Vân Lộc Sơn Dân xong trước."},
			1043: {GateID: 1043, MapID: 511, ToMap: 513, Needs: langHuyetTotems, Hint: "Phong ấn chưa được giải trừ."},
			1044: {GateID: 1044, MapID: 511, ToMap: 512, Needs: langHuyetTotems, Hint: "Phong ấn chưa được giải trừ."},
			921:  {GateID: 921, MapID: 513, ToMap: 511, Needs: []int{LangHuyetShamanNPCID}, Hint: "Phải hạ Sói Phù Thủy thật trước."},
			926:  {GateID: 926, MapID: 512, ToMap: 511},
			1071: {GateID: 1071, MapID: 512, ToMap: 514, Needs: []int{LangHuyetBoarNPCID, LangHuyetShamanNPCID}, Hint: "Phải xong cả hai phía Đông và Tây của tầng 3."},
		},
		Battles: langHuyetBattles(),
		Actions: map[int]ActionRule{
			LangHuyetTreeNPCID: {
				Kind: ActionCollect, MapID: 510, ItemName: "Đã gieo Hạt Giống Cây", PerClaim: 4, Required: LangHuyetSeeds,
				Done: "Đã trồng lại đủ cây cho thôn dân. Bầy Bát Vị Kê đang chạy lạc quanh đây!",
			},
			LangHuyetHenNPCID: {
				Kind: ActionCollect, MapID: 510, ItemName: "Bát Vị Kê", PerClaim: 1, Required: LangHuyetHens,
				Done: "Đã tìm lại đủ Bát Vị Kê. Nấm Dại đang mọc quanh đây, hãy hái cho thôn dân.",
			},
			LangHuyetMushroomNPCID: {
				Kind: ActionCollect, MapID: 510, ItemName: "Nấm Dại", PerClaim: 3, Required: LangHuyetMushrooms,
				Done: "Đã hái đủ Nấm Dại. Cổng dẫn xuống tầng 2 đã xuất hiện ở (215,31).",
			},
			LangHuyetBoarNPCID: {
				Kind: ActionInfo, MapID: 512, ItemName: "Dê Sói đã hạ", Required: LangHuyetGoats,
				Missing: "Hãy đi quanh đây và đánh bại chúng.", Done: "Đã đủ 25 Dê Sói. Hạ cả Sói Phù Thủy ở phía Đông thì cổng xuống tầng 4 sẽ mở.",
			},
			1068: {Kind: ActionMoneyChest, MapID: 514},
		},
		Spawns: langHuyetSpawns(),
		Timed:  &TimedGroup{NPCIDs: langHuyetTotems, Window: LangHuyetTotemWindow, Label: "Totem Cận Vệ"},
		Hunts: []HuntRule{{
			CreatureIDs: []int{LangHuyetGoatCreature}, MapID: 512, NPCID: LangHuyetBoarNPCID, Required: LangHuyetGoats, Label: "Dê Sói",
		}},
		Final: &FinalReward{
			BossNPCID: LangHuyetFinalNPCID, Rounds: 10, Percent: LangHuyetRewardPercent, OncePerDay: true,
			Drops: []RewardDrop{
				{TemplateID: LangHuyetSpecialItem, Qty: 1, Rate: 0.5},
				{TemplateID: 4673, Qty: 2, IsBound: true, Rate: 1},
				{TemplateID: 4913, Qty: 10, Rate: 1},
			},
		},
	})
}
