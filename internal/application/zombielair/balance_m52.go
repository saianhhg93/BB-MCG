// M52 balance table and all self-chosen numbers (Q3-Q7) for Sào Huyệt Cương Thi.
package zombielair

import (
	"time"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/gamedata/predef"
)

const (
	RunMinutes         = 60
	FloorMinutes       = 10
	RunDuration        = RunMinutes * time.Minute
	FloorDuration      = FloorMinutes * time.Minute
	CoinExchangeExpNum = 3
	CoinExchangeExpDen = 10
)

var FloorWarnMarks = []int{5, 1}

type RewardGrant struct {
	Exp       int64
	MoneyBind int64
	Coins     int
	ItemID    int
	ItemQty   int
}

type FloorFightSpec struct {
	CreatureID int
	Scale      dungeonrun.StatScale
	Followers  []int
}

var floorFights = [MaxFloor + 1]FloorFightSpec{
	1: {CreatureID: 1405, Scale: dungeonrun.StatScale{HP: 2, Atk: 5, Def: 8}},
	2: {CreatureID: 1406, Scale: dungeonrun.StatScale{HP: 2, Atk: 6, Def: 8}},
	3: {CreatureID: 1430, Scale: dungeonrun.StatScale{HP: 3, Atk: 6, Def: 8}},
}

var BossFightSpec = FloorFightSpec{
	CreatureID: 1431,
	Scale:      dungeonrun.StatScale{HP: 4, Atk: 7, Def: 8},
	Followers:  []int{1430, 1430},
}

var ZombiePoints = []dungeonrun.Point{
	{X: 320, Y: 370},
	{X: 520, Y: 420},
	{X: 730, Y: 550},
	{X: 1010, Y: 600},
	{X: 1050, Y: 700},
	{X: 1250, Y: 710},
	{X: 900, Y: 530},
	{X: 420, Y: 395},
	{X: 625, Y: 485},
	{X: 870, Y: 575},
}

var BossPoint = dungeonrun.Point{X: 900, Y: 530}

func FightSpec(floor int, isBoss bool) FloorFightSpec {
	if isBoss {
		return BossFightSpec
	}
	if floor < 1 || floor > MaxFloor {
		return floorFights[1]
	}
	return floorFights[floor]
}

func BasicExp(level int) int64 {
	return predef.BasicGetExp[max(0, min(level, len(predef.BasicGetExp)-1))]
}

func BasicMoney(level int) int64 {
	return predef.BasicGetMoney[max(0, min(level, len(predef.BasicGetMoney)-1))]
}

func CorrectZombieReward(floor, level int, isFifth bool) RewardGrant {
	be := BasicExp(level)
	bm := BasicMoney(level)
	switch floor {
	case 1:
		return RewardGrant{Exp: be, MoneyBind: bm * 4 / 10, Coins: 1}
	case 2:
		return RewardGrant{Exp: be * 3 / 2, MoneyBind: bm * 3 / 4, Coins: 1}
	case 3:
		g := RewardGrant{Exp: be * 3, MoneyBind: bm * 3 / 2, Coins: 1}
		if isFifth {
			g.ItemID = Floor3GiftItemID
			g.ItemQty = 1
		}
		return g
	default:
		return RewardGrant{}
	}
}

func BossReward(level int) RewardGrant {
	return RewardGrant{
		Exp:       BasicExp(level) * 6,
		MoneyBind: BasicMoney(level) * 2,
		ItemID:    BossGiftItemID,
		ItemQty:   1,
	}
}

func CoinExchangeExp(level, qty int) int64 {
	if qty <= 0 {
		return 0
	}
	return BasicExp(level) * CoinExchangeExpNum / CoinExchangeExpDen * int64(qty)
}
