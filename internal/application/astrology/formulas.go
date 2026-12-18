// Open-sourced by BaoLT

// Formula evaluation for the astrology panel.
// staticFormulas[i] is the set of star sids that must all be collected
// to trigger formula-i. staticAwardIDs[i] is the npPnt award for formula i.
// Each formula fires at most once per cycle (tracked via FormulasClaimed).
package astrology

import (
	"context"
	"errors"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
)

type LookFormulaResult struct {
	ID       int
	Formula  []int
	GoldLeft int64
}

var staticFormulas = [][]int{
	nil,
	{3, 4},
	{10, 5, 2},
	{1, 6, 9},
	{2, 7, 11, 12},
	{3, 5, 8, 10},
}

func (s *Service) LookFormula(ctx context.Context, charID int64, fid int) (*LookFormulaResult, error) {
	if fid <= 0 || fid >= len(staticFormulas) {
		return nil, errors.New("invalid formula id")
	}
	cost := int64(380)
	if fid <= 1 {
		cost = 180
	} else if fid <= 3 {
		cost = 280
	}
	var goldLeft int64
	if s.charRepo != nil {
		char, err := s.charRepo.FindByID(ctx, charID)
		if err != nil || char == nil {
			return nil, errors.New("character not found")
		}
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
			return nil, err
		}
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, err
		}
		goldLeft = char.Gold
	}
	return &LookFormulaResult{
		ID:       fid,
		Formula:  staticFormulas[fid],
		GoldLeft: goldLeft,
	}, nil
}

var staticAwardIDs = []int{0, 90, 140, 140, 195, 195}

func evaluateFormulas(collected []int, claimed []int) *FormulaAward {
	claimedSet := make(map[int]bool, len(claimed))
	for _, cid := range claimed {
		claimedSet[cid] = true
	}
	collectedSet := make(map[int]bool, len(collected))
	for _, s := range collected {
		collectedSet[s] = true
	}
	for i, formula := range staticFormulas {
		if len(formula) == 0 {
			continue
		}
		if i >= len(staticAwardIDs) {
			continue
		}
		aid := staticAwardIDs[i]
		if aid <= 0 {
			continue
		}
		if claimedSet[i] {
			continue
		}
		allMatch := true
		for _, required := range formula {
			if !collectedSet[required] {
				allMatch = false
				break
			}
		}
		if allMatch {
			fidStr := strconv.Itoa(i)
			return &FormulaAward{
				Aid:     aid,
				Fid:     fidStr,
				Formula: formula,
				Mult:    1,
				Stars:   formula,
			}
		}
	}
	return nil
}
