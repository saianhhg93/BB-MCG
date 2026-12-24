// Open-sourced by BaoLT
// Stone ids are item template ids (GamePredef MW_*_ITEMID of the H5 client); 510..522 are only their item types.

package magicweapon

const (
	ItemKind = 8

	ItemTypeMain = 800
	ItemTypeSub  = 801
)

const (
	SlotPositionMain  = 15
	SlotPositionSub1  = 16
	SlotPositionSub2  = 17
	SlotPositionSub3  = 18
	SlotPositionSub4  = 19
	SlotPositionSub5  = 20
	SlotPositionFirst = SlotPositionMain
	SlotPositionLast  = SlotPositionSub5
)

const (
	StoneRepair     = 2330
	StoneSkill      = 2331
	StoneTrans      = 2356
	StoneProp       = 3228
	StoneStageEight = 4758
	StoneSuccinct   = 3740

	StoneSuccinctGold = 5
	SubMWDisplayColor = 2
)

const (
	UpgradeNumPlayerLevel100 = 16
	StageEightLevel          = 20
	MWResetLevelLimit        = 5
	ResetSpiritualityNeed    = 40000
	ResetStoneNeed           = 5
	ActivateGoldCost         = 20
	UnlockPlayerLevel        = 50
)

var subPackIDs = map[int]bool{
	3849: true, 3850: true, 3851: true, 3852: true, 3853: true, 3854: true, 3855: true, 3856: true, 3857: true, 3858: true,
	4905: true, 4906: true, 4907: true,
}

func IsSubPack(templateID int) bool { return subPackIDs[templateID] }

func IsMainPosition(pos int) bool {
	return pos == SlotPositionMain
}

func IsSubPosition(pos int) bool {
	return pos >= SlotPositionSub1 && pos <= SlotPositionSub5
}

func IsAnyMWPosition(pos int) bool {
	return pos >= SlotPositionFirst && pos <= SlotPositionLast
}

func IsMainItemType(t int) bool {
	return t == ItemTypeMain
}

func IsSubItemType(t int) bool {
	return t == ItemTypeSub
}
