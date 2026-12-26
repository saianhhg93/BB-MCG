// Open-sourced by BaoLT

// Fairy costs and item tables. The level tables live in domain/fairy.
//
//	fairyGrowUp prices are in grow.go.
//	setFairyResList costs 550 gold (FAIRY_MANAGER_PANEL_U[93]). The looks 15 and 16 cost one item instead and 8, 9, 12, 13
//	  and 14 are not for sale (H5 FAIRY_SKIN_ITEM_COST and FAIRY_SKIN_NO_PURCHASE).
//	addFairyExp eats Quả Tinh Linh 3390/3391/3392; the exp of each is stated in its TBL_ITEM_TEMPLATE info.
//	upFairySkill uses item 3583 (1 book lv1->2, 3 books lv2->3); the chain of a skill lives in TBL_SKILL.
//
// SkillItemToTblSkill maps a fairy skill book to the level-1 TBL_SKILL row of its skill (22 books, item type 521). The
// clients read name, icon and level of a learned skill from that row.
package fairy

import domainfairy "mcgame-server/internal/domain/fairy"

const (
	FairyMaxLevel  = domainfairy.MaxLevel
	FairyGrowLevel = domainfairy.MaxGrowLevel

	GrowTypeMoney      = 0
	GrowTypeGold       = 1
	GrowTypeGoldBatch  = 2
	GrowCostMoney      = 100000
	GrowCostGold       = 39
	GrowBatchMultiple  = 20
	SkinUnlockGoldCost = 550

	SetFairyResHide = 1
	SetFairyResShow = 2
)

var SkillItemToTblSkill = map[int]int{
	3577: 5917,
	3578: 5920,
	3579: 5923,
	3580: 5926,
	3581: 5929,
	3582: 5932,
	3986: 6227,
	3987: 6230,
	3995: 6236,
	3996: 6239,
	3997: 6242,
	3998: 6245,
	4000: 6248,
	4001: 6251,
	4002: 6254,
	4003: 6257,
	4004: 6260,
	4005: 6263,
	4006: 6266,
	4007: 6269,
	4008: 6272,
	4009: 6275,
}

var (
	FairyLevelExp = domainfairy.LevelExp
	FairyGrowExp  = domainfairy.GrowExp

	skinItemCost  = map[int]int{15: 6885, 16: 6907}
	skinNotOnSale = map[int]bool{8: true, 9: true, 12: true, 13: true, 14: true}

	FairyExpFruitGain = map[int]int64{
		3390: 225,
		3391: 300,
		3392: 400,
	}
)

func isExpFruit(templateID int) bool {
	_, ok := FairyExpFruitGain[templateID]
	return ok
}

func fruitExpForTemplate(templateID int) int64 {
	return FairyExpFruitGain[templateID]
}
