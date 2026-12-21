// Mystery Treasure recipe learning (scrolls 5042..5107 -> recipeID 1..66) and skill point progression.
package mysterytreasure

import (
	"context"
	"errors"
	"strconv"
)

var (
	ErrRecipeAlreadyLearned = errors.New("mysterytreasure: recipe already learned")
)

var mysTreNeedSkiPt = map[int]int{
	1: 100,
	2: 250,
	3: 700,
	4: 1000,
	5: 2000,
}

func (s *Service) LearnRecipe(ctx context.Context, charID int64, recipeID int) (*MysteryTreasureState, error) {
	if s.gameData == nil {
		return nil, ErrGameData
	}
	if recipeID <= 0 || s.gameData.MysGetRecipe(recipeID) == nil {
		return nil, ErrNoRecipe
	}
	st, err := s.Load(ctx, charID)
	if err != nil {
		return nil, err
	}
	if st.LearnedRec == nil {
		st.LearnedRec = make(map[string]int)
	}
	key := strconv.Itoa(recipeID)
	if _, exists := st.LearnedRec[key]; exists {
		return st, ErrRecipeAlreadyLearned
	}
	st.LearnedRec[key] = recipeID
	if err := s.Save(ctx, charID, st); err != nil {
		delete(st.LearnedRec, key)
		return nil, err
	}
	return st, nil
}

func (s *Service) UnlearnRecipe(ctx context.Context, charID int64, recipeID int) error {
	st, err := s.Load(ctx, charID)
	if err != nil {
		return err
	}
	delete(st.LearnedRec, strconv.Itoa(recipeID))
	return s.Save(ctx, charID, st)
}

func advanceSkillPoints(st *MysteryTreasureState, gain int) {
	if st == nil || gain <= 0 {
		return
	}
	if st.SkilLvl < 1 {
		st.SkilLvl = 1
	}
	st.SkiPt += gain
	for st.SkilLvl < 6 {
		need, ok := mysTreNeedSkiPt[st.SkilLvl]
		if !ok || st.SkiPt < need {
			break
		}
		st.SkiPt -= need
		st.SkilLvl++
	}
}
