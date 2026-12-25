// FIX_39 unit tests for DecoHole consecutive upgrades (>= 5 times) and 10x batch upgrade persistence.
package dress

import (
	"context"
	"math/rand"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type fix39DecoFeatureRepo struct {
	rows map[int64]*domainfeature.CharacterFeatureState
}

func (r *fix39DecoFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	if st, ok := r.rows[charID]; ok {
		return []*domainfeature.CharacterFeatureState{st}, nil
	}
	return nil, nil
}

func (r *fix39DecoFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.rows[st.CharacterID] = st
	return nil
}

type fix39DecoCharRepo struct {
	char *domainchar.Character
}

func (r *fix39DecoCharRepo) FindByID(_ context.Context, _ int64) (*domainchar.Character, error) {
	return r.char, nil
}

func (r *fix39DecoCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.char = c
	return nil
}

type fix39DecoGameData struct {
	holes map[int]*models.DecoHoleTemplate
}

func (g *fix39DecoGameData) GetDecoHole(id int) *models.DecoHoleTemplate {
	return g.holes[id]
}

func TestFix39_DecoHole_ConsecutiveFiveUpgradesAndTenTimes(t *testing.T) {
	holes := map[int]*models.DecoHoleTemplate{
		1: {ID: 1, Position: 1, Level: 0, NextID: 5, CostNum: 100, Rate: 100},
	}
	for lv := 1; lv <= 20; lv++ {
		id := 4 + lv
		next := id + 1
		if lv == 20 {
			next = 0
		}
		holes[id] = &models.DecoHoleTemplate{
			ID:       int64(id),
			Position: 1,
			Level:    float64(lv),
			NextID:   float64(next),
			CostNum:  100,
			Rate:     100,
		}
	}

	featureRepo := &fix39DecoFeatureRepo{rows: map[int64]*domainfeature.CharacterFeatureState{}}
	charRepo := &fix39DecoCharRepo{char: &domainchar.Character{ID: 901, DecoSilver: 100000}}
	svc := NewDecoHoleService(featureRepo, charRepo, &fix39DecoGameData{holes: holes}, zap.NewNop())
	svc.rng = rand.New(rand.NewSource(1))
	ctx := context.Background()

	for step := 1; step <= 6; step++ {
		res, err := svc.AddDecoHoleLevel(ctx, 901, 1)
		if err != nil {
			t.Fatalf("step %d AddDecoHoleLevel failed: %v", step, err)
		}
		wantHid := int64(4 + step)
		if res.State.Positions[1].Hid != wantHid {
			t.Fatalf("step %d hid = %d, want %d", step, res.State.Positions[1].Hid, wantHid)
		}
	}

	batchRes, err := svc.AddDecoHoleLevelTenTimes(ctx, 901, 1)
	if err != nil {
		t.Fatalf("AddDecoHoleLevelTenTimes failed: %v", err)
	}
	if batchRes.State.Positions[1].Hid != 20 {
		t.Fatalf("after 10x batch hid = %d, want 20", batchRes.State.Positions[1].Hid)
	}

	reloaded, err := svc.GetDecoHoleState(ctx, 901)
	if err != nil || reloaded.Positions[1].Hid != 20 {
		t.Fatalf("reloaded hid = %v (err=%v), want 20", reloaded.Positions[1].Hid, err)
	}
}
