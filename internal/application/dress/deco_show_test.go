// Unit tests for Deco Show activation, strict JSON ActiveFlag normalization, 10x upgrade, and showLvl clamping.
package dress

import (
	"context"
	"encoding/json"
	"math/rand"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type decoShowMemoryFeatureRepo struct {
	saved *domainfeature.CharacterFeatureState
}

func (r *decoShowMemoryFeatureRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	if r.saved == nil {
		return nil, nil
	}
	return []*domainfeature.CharacterFeatureState{r.saved}, nil
}

func (r *decoShowMemoryFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.saved = st
	return nil
}

func loadDecoShowTestGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	cache := mgr.GetCache()
	load := func(table string, rows ...string) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raw = append(raw, json.RawMessage(r))
		}
		if err := cache.LoadTable(table, raw); err != nil {
			t.Fatalf("LoadTable(%s): %v", table, err)
		}
	}
	load("TBL_DECO_HOLE",
		`{"id":1,"cost_num":10,"cost_sil":10,"rate":100,"next_id":2,"level":10}`,
		`{"id":2,"cost_num":10,"cost_sil":10,"rate":100,"next_id":3,"level":30}`,
		`{"id":3,"cost_num":10,"cost_sil":10,"rate":100,"next_id":3,"level":50}`,
	)
	load("TBL_DECO_SHOW",
		`{"id":101,"name":"Wings","position":1,"active_gold":50}`,
	)
	return mgr
}

func TestNormalizeActiveFlag_StrictJSON(t *testing.T) {
	for _, raw := range []string{"", "{r:{},s:{}}", "invalid"} {
		normalized := normalizeActiveFlag(raw)
		var decoded struct {
			R []int          `json:"r"`
			S map[string]int `json:"s"`
		}
		if err := json.Unmarshal([]byte(normalized), &decoded); err != nil {
			t.Fatalf("normalizeActiveFlag(%q) -> invalid JSON %q: %v", raw, normalized, err)
		}
		if len(decoded.R) != 16 || decoded.S == nil {
			t.Fatalf("unexpected decoded structure: %+v", decoded)
		}
	}
}

func TestDecoShowLifecycleAndTenTimesAndShowLvl(t *testing.T) {
	ctx := context.Background()
	char := domainchar.NewCharacter(uuid.New(), "deco", 50, 0)
	char.ID = 3001
	char.Gold = 500
	char.DecoSilver = 200
	char.MoneyBind = 10000000

	featureRepo := &decoShowMemoryFeatureRepo{}
	charRepo := &stubDecoHoleCharRepo{char: char}
	svc := NewDecoHoleService(featureRepo, charRepo, loadDecoShowTestGameData(t), zap.NewNop())
	svc.rng = rand.New(rand.NewSource(1))

	actRes, err := svc.ActiveDecoShow(ctx, 3001, 101, 1)
	if err != nil {
		t.Fatalf("ActiveDecoShow error = %v", err)
	}
	if actRes.GoldSpent != 50 || actRes.GoldAfter != 450 {
		t.Fatalf("GoldSpent=%d GoldAfter=%d, want 50 and 450", actRes.GoldSpent, actRes.GoldAfter)
	}
	if err := json.Unmarshal([]byte(actRes.State.Positions[1].ActiveFlag), &struct{}{}); err != nil {
		t.Fatalf("ActiveFlag not strict JSON: %v", err)
	}

	updRes, err := svc.UpdateActiveDecoShow(ctx, 3001, map[int][]int{1: {101}})
	if err != nil {
		t.Fatalf("UpdateActiveDecoShow error = %v", err)
	}
	if updRes.State.Positions[1].Did != 0 || len(updRes.RemovedPositions) != 1 || updRes.RemovedPositions[0] != 1 {
		t.Fatalf("expected Did=0 and removed position 1, got Did=%d removed=%v", updRes.State.Positions[1].Did, updRes.RemovedPositions)
	}

	batchRes, err := svc.AddDecoHoleLevelTenTimes(ctx, 3001, 1)
	if err != nil {
		t.Fatalf("AddDecoHoleLevelTenTimes error = %v", err)
	}
	if batchRes.State.Positions[1].Hid != 3 || batchRes.SpentDecoSilver == 0 {
		t.Fatalf("expected hid=3 and spent silver > 0, got hid=%d spent=%d", batchRes.State.Positions[1].Hid, batchRes.SpentDecoSilver)
	}

	lvlRes, err := svc.ChangeShowLvl(ctx, 3001, 9, 1)
	if err != nil {
		t.Fatalf("ChangeShowLvl error = %v", err)
	}
	if lvlRes.State.Positions[1].ShowLvl != 3 {
		t.Fatalf("ShowLvl = %d, want clamped 3 at holeLevel=50", lvlRes.State.Positions[1].ShowLvl)
	}
}
