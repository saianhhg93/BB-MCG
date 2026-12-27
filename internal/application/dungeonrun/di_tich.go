// Thám Hiểm Di Tích declaration: elementals and steles, one guard per gate, money chests, and the two fire bosses.
package dungeonrun

import "time"

const (
	DiTichKey      = "tham_hiem_di_tich"
	StageKeyDiTich = "dungeon_tham_hiem_di_tich"

	DiTichGuardWins      = 2
	DiTichPatrolNPCID    = 2511
	DiTichPatrolChance   = 0.3
	DiTichFireChiefNPCID = 2508
	DiTichFinalNPCID     = 2509

	DiTichRewardRounds      = 10
	DiTichGuaranteedItem    = 4673
	DiTichGuaranteedItemQty = 2
)

var (
	DiTichElementalScale   = StatScale{HP: 7, Atk: 10, Def: 12}
	DiTichGuardScale       = StatScale{HP: 100, Atk: 100, Def: 100}
	DiTichGuardMinions     = map[int]StatScale{2208: {HP: 60, Atk: 80, Def: 80}}
	DiTichPatrolScale      = StatScale{HP: 5, Atk: 9, Def: 10}
	DiTichFireChiefScale   = StatScale{HP: 4, Atk: 8, Def: 8}
	DiTichFireChiefMinions = map[int]StatScale{2208: {HP: 60, Atk: 60, Def: 50}}
	DiTichFinalScale       = StatScale{HP: 2, Atk: 4, Def: 5}
	DiTichFinalMinions     = map[int]StatScale{2212: {HP: 60, Atk: 60, Def: 50}}

	diTichSteles = []int{2476, 2477, 2478, 2479, 2480}
)

func diTichGates() map[int]GateRule {
	gates := map[int]GateRule{
		2487: {MapID: 582, ToMap: 583, Needs: diTichSteles, Hint: "Hãy khảm đủ năm bia đá trước."},
	}
	for i, npcID := range []int{2492, 2493, 2496, 2499, 2507} {
		gates[npcID] = GateRule{MapID: 583 + i, ToMap: 584 + i, Needs: []int{2501 + i}, Hint: "Cần đánh bại Vệ Sĩ của tầng này 2 lần để mở cổng."}
	}
	for npcID, rule := range gates {
		rule.GateID = npcID
		gates[npcID] = rule
	}
	return gates
}

func diTichBattles() map[int]BattleRule {
	battles := map[int]BattleRule{
		DiTichPatrolNPCID: {
			NPCID: DiTichPatrolNPCID, MapID: 584, CreatureID: 2214, MoneyChance: DiTichPatrolChance,
			HideWhenDone: true, Boss: DiTichPatrolScale,
		},
		DiTichFireChiefNPCID: {
			NPCID: DiTichFireChiefNPCID, MapID: 588, CreatureID: 2203,
			HideWhenDone: true, Boss: DiTichFireChiefScale, Minions: DiTichFireChiefMinions,
		},
		DiTichFinalNPCID: {
			NPCID: DiTichFinalNPCID, MapID: 588, CreatureID: 2209,
			HideWhenDone: true, Boss: DiTichFinalScale, Minions: DiTichFinalMinions,
		},
	}
	for i := 0; i < 5; i++ {
		elemental, guard := 2481+i, 2501+i
		battles[elemental] = BattleRule{
			NPCID: elemental, MapID: 582, CreatureID: 2213, GrantItemID: 6099 + i,
			HideWhenDone: true, Boss: DiTichElementalScale,
		}
		battles[guard] = BattleRule{
			NPCID: guard, MapID: 583 + i, CreatureID: 2197 + i, RequiredWins: DiTichGuardWins,
			HideWhenDone: true, Boss: DiTichGuardScale, Minions: DiTichGuardMinions,
		}
	}
	return battles
}

func diTichActions() map[int]ActionRule {
	actions := map[int]ActionRule{
		2510: {Kind: ActionMoneyChest, MapID: 588, Needs: []int{DiTichFireChiefNPCID, DiTichFinalNPCID}},
	}
	for i, npcID := range diTichSteles {
		actions[npcID] = ActionRule{
			Kind: ActionStele, MapID: 582, ItemID: 6099 + i, Group: diTichSteles,
			Done: "Năm bia đá đã phát sáng, lối vào Di Chỉ 2 đã mở!",
		}
	}
	for npcID, mapID := range map[int]int{2488: 583, 2491: 584, 2489: 585, 2497: 585, 2490: 586, 2506: 587} {
		actions[npcID] = ActionRule{Kind: ActionMoneyChest, MapID: mapID}
	}
	return actions
}

func init() {
	RegisterSpec(DungeonSpec{
		Key: DiTichKey, Name: "Thám Hiểm Di Tích", StageKey: StageKeyDiTich,
		Maps: []int{582, 583, 584, 585, 586, 587, 588}, EntryMap: 582, ExitMap: 42,
		MinLevel: 50, TicketID: 6104, TicketName: "Bản Đồ Di Tích",
		MinPlayers: 1, Duration: 180 * time.Minute,
		Gates:   diTichGates(),
		Battles: diTichBattles(),
		Actions: diTichActions(),
		HiddenUntil: map[int]RevealRule{
			2487: {MapID: 582, Needs: diTichSteles},
			2512: {MapID: 588, Needs: []int{DiTichFireChiefNPCID, DiTichFinalNPCID}},
		},
		Final: &FinalReward{
			BossNPCID: DiTichFinalNPCID, Rounds: DiTichRewardRounds, Percent: 100, OncePerDay: true,
			Drops: []RewardDrop{{TemplateID: DiTichGuaranteedItem, Qty: DiTichGuaranteedItemQty, IsBound: true, Rate: 1}},
		},
	})
}
