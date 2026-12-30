// M53 balance constants and reward calculation tables for Angel Blessing (Thiên Sứ Hạ Phàm, quest type 12).
package angel

import (
	"math"
	"time"

	"mcgame-server/internal/gamedata/predef"
)

const (
	EncounterRatePct    = 2
	EncounterRateDenom  = 100
	MinLevel            = 20
	MaxRewardLevel      = 160
	DailyLimit          = 3
	DailyCounterKey     = -9000
	OfferTTL            = 10 * time.Minute
	EvaNPCID            = 104
	EvaNPCName          = "Thiên Sứ Eva"
	SubTypeNormal       = "12-1"
	SubTypeMedium       = "12-2"
	SubTypeHigh         = "12-3"
	TierWeightNormal    = 70
	TierWeightMedium    = 22
	TierWeightHigh      = 8
	TierWeightDenom     = 100
	RewardItemDiamond   = 16
	RewardItemSealShard = 4673
)

type RewardItem struct {
	TemplateID int
	Count      int
}

type Reward struct {
	Exp       int64
	MoneyBind int64
	Items     []RewardItem
}

func IsAngelSubType(subType string) bool {
	return subType == SubTypeNormal || subType == SubTypeMedium || subType == SubTypeHigh
}

func CalcReward(subType string, level int) (Reward, bool) {
	if level < 1 {
		level = 1
	} else if level > MaxRewardLevel {
		level = MaxRewardLevel
	}
	baseExp := float64(predef.BasicGetExp[level])
	baseMoney := float64(predef.BasicGetMoney[level])

	switch subType {
	case SubTypeNormal:
		return Reward{
			Exp:       int64(math.Round(baseExp * 1.5)),
			MoneyBind: int64(math.Round(baseMoney * 0.5)),
		}, true
	case SubTypeMedium:
		return Reward{
			Exp:       int64(math.Round(baseExp * 3.0)),
			MoneyBind: int64(math.Round(baseMoney * 1.0)),
			Items: []RewardItem{
				{TemplateID: RewardItemDiamond, Count: 3},
			},
		}, true
	case SubTypeHigh:
		return Reward{
			Exp:       int64(math.Round(baseExp * 6.0)),
			MoneyBind: int64(math.Round(baseMoney * 2.0)),
			Items: []RewardItem{
				{TemplateID: RewardItemDiamond, Count: 5},
				{TemplateID: RewardItemSealShard, Count: 2},
			},
		}, true
	default:
		return Reward{}, false
	}
}
