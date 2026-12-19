// FIX_33 Bug 4 tests verifying Mystery Treasure recipe learning, duplicate guard, and skill point level-up.
package mysterytreasure

import (
	"context"
	"errors"
	"testing"

	"mcgame-server/internal/gamedata/models"
)

type stubMysGameData struct {
	recipes map[int]*models.MystreRecipeTemplate
}

func (g *stubMysGameData) MysGetRecipe(id int) *models.MystreRecipeTemplate {
	return g.recipes[id]
}
func (g *stubMysGameData) MysListMystreByKindLevel(_, _ int) []*models.MystreTemplate {
	return nil
}

func TestFIX33_LearnRecipeAndSkillPoints(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	svc := NewService(repo, nil)
	svc.SetGameData(&stubMysGameData{
		recipes: map[int]*models.MystreRecipeTemplate{
			1: {ID: 1, Level: 1},
		},
	})

	st, err := svc.LearnRecipe(ctx, 10, 1)
	if err != nil || st.LearnedRec["1"] != 1 {
		t.Fatalf("LearnRecipe failed: st=%+v err=%v", st, err)
	}
	if _, err := svc.LearnRecipe(ctx, 10, 1); !errors.Is(err, ErrRecipeAlreadyLearned) {
		t.Fatalf("expected ErrRecipeAlreadyLearned, got %v", err)
	}

	advanceSkillPoints(st, 105)
	if st.SkilLvl != 2 || st.SkiPt != 5 {
		t.Fatalf("expected SkilLvl=2 SkiPt=5 after +105, got lv=%d pt=%d", st.SkilLvl, st.SkiPt)
	}
}
