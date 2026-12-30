// Desert Treasure (Kho Báu Đại Mạc) declaration: gate locks, quests, floor 4 chests, and chest recording.
package dungeonrun

import "context"

const (
	DesertTreasureChestItemID  = 295
	DesertTreasureChestQuestID = 1462
	DesertTreasureChestMapID   = 503
)

var DesertTreasureLockedGates = map[int]GateRule{
	1418: {
		GateID:     1418,
		MapID:      500,
		QuestID:    1457,
		BossNPCIDs: []int{684, 685},
		Hint:       "Cần trưởng nhóm hoàn thành nhiệm vụ Kho Báu Đại Mạc (1) hoặc hạ lại Bất Hủ Vương và Độc Xà Lãnh Chúa trong phiên này.",
	},
	1420: {
		GateID:     1420,
		MapID:      501,
		QuestID:    1459,
		BossNPCIDs: []int{686},
		Hint:       "Cần trưởng nhóm hoàn thành nhiệm vụ Kho Báu Đại Mạc (3) hoặc hạ lại Xác Ướp Hồi Sinh trong phiên này.",
	},
	1422: {
		GateID:     1422,
		MapID:      502,
		QuestID:    5418,
		BossNPCIDs: []int{688},
		Hint:       "Cần trưởng nhóm hoàn thành nhiệm vụ Kho Báu Đại Mạc (6) hoặc hạ lại Hướng Dẫn Vong Hồn trong phiên này.",
	},
	1425: {
		GateID:       1425,
		MapID:        503,
		QuestID:      1462,
		RequireChest: true,
		Hint:         "Cần trưởng nhóm hoàn thành nhiệm vụ Kho Báu Đại Mạc (7) hoặc mở Bảo Rương Cổ ở tầng 4 trong phiên này.",
	},
}

func init() {
	actions := map[int]ActionRule{}
	for _, npcID := range []int{195, 196, 197, 201, 202} {
		actions[npcID] = ActionRule{Kind: ActionQuestShard, MapID: DesertTreasureChestMapID, QuestID: DesertTreasureChestQuestID, ItemID: DesertTreasureChestItemID}
	}
	RegisterSpec(DungeonSpec{
		Key:        DesertTreasureKey,
		Name:       "Kho Báu Đại Mạc",
		StageKey:   StageKeyDesertTreasure,
		Maps:       []int{500, 501, 502, 503, 504},
		EntryMap:   DesertTreasureEntryMap,
		ExitMap:    DesertTreasureExitMap,
		MinLevel:   DesertTreasureMinLevel,
		TicketID:   DesertTreasureTicketID,
		TicketName: DesertTreasureTicketName,
		MinPlayers: DesertTreasureMinPlayers,
		Duration:   DesertTreasureDuration,
		QuestIDs:   []int{1457, 1458, 1459, 1460, 1461, 5418, 1462, 1463},
		Gates:      DesertTreasureLockedGates,
		Battles:    desertTreasureBattles(),
		Actions:    actions,
		Final: &FinalReward{
			BossNPCID: DesertTreasurePharaohNPCID,
			Rounds:    DesertTreasureRewardRounds,
			Percent:   100,
			Drops: []RewardDrop{
				{TemplateID: DesertTreasureGuaranteedItem, Qty: 1, IsBound: true, Rate: 1},
				{TemplateID: DesertTreasureRareBoxItem, Qty: 1, Rate: DesertTreasureRareBoxDropRate, RareBox: true},
			},
		},
	})
}

func (s *Service) RecordChestOpened(ctx context.Context, runID, charID int64, openGate1425 bool) error {
	_, err := s.MutateProgress(ctx, runID, func(p *Progress) bool {
		changed := false
		if !p.AnyChestOpened {
			p.AnyChestOpened = true
			changed = true
		}
		if charID > 0 {
			if p.OpenedChests == nil {
				p.OpenedChests = make(map[int64]bool)
			}
			if !p.OpenedChests[charID] {
				p.OpenedChests[charID] = true
				changed = true
			}
		}
		if openGate1425 && setFlag(&p.OpenedGates, 1425) {
			changed = true
		}
		return changed
	})
	return err
}
