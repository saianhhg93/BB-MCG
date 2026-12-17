// Unit tests for Maze progression: pre-data, refresh, enter, cells, shop, lottery, and drops.
package maze

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mazeCharRepo struct {
	c *domainchar.Character
}

func (r *mazeCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) { return r.c, nil }
func (r *mazeCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}
func (r *mazeCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error { return nil }

type mazeFeatRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *mazeFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *mazeFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error { return nil }
func (r *mazeFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *mazeFeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.states[st.FeatureKey] = st
	return nil
}
func (r *mazeFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *mazeFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *mazeFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *mazeFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type mazeItemGranter struct {
	items map[int]int
}

func (g *mazeItemGranter) GrantItem(_ context.Context, _ int64, tid, qty int) error {
	g.items[tid] += qty
	return nil
}

func TestMazeFlow(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "MazeRunner", 1, 0)
	c.ID, c.Level, c.Gold = 12, 125, 100
	feat := &mazeFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	items := &mazeItemGranter{items: map[int]int{}}
	svc := NewService(feat, &mazeCharRepo{c: c}, nil, items, zap.NewNop())
	svc.rngFn = func(int) int { return 0 }
	ctx := context.Background()

	_, refRes := svc.Refresh(ctx, 12)
	if refRes["preData"].(map[string]interface{})["level"] != 2 {
		t.Fatalf("expected refresh to level 2, got %#v", refRes)
	}
	if !svc.Enter(ctx, 12) {
		t.Fatalf("expected level 125 Enter=true")
	}
	mazeData, _ := svc.GetMazeData(ctx, 12)
	if mazeData["actNum"] != MazeDefaultAct {
		t.Fatalf("expected actNum=%d, got %#v", MazeDefaultAct, mazeData)
	}
	if _, _, ok := svc.BuyRecover(ctx, 12); !ok || c.Gold != 95 {
		t.Fatalf("BuyRecover failed: gold=%d", c.Gold)
	}
	if _, resIdx := svc.BuyShopItem(ctx, 12, 1, 1); resIdx != 1 || c.Gold != 85 || items.items[4724] != 1 {
		t.Fatalf("BuyShopItem failed: resIdx=%d gold=%d items=%#v", resIdx, c.Gold, items.items)
	}
	if wire, _, _ := svc.ConfirmStep(ctx, 12); wire["currentIndex"] != 1 {
		t.Fatalf("ConfirmStep failed: %#v", wire)
	}
	if _, dropNum, okDrop := svc.DropLotterySeat(ctx, 12, 2); !okDrop || dropNum != 1 || c.Gold != 80 {
		t.Fatalf("DropLotterySeat failed: ok=%v dropNum=%d gold=%d", okDrop, dropNum, c.Gold)
	}
	if idx := svc.LotteryDraw(ctx, 12); idx < 1 || idx > 5 || idx == 2 {
		t.Fatalf("LotteryDraw returned invalid/dropped index %d", idx)
	}
	if idx2 := svc.LotteryDraw(ctx, 12); idx2 != 0 {
		t.Fatalf("repeat LotteryDraw without ConfirmStep should return 0, got %d", idx2)
	}
}
