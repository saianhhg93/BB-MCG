// Single configuration source for the Tet 2027 festival event (T1-T6).
// LuckyMoneyBatchDay MUST stay separate from StartAt: shifting StartAt mid-event must never reset lucky money claims.
// OpenEarly (TET_TEST_OPEN=1) moves both to today for play-testing, so lucky money taken in a test never uses up the real one.
package festival

import (
	"time"

	"mcgame-server/pkg/gametime"
)

const (
	TetEnvoyNPCID      = 243
	TetEnvoyMapID      = 9
	TetEnvoyShopID     = 72
	TetSunkenCityMapID = 525

	TetItemMoi    = 1161
	TetItemNam    = 1162
	TetItemVui    = 1163
	TetItemVe     = 1164
	TetItemCandy  = 1288
	TetBag2Words  = 1158
	TetBag3Words  = 1159
	TetBag4Words  = 1160
	TetItemBanner = 731

	TetCounterLuckyMoney   = -1686
	TetCounterWordExchange = -1691
	TetCounterCandySubmit  = -1762

	TetLetterMinLevel = 10
	TetCandyMinLevel  = 25
	TetDropRateDenom  = 10000

	DefaultTetLetterCommonRate     = 300
	DefaultTetLetterRareRate       = 100
	DefaultTetCandyRate            = 5000
	DefaultTetWordExchangeDailyLim = 5
	DefaultTetCandySubmitDailyLim  = 1
	DefaultTetLuckyMoneyLimit      = 1
	DefaultTetCandySubmitCost      = 100
	DefaultTetWord2BagCount        = 1
	DefaultTetWord3BagCount        = 2
	DefaultTetWord4BagCount        = 4

	TetWord2QuestID = 1691
	TetWord3QuestID = 1692
	TetWord4QuestID = 1693
)

var (
	DefaultTetStartAt            = time.Date(2027, 1, 30, 0, 0, 0, 0, gametime.ICT)
	DefaultTetDropEndAt          = time.Date(2027, 2, 21, 0, 0, 0, 0, gametime.ICT)
	DefaultTetExchangeEndAt      = time.Date(2027, 2, 24, 0, 0, 0, 0, gametime.ICT)
	DefaultTetLuckyMoneyBatchDay = time.Date(2027, 1, 30, 0, 0, 0, 0, gametime.ICT)
	TetCandyCreatureIDs          = []int{5, 12, 43, 44, 47, 54, 65, 70}
	TetLuckyMoneyQuestIDs        = []int{1686, 1687, 1688, 1689}
	TetCandyQuestIDs             = []int{1762, 1763, 1764, 1765}
	tetCandyCreatureSet          = map[int]bool{5: true, 12: true, 43: true, 44: true, 47: true, 54: true, 65: true, 70: true}
)

type TetConfig struct {
	StartAt                time.Time
	DropEndAt              time.Time
	ExchangeEndAt          time.Time
	LuckyMoneyBatchDay     time.Time
	LetterCommonRate       int
	LetterRareRate         int
	CandyRate              int
	WordExchangeDailyLimit int
	CandySubmitDailyLimit  int
	LuckyMoneyLimit        int
	CandySubmitCost        int
	Word2BagCount          int
	Word3BagCount          int
	Word4BagCount          int
}

func DefaultTetConfig() TetConfig {
	return TetConfig{
		StartAt:                DefaultTetStartAt,
		DropEndAt:              DefaultTetDropEndAt,
		ExchangeEndAt:          DefaultTetExchangeEndAt,
		LuckyMoneyBatchDay:     DefaultTetLuckyMoneyBatchDay,
		LetterCommonRate:       DefaultTetLetterCommonRate,
		LetterRareRate:         DefaultTetLetterRareRate,
		CandyRate:              DefaultTetCandyRate,
		WordExchangeDailyLimit: DefaultTetWordExchangeDailyLim,
		CandySubmitDailyLimit:  DefaultTetCandySubmitDailyLim,
		LuckyMoneyLimit:        DefaultTetLuckyMoneyLimit,
		CandySubmitCost:        DefaultTetCandySubmitCost,
		Word2BagCount:          DefaultTetWord2BagCount,
		Word3BagCount:          DefaultTetWord3BagCount,
		Word4BagCount:          DefaultTetWord4BagCount,
	}
}

func (c TetConfig) OpenEarly(now time.Time) TetConfig {
	if now.Before(c.StartAt) {
		c.StartAt = gametime.StartOfDay(now)
		c.LuckyMoneyBatchDay = c.StartAt
	}
	return c
}

func (c TetConfig) IsDropAndLuckyMoneyOpen(now time.Time) bool {
	t := gametime.InICT(now)
	return !t.Before(c.StartAt) && t.Before(c.DropEndAt)
}

func (c TetConfig) IsExchangeOpen(now time.Time) bool {
	t := gametime.InICT(now)
	return !t.Before(c.StartAt) && t.Before(c.ExchangeEndAt)
}

func (c TetConfig) IsCandyCreature(creatureID int) bool {
	return tetCandyCreatureSet[creatureID]
}

func (c TetConfig) WordBagCount(wordCount int) int {
	switch wordCount {
	case 2:
		return c.Word2BagCount
	case 3:
		return c.Word3BagCount
	case 4:
		return c.Word4BagCount
	default:
		return 0
	}
}
