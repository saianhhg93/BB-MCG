// Mê Huyễn Động declaration: Vong Hồn opens floor 4, both Chiến Tướng reveal Cự Ma Mê Huyễn, and it reveals the exit.
package dungeonrun

import "time"

const (
	MeHuyenKey      = "me_huyen_dong"
	StageKeyMeHuyen = "dungeon_me_huyen_dong"

	MeHuyenSoulFlowerItemID = 3020
	MeHuyenSoulFlowerNeeded = 20
	MeHuyenFinalNPCID       = 1624

	MeHuyenRewardRounds   = 10
	MeHuyenRareBoxItem    = 5121
	MeHuyenRareBoxRate    = 0.5
	MeHuyenGuaranteedItem = 4673
)

var (
	MeHuyenSoulScale      = StatScale{HP: 7, Atk: 10, Def: 10}
	MeHuyenSoulMinions    = map[int]StatScale{1009: {HP: 1, Atk: 4, Def: 5}}
	MeHuyenGeneralScale   = StatScale{HP: 2, Atk: 5, Def: 6}
	MeHuyenGeneralMinions = map[int]StatScale{1007: {HP: 10, Atk: 10, Def: 12}}
	MeHuyenFinalScale     = StatScale{HP: 3, Atk: 4, Def: 6}
	MeHuyenFinalMinions   = map[int]StatScale{1007: {HP: 10, Atk: 12, Def: 12}}
)

func meHuyenGeneral(npcID int) BattleRule {
	return BattleRule{
		NPCID: npcID, MapID: 2004, QuestID: 5242, CreatureID: 1008,
		RefightItem: MeHuyenSoulFlowerItemID, RefightQty: MeHuyenSoulFlowerNeeded,
		Boss: MeHuyenGeneralScale, Minions: MeHuyenGeneralMinions,
	}
}

func init() {
	RegisterSpec(DungeonSpec{
		Key: MeHuyenKey, Name: "Mê Huyễn Động", StageKey: StageKeyMeHuyen,
		Maps: []int{2003, 2004}, EntryMap: 2003, ExitMap: 33,
		MinLevel: 50, TicketID: 3018, TicketName: "Hoa Mê Ảo",
		MinPlayers: 1, Duration: 180 * time.Minute,
		QuestIDs: []int{5240, 5241, 5242, 5243},
		Gates: map[int]GateRule{
			1620: {GateID: 1620, MapID: 2003, ToMap: 2004, Needs: []int{1619}, Hint: "Hãy đánh bại Vong Hồn Lởn Vởn trước."},
		},
		Battles: map[int]BattleRule{
			1619: {
				NPCID: 1619, MapID: 2003, QuestID: 5241, CreatureID: 1005,
				Boss: MeHuyenSoulScale, Minions: MeHuyenSoulMinions,
			},
			1621: meHuyenGeneral(1621),
			1622: meHuyenGeneral(1622),
			MeHuyenFinalNPCID: {
				NPCID: MeHuyenFinalNPCID, MapID: 2004, QuestID: 5243, CreatureID: 1006, Needs: []int{1621, 1622},
				Boss: MeHuyenFinalScale, Minions: MeHuyenFinalMinions,
			},
		},
		HiddenUntil: map[int]RevealRule{
			1620:              {MapID: 2003, Needs: []int{1619}},
			MeHuyenFinalNPCID: {MapID: 2004, Needs: []int{1621, 1622}},
			1626:              {MapID: 2004, Needs: []int{MeHuyenFinalNPCID}},
		},
		Final: &FinalReward{
			BossNPCID: MeHuyenFinalNPCID, Rounds: MeHuyenRewardRounds, Percent: 100, OncePerDay: true,
			Drops: []RewardDrop{
				{TemplateID: MeHuyenGuaranteedItem, Qty: 1, IsBound: true, Rate: 1},
				{TemplateID: MeHuyenRareBoxItem, Qty: 1, Rate: MeHuyenRareBoxRate, RareBox: true},
			},
		},
	})
}
