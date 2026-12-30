// Lục Tiên Cảnh declaration: five floors, one correct gate on floor 2, examiners, flowers, and the two witches.
package dungeonrun

import "time"

const (
	LucTienKey      = "luc_tien_canh"
	StageKeyLucTien = "dungeon_luc_tien_canh"

	LucTienShellItemID   = 1984
	LucTienCloverItemID  = 1985
	LucTienGateKeyItemID = 1996

	LucTienShellPerAnswer = 2
	LucTienItemsRequired  = 10

	LucTienEastWitchNPCID = 967
	LucTienLeaderNPCID    = 984

	LucTienRewardRounds   = 10
	LucTienRewardPercent  = 150
	LucTienRareBoxItem    = 5123
	LucTienRareBoxRate    = 0.5
	LucTienGuaranteedItem = 4673
	LucTienExtraItem      = 4913
	LucTienExtraQty       = 5
)

var (
	LucTienEastWitchScale = StatScale{HP: 100, Atk: 100, Def: 60}
	LucTienEastMinions    = map[int]StatScale{653: {HP: 35, Atk: 15, Def: 10}, 654: {HP: 25, Atk: 25, Def: 20}}
	LucTienLeaderScale    = StatScale{HP: 200, Atk: 100, Def: 60}
	LucTienLeaderMinions  = map[int]StatScale{653: {HP: 40, Atk: 15, Def: 10}, 654: {HP: 35, Atk: 28, Def: 20}}

	lucTienRandomGates = []int{970, 972, 994, 995, 1038}
	lucTienExaminers   = []int{973, 996, 997, 1002, 1003}
	lucTienFlowers     = []int{976, 978, 979, 980, 982, 998, 1004, 1005, 1045, 1046}
	lucTienFakeLeaders = []int{993, 999, 1000, 1001}
)

func lucTienGates() map[int]GateRule {
	gates := map[int]GateRule{
		968:  {MapID: 505, ToMap: 506, QuestID: 3813, Hint: "Cần trưởng nhóm hoàn thành Thử Thách Võ Nghệ trong hôm nay."},
		1039: {MapID: 507, ToMap: 508, QuestID: 3816, Hint: "Cần trưởng nhóm hoàn thành Thử Thách Trí Tuệ trong hôm nay."},
		819:  {MapID: 508, ToMap: 509, QuestID: 3817, Hint: "Cần trưởng nhóm hoàn thành Thử Thách Vận Số trong hôm nay."},
	}
	for _, npcID := range lucTienRandomGates {
		gates[npcID] = GateRule{
			MapID: 506, ToMap: 507, QuestID: 3814, RandomGroup: "luc_tien_floor_2",
			KeyItemID: LucTienGateKeyItemID, KeyItemName: "Chìa Khóa Vạn Năng",
			Hint: "Cần trưởng nhóm hoàn thành Khả Năng Hợp Tác (1) trong hôm nay.",
		}
	}
	for npcID, rule := range gates {
		rule.GateID = npcID
		rule.QuestToday = true
		gates[npcID] = rule
	}
	return gates
}

func lucTienActions() map[int]ActionRule {
	actions := map[int]ActionRule{}
	for _, npcID := range lucTienExaminers {
		actions[npcID] = ActionRule{
			Kind: ActionQuiz, MapID: 507, QuestID: 3816, ItemID: LucTienShellItemID, ItemName: "Vỏ Sò Tượng Trưng Trí Tuệ",
			PerClaim: LucTienShellPerAnswer, Required: LucTienItemsRequired, Group: lucTienExaminers,
		}
	}
	for _, npcID := range lucTienFlowers {
		actions[npcID] = ActionRule{
			Kind: ActionGather, MapID: 508, QuestID: 3817, ItemID: LucTienCloverItemID, ItemName: "Cỏ Bốn Lá Tượng Trưng May Mắn",
			PerClaim: 1, Required: LucTienItemsRequired, Group: lucTienFlowers,
		}
	}
	for _, npcID := range lucTienFakeLeaders {
		actions[npcID] = ActionRule{Kind: ActionScatter, MapID: 509, ToMaps: []int{505, 506, 507, 508}}
	}
	return actions
}

func init() {
	RegisterSpec(DungeonSpec{
		Key: LucTienKey, Name: "Lục Tiên Cảnh", StageKey: StageKeyLucTien,
		Maps: []int{505, 506, 507, 508, 509}, EntryMap: 505, ExitMap: 35,
		MinLevel: 80, TicketID: 1973, TicketName: "Chìa Khóa Tiên Cảnh",
		MinPlayers: 1, Duration: 120 * time.Minute,
		QuestIDs: []int{3813, 3814, 3815, 3816, 3817, 3818, 3820, 3821, 3976, 3978},
		Gates:    lucTienGates(),
		Battles: map[int]BattleRule{
			LucTienEastWitchNPCID: {
				NPCID: LucTienEastWitchNPCID, MapID: 505, QuestID: 3818, CreatureID: 634, QuestNPC: true,
				Start: StartIfRosterDoing, Boss: LucTienEastWitchScale, Minions: LucTienEastMinions,
			},
			LucTienLeaderNPCID: {
				NPCID: LucTienLeaderNPCID, MapID: 509, QuestID: 3821, CreatureID: 633, QuestNPC: true,
				Start: StartIfLeaderDoingOrDone, Boss: LucTienLeaderScale, Minions: LucTienLeaderMinions,
			},
		},
		Actions: lucTienActions(),
		Final: &FinalReward{
			BossNPCID: LucTienLeaderNPCID, Rounds: LucTienRewardRounds, Percent: LucTienRewardPercent, OncePerDay: true,
			Drops: []RewardDrop{
				{TemplateID: LucTienGuaranteedItem, Qty: 1, IsBound: true, Rate: 1},
				{TemplateID: LucTienExtraItem, Qty: LucTienExtraQty, Rate: 1},
				{TemplateID: LucTienRareBoxItem, Qty: 1, Rate: LucTienRareBoxRate, RareBox: true},
			},
		},
	})
}
