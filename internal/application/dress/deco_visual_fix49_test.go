// FIX_49 regression tests of showLvl, which picks a look of a Hồn Khí and is not the hole level, and of the state other
// players and the battle get.
package dress

import (
	"context"
	"fmt"
	"math/rand"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type fix49FeatureRepo map[string]*domainfeature.CharacterFeatureState

func (r fix49FeatureRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	out := []*domainfeature.CharacterFeatureState{nil}
	for _, state := range r {
		out = append(out, state)
	}
	return out, nil
}

func (r fix49FeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r[st.FeatureKey] = st
	return nil
}

func fix49Deco(t *testing.T, positions map[string]interface{}) *DecoHoleService {
	t.Helper()
	holes := map[int]*models.DecoHoleTemplate{}
	for level := 0; level <= 50; level++ {
		holes[level+1] = &models.DecoHoleTemplate{ID: int64(level + 1), Level: float64(level), NextID: float64(level + 2), CostNum: 1}
	}
	holes[51].NextID = 0
	repo := fix49FeatureRepo{
		domainfeature.FeatureDecoHole: {FeatureKey: domainfeature.FeatureDecoHole, State: map[string]interface{}{"positions": positions}},
		domainfeature.FeaturePRS:      {FeatureKey: domainfeature.FeaturePRS, State: map[string]interface{}{"useId": float64(8001)}},
	}
	svc := NewDecoHoleService(repo, &stubDecoHoleCharRepo{char: &domainchar.Character{ID: 1, DecoSilver: 1000}}, &stubDecoHoleGameData{templates: holes}, zap.NewNop())
	svc.rng = rand.New(rand.NewSource(1))
	return svc
}

func TestFix49_SavedHoleLevelIsRepairedToALook(t *testing.T) {
	positions, want := map[string]interface{}{}, map[string]string{"1": "1", "2": "1", "3": "2", "4": "3"}
	for pos, level := range map[string]int{"1": 0, "2": 17, "3": 35, "4": 50} {
		positions[pos] = map[string]interface{}{"did": 9, "isShow": 1, "hid": level + 1, "showLvl": level}
	}
	deco, form := fix49Deco(t, positions).VisualState(context.Background(), 1)
	if form != 8001 || len(deco) != 4 {
		t.Fatalf("form %d, slots %d", form, len(deco))
	}
	for pos, look := range want {
		row := deco[pos].(map[string]interface{})
		if row["showLvl"] != look || row["did"] != "9" || row["isShow"] != "1" || row["position"] != pos {
			t.Errorf("slot %s = %v, want look %s", pos, row, look)
		}
	}
}

func TestFix49_EnhancingKeepsTheEffectVisible(t *testing.T) {
	svc := fix49Deco(t, map[string]interface{}{"1": map[string]interface{}{"did": 9, "isShow": 1, "hid": 1, "showLvl": 1}})
	for level := 1; level <= 50; level++ {
		res, err := svc.AddDecoHoleLevel(context.Background(), 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		if got := res.State.Positions[1].ShowLvl; got != decoLooksOpen(level) {
			t.Fatalf("hole level %d shows look %d", level, got)
		}
	}
}

func TestFix49_EnhancingKeepsTheChosenLook(t *testing.T) {
	for _, tc := range []struct{ chosen, from, to, want int }{{1, 31, 32, 1}, {2, 31, 32, 2}, {1, 29, 30, 2}, {2, 40, 50, 3}, {0, 0, 1, 1}, {17, 17, 18, 1}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			if got := showLvlAfterUpgrade(tc.chosen, tc.from, tc.to); got != tc.want {
				t.Fatalf("look %d, want %d", got, tc.want)
			}
		})
	}
}

func TestFix49_FirstActivatedDecoIsWornAndShown(t *testing.T) {
	res, err := fix49Deco(t, map[string]interface{}{}).ActiveDecoShow(context.Background(), 1, 9, 2)
	if err != nil {
		t.Fatal(err)
	}
	if hole := res.State.Positions[2]; hole.Did != 9 || !hole.Visible() {
		t.Fatalf("slot 2 = %+v", hole)
	}
}
