// Desert Treasure (Kho Báu Đại Mạc) M35 stat scaling constants and battle declarations.
package dungeonrun

const (
	DesertTreasureM35MainBossHPPct  = 4
	DesertTreasureM35MainBossAtkPct = 8
	DesertTreasureM35MainBossDefPct = 10

	DesertTreasureM35MinionHPPct  = 12
	DesertTreasureM35MinionAtkPct = 15
	DesertTreasureM35MinionDefPct = 20

	DesertTreasureM35PharaohGuardHPPct  = 1
	DesertTreasureM35PharaohGuardAtkPct = 4
	DesertTreasureM35PharaohGuardDefPct = 8

	DesertTreasureM35TreasureHPPct  = 2
	DesertTreasureM35TreasureAtkPct = 4
	DesertTreasureM35TreasureDefPct = 5

	DesertTreasurePharaohNPCID    = 689
	DesertTreasureGuaranteedItem  = 4673
	DesertTreasureRareBoxItem     = 5122
	DesertTreasureRareBoxDropRate = 0.5
	DesertTreasureRewardRounds    = 10
)

func desertTreasureBattles() map[int]BattleRule {
	mainBoss := StatScale{DesertTreasureM35MainBossHPPct, DesertTreasureM35MainBossAtkPct, DesertTreasureM35MainBossDefPct}
	minion := StatScale{DesertTreasureM35MinionHPPct, DesertTreasureM35MinionAtkPct, DesertTreasureM35MinionDefPct}
	guard := StatScale{DesertTreasureM35PharaohGuardHPPct, DesertTreasureM35PharaohGuardAtkPct, DesertTreasureM35PharaohGuardDefPct}
	treasure := StatScale{DesertTreasureM35TreasureHPPct, DesertTreasureM35TreasureAtkPct, DesertTreasureM35TreasureDefPct}

	minions := map[int]StatScale{}
	for cid := 316; cid <= 320; cid++ {
		minions[cid] = minion
	}
	battles := map[int]BattleRule{
		684: {MapID: 500, QuestID: 1457, CreatureID: 324, Minions: minions},
		685: {MapID: 500, QuestID: 1457, CreatureID: 323, Minions: minions},
		686: {MapID: 501, QuestID: 1459, CreatureID: 326, Minions: minions},
		687: {MapID: 502, QuestID: 1461, CreatureID: 325, Minions: minions},
		688: {MapID: 502, QuestID: 5418, CreatureID: 327, Minions: minions},
		689: {MapID: 504, QuestID: 1463, CreatureID: 321, OtherMinions: guard},
	}
	for npcID, rule := range battles {
		rule.NPCID = npcID
		rule.Boss = mainBoss
		battles[npcID] = rule
	}
	treasureMaps := map[int]int{
		898: 501, 899: 501, 900: 501,
		901: 502, 902: 502, 903: 502, 904: 502, 905: 502,
		906: 503, 907: 503,
		908: 504,
	}
	for npcID, mapID := range treasureMaps {
		battles[npcID] = BattleRule{NPCID: npcID, MapID: mapID, Treasure: true, Boss: treasure}
	}
	return battles
}
