// FIX_39 unit tests for Mystery Treasure recipe learning across start, middle, and end of 1..66.
package mysterytreasure

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestFix39_LearnMultipleMysteryRecipes_AndRejectDuplicate(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	records := make([]json.RawMessage, 0, 66)
	for id := 1; id <= 66; id++ {
		b, _ := json.Marshal(map[string]interface{}{
			"id":           id,
			"name":         "Recipe",
			"need_ski_lvl": 1,
			"need_ski_pt":  0,
			"get_ski_pt":   10,
			"produce_id":   id,
		})
		records = append(records, b)
	}
	if err := mgr.GetCache().LoadTable(models.TableMystreRecipe, records); err != nil {
		t.Fatalf("LoadTable(TableMystreRecipe) failed: %v", err)
	}

	repo := newFakeRepo()
	svc := NewService(repo, zap.NewNop())
	svc.SetGameData(mgr)
	ctx := context.Background()

	targets := []int{1, 6, 33, 50, 66}
	for _, recipeID := range targets {
		st, err := svc.LearnRecipe(ctx, 888, recipeID)
		if err != nil {
			t.Fatalf("LearnRecipe(%d) failed: %v", recipeID, err)
		}
		if len(st.LearnedRec) == 0 {
			t.Fatalf("LearnedRec empty after LearnRecipe(%d)", recipeID)
		}
	}

	if _, err := svc.LearnRecipe(ctx, 888, 33); !errors.Is(err, ErrRecipeAlreadyLearned) {
		t.Fatalf("duplicate LearnRecipe(33) = %v, want ErrRecipeAlreadyLearned", err)
	}

	reloaded, err := svc.Load(ctx, 888)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if len(reloaded.LearnedRec) != len(targets) {
		t.Fatalf("reloaded LearnedRec len = %d, want %d", len(reloaded.LearnedRec), len(targets))
	}
}
