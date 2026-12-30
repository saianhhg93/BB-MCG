// Nuôi dưỡng (fairyGrowUp). Prices and crits are the ones both clients print on the buttons and in the confirmation
// (FAIRY_MANAGER_PANEL_U 50, 51, 52, 56 and 78):
//
//	type 0  100000 silver, may roll a small crit;
//	type 1  39 gold, may roll a small or a big crit;
//	type 2  780 gold for 20 cultivations at 39 gold, paid only for the cultivations that ran.
//
// The clients test 50000 silver or 5 gold before they send the call; those are only a first filter, the server answers
// "rmb" when the printed price cannot be paid. A small crit gives ten times the growth points and a big crit one grow
// level. No client table holds the points of a plain cultivation or the crit chances, so those are server numbers: a
// plain one gives a twentieth of the current grow level, which keeps a small crit (half a level) below a big one.
//
// The answer is {f, exp: points gained, cri: best crit of the call, gnum: cultivations left today}.
package fairy

import (
	"context"

	domainfairy "mcgame-server/internal/domain/fairy"
)

const (
	growPointShare   = 20
	smallCritTimes   = 10
	bigCritChance    = 5
	smallCritChance  = 15
	critNone         = 0
	critSmall        = 1
	critBig          = 2
	growCodeNoMoney  = "rmb"
	growCodeMaxLevel = "lv"
	growCodeNoTries  = "out"
)

type GrowResult struct {
	F          bool
	Exp        int64
	Cri        int
	Gnum       int
	Code       string
	Fairy      *Fairy
	SpentKey   string
	Spent      int64
	SpentLeft  int64
	Iterations int
}

func (s *Service) GrowUp(ctx context.Context, charID, fairyID int64, growType int) (*GrowResult, error) {
	if growType != GrowTypeMoney && growType != GrowTypeGold && growType != GrowTypeGoldBatch {
		return &GrowResult{Code: growCodeNoTries}, ErrInvalidGrowType
	}
	defer s.lock(charID)()
	state, err := s.loadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	f, ok := state.fairy(fairyID)
	if !ok {
		return &GrowResult{Code: growCodeNoTries}, ErrFairyMissing
	}
	s.refreshDaily(f)
	if domainfairy.GrowLevel(f.Gexp) >= FairyGrowLevel {
		return &GrowResult{Code: growCodeMaxLevel}, ErrMaxGrowLevel
	}
	if f.Gnum <= 0 {
		return &GrowResult{Code: growCodeNoTries}, ErrNoCultivations
	}
	char, err := s.loadChar(ctx, charID)
	if err != nil {
		return nil, err
	}

	planned, price, purse, key, short := 1, int64(GrowCostGold), char.Gold, "gold", ErrInsufficientGold
	switch growType {
	case GrowTypeMoney:
		price, purse, key, short = GrowCostMoney, char.Money, "money", ErrInsufficientMoney
	case GrowTypeGoldBatch:
		planned = min(GrowBatchMultiple, f.Gnum)
	}
	if purse < price*int64(planned) {
		return &GrowResult{Code: growCodeNoMoney}, short
	}

	result := &GrowResult{F: true, Fairy: f, SpentKey: key}
	bigCrit, smallCrit := s.critRates()
	for result.Iterations < planned && domainfairy.GrowLevel(f.Gexp) < FairyGrowLevel {
		crit := rollCrit(s.roll(100), growType != GrowTypeMoney, bigCrit, smallCrit)
		before := f.Gexp
		f.Gexp = domainfairy.NormalizeGrowExp(before + growGain(before, crit))
		f.Gnum--
		result.Exp += f.Gexp - before
		result.Cri = max(result.Cri, crit)
		result.Iterations++
	}
	result.Gnum = f.Gnum
	result.Spent = price * int64(result.Iterations)
	result.SpentLeft = purse - result.Spent
	if key == "money" {
		char.Money = result.SpentLeft
	} else {
		char.Gold = result.SpentLeft
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}
	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return result, nil
}

func growGain(gexp int64, crit int) int64 {
	level := min(max(domainfairy.GrowLevel(gexp), 1), len(FairyGrowExp)-1)
	span := FairyGrowExp[level] - FairyGrowExp[level-1]
	switch crit {
	case critBig:
		return span
	case critSmall:
		return span / growPointShare * smallCritTimes
	default:
		return span / growPointShare
	}
}

func (s *Service) SetCritRates(rates func() (big, small int)) {
	s.crit = rates
}

func (s *Service) critRates() (big, small int) {
	if s.crit == nil {
		return bigCritChance, smallCritChance
	}
	return s.crit()
}

func rollCrit(roll int, paidWithGold bool, big, small int) int {
	if paidWithGold {
		if roll < big {
			return critBig
		}
		roll -= big
	}
	if roll < small {
		return critSmall
	}
	return critNone
}
