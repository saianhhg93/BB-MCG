// Unit tests for FIX_53 empty us handling and protecting dressHide/wingHide from us overwrites.
package auth

import (
	"context"
	"errors"
	"testing"

	appchar "mcgame-server/internal/application/character"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix53CharRepo struct {
	domainchar.Repository
	char    *domainchar.Character
	updates int
}

func (r *fix53CharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}

func (r *fix53CharRepo) Update(context.Context, *domainchar.Character) error {
	r.updates++
	return nil
}

type fix53SettingsRepo struct {
	upserts int
	last    map[string]interface{}
}

func (s *fix53SettingsRepo) GetByCharacterID(context.Context, int64) (map[string]interface{}, error) {
	return map[string]interface{}{}, nil
}

func (s *fix53SettingsRepo) Upsert(_ context.Context, _ int64, settings map[string]interface{}) error {
	s.upserts++
	s.last = settings
	return nil
}

func newFix53AuthHandler() (*Handler, *fix53CharRepo, *fix53SettingsRepo, *rtmp.RPCContext) {
	char := domainchar.NewCharacter(uuid.New(), "Tester", 1, 0)
	char.ID = 77
	char.PMProcessData = map[string]interface{}{
		"interfaceData": map[string]interface{}{
			"dressHide": 1,
			"wingHide":  1,
			"ac":        1,
		},
	}
	charRepo := &fix53CharRepo{char: char}
	settingsRepo := &fix53SettingsRepo{}
	h := &Handler{
		charService:  appchar.NewService(charRepo, zap.NewNop()),
		settingsRepo: settingsRepo,
		logger:       zap.NewNop(),
	}
	ctx := &rtmp.RPCContext{
		Context:     context.Background(),
		CharacterID: "77",
	}
	return h, charRepo, settingsRepo, ctx
}

func TestUpdateSettingsEmptyAndNonMap(t *testing.T) {
	h, charRepo, settingsRepo, ctx := newFix53AuthHandler()

	res, err := h.UpdateSettings(ctx, []interface{}{map[string]interface{}{}})
	if err != nil {
		t.Fatalf("empty map returned error: %v", err)
	}
	m, ok := res.(map[string]interface{})
	if !ok || m["success"] != true {
		t.Fatalf("empty map returned %#v, want success=true", res)
	}
	if charRepo.updates != 0 || settingsRepo.upserts != 0 {
		t.Fatalf("empty map must not write DB, got updates=%d upserts=%d", charRepo.updates, settingsRepo.upserts)
	}

	if _, err := h.UpdateSettings(ctx, []interface{}{"not-a-map"}); !errors.Is(err, pkgerrors.ErrInvalidArgs) {
		t.Fatalf("non-map arg err = %v, want ErrInvalidArgs", err)
	}
}

func TestUpdateSettingsIgnoresHideFlagsAndPreservesExisting(t *testing.T) {
	h, charRepo, settingsRepo, ctx := newFix53AuthHandler()

	res, err := h.UpdateSettings(ctx, []interface{}{map[string]interface{}{"dressHide": 0, "wingHide": 0}})
	if err != nil {
		t.Fatalf("hide-only map returned error: %v", err)
	}
	if m, ok := res.(map[string]interface{}); !ok || m["success"] != true {
		t.Fatalf("hide-only map returned %#v", res)
	}
	if charRepo.updates != 0 || settingsRepo.upserts != 0 {
		t.Fatalf("hide-only map must not write DB, got updates=%d upserts=%d", charRepo.updates, settingsRepo.upserts)
	}

	if _, err := h.UpdateSettings(ctx, []interface{}{map[string]interface{}{"dressHide": 0, "wingHide": 0, "maxView": 60}}); err != nil {
		t.Fatalf("mixed map returned error: %v", err)
	}
	if charRepo.updates != 1 || settingsRepo.upserts != 1 {
		t.Fatalf("mixed map should write DB once, got updates=%d upserts=%d", charRepo.updates, settingsRepo.upserts)
	}
	saved := charRepo.char.PMProcessData["interfaceData"].(map[string]interface{})
	if saved["dressHide"] != 1 || saved["wingHide"] != 1 || saved["maxView"] != 60 {
		t.Fatalf("unexpected saved settings: %#v", saved)
	}
}
