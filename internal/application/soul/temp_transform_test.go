// Unit tests for TransformTempSlot and TransformAllTempByColor (transformExpInPanel).
package soul

import (
	"context"
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

func newTempTransformService(t *testing.T, char *domainchar.Character) (*Service, *fakeCharRepo) {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	rows := []string{
		`{"id":1,"type":-1,"color":0,"exp":20,"chip":1,"up_exp":100}`,
		`{"id":11,"type":-1,"color":1,"exp":45,"chip":2,"up_exp":200}`,
		`{"id":21,"type":-1,"color":2,"exp":90,"chip":5,"up_exp":400}`,
	}
	raw := make([]json.RawMessage, 0, len(rows))
	for _, r := range rows {
		raw = append(raw, json.RawMessage(r))
	}
	if err := mgr.GetCache().LoadTable("TBL_PET_SOUL", raw); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
	charRepo := &fakeCharRepo{chars: map[int64]*domainchar.Character{char.ID: char}}
	return NewService(newFakeRepo(), charRepo, mgr, zap.NewNop()), charRepo
}

func TestTransformTempSlot_DissolvesSingleSlot(t *testing.T) {
	ctx := context.Background()
	char := &domainchar.Character{ID: 1, SoulExp: 10, SoulPoints: 5}
	svc, charRepo := newTempTransformService(t, char)

	state, _ := svc.loadCharState(ctx, 1)
	state.TempBag[3] = 11
	_ = svc.saveCharState(ctx, 1, state)

	payload, err := svc.TransformTempSlot(ctx, 1, 3)
	if err != nil {
		t.Fatalf("TransformTempSlot error = %v", err)
	}
	if payload["index"] != 3 || charRepo.chars[1].SoulExp != 55 || charRepo.chars[1].SoulPoints != 7 {
		t.Fatalf("unexpected result=%+v exp=%d chip=%d", payload, charRepo.chars[1].SoulExp, charRepo.chars[1].SoulPoints)
	}
	after, _ := svc.loadCharState(ctx, 1)
	if _, exists := after.TempBag[3]; exists {
		t.Fatalf("expected temp slot 3 removed")
	}
}

func TestTransformAllTempByColor_FiltersByThreshold(t *testing.T) {
	ctx := context.Background()
	char := &domainchar.Character{ID: 2, SoulExp: 0, SoulPoints: 0}
	svc, charRepo := newTempTransformService(t, char)

	state, _ := svc.loadCharState(ctx, 2)
	state.TempBag[1] = 1
	state.TempBag[2] = 11
	state.TempBag[3] = 21
	_ = svc.saveCharState(ctx, 2, state)

	resWhite, err := svc.TransformAllTempByColor(ctx, 2, 1)
	if err != nil {
		t.Fatalf("TransformAllTempByColor(1) error = %v", err)
	}
	if charRepo.chars[2].SoulExp != 20 || charRepo.chars[2].SoulPoints != 1 {
		t.Fatalf("after white threshold exp=%d chip=%d, want 20 and 1", charRepo.chars[2].SoulExp, charRepo.chars[2].SoulPoints)
	}
	dissolved1 := resWhite["data"].(map[string]any)
	if len(dissolved1) != 1 || dissolved1["1"] == nil {
		t.Fatalf("expected only slot 1 dissolved, got %+v", dissolved1)
	}

	resGreen, err := svc.TransformAllTempByColor(ctx, 2, 2)
	if err != nil {
		t.Fatalf("TransformAllTempByColor(2) error = %v", err)
	}
	if charRepo.chars[2].SoulExp != 65 || charRepo.chars[2].SoulPoints != 3 {
		t.Fatalf("after green threshold exp=%d chip=%d, want 65 and 3", charRepo.chars[2].SoulExp, charRepo.chars[2].SoulPoints)
	}
	dissolved2 := resGreen["data"].(map[string]any)
	if len(dissolved2) != 1 || dissolved2["2"] == nil {
		t.Fatalf("expected only slot 2 dissolved, got %+v", dissolved2)
	}

	after, _ := svc.loadCharState(ctx, 2)
	if after.TempBag[3] != 21 || len(after.TempBag) != 1 {
		t.Fatalf("expected blue slot 3 preserved, got %+v", after.TempBag)
	}
}
