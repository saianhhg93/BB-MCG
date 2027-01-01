// FIX_115 Track B tests verifying awakening pushes onUPP and onInitViewProp on success and neither on failure.
package awaken

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	appawaken "mcgame-server/internal/application/awaken"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type awakenWire struct {
	mu    sync.Mutex
	calls []struct {
		method string
		args   []interface{}
	}
}

func (w *awakenWire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls = append(w.calls, struct {
		method string
		args   []interface{}
	}{method: method, args: args})
	return nil
}
func (w *awakenWire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *awakenWire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *awakenWire) WriteError(context.Context, int64, error) error        { return nil }
func (w *awakenWire) Kind() string                                          { return "rtmp" }
func (w *awakenWire) Close() error                                          { return nil }

type awakenStubCharRepo struct {
	domainchar.Repository
	char *domainchar.Character
}

func (r *awakenStubCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char.Clone(), nil
}
func (r *awakenStubCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.char = c.Clone()
	return nil
}

type awakenStubFeatureRepo struct {
	domainfeature.Repository
	states []*domainfeature.CharacterFeatureState
}

func (r *awakenStubFeatureRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	return r.states, nil
}
func (r *awakenStubFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.states = []*domainfeature.CharacterFeatureState{st}
	return nil
}
func (r *awakenStubFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return &domainfeature.CharacterProgression{}, nil
}

type awakenStubItems struct {
	have int
}

func (i *awakenStubItems) CountCarriedItemsByTemplateID(context.Context, int64, int) (int, error) {
	return i.have, nil
}
func (i *awakenStubItems) ConsumeItemsByTemplateID(_ context.Context, _ int64, _ int, count int) (bool, error) {
	if i.have < count {
		return false, nil
	}
	i.have -= count
	return true, nil
}
func (i *awakenStubItems) AddItemWithBind(context.Context, int64, int, domainitem.ItemType, int, bool) (*domainitem.Item, error) {
	return nil, nil
}

type awakenStubProgress struct {
	charRepo *awakenStubCharRepo
}

func (p *awakenStubProgress) UpsertCharacterAwakenProgression(_ context.Context, _ int64, lvl, pts, used int) error {
	p.charRepo.char.AwakenLevel = lvl
	p.charRepo.char.AwakenPoints = pts
	p.charRepo.char.AwakenPointsUsed = used
	return nil
}

type awakenStubCharLoader struct {
	repo *awakenStubCharRepo
}

func (l *awakenStubCharLoader) GetByID(ctx context.Context, id int64) (*domainchar.Character, error) {
	return l.repo.FindByID(ctx, id)
}

func setupAwakenTest(t *testing.T, haveItems int) (*Handler, *infrartmp.RPCContext, *awakenWire) {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	row, _ := json.Marshal(map[string]interface{}{
		"id":         1,
		"req_level":  1,
		"item_num":   1,
		"money":      0,
		"rate":       100,
		"awaken_pnt": 1,
	})
	if err := mgr.GetCache().LoadTable(models.TableAwakening, []json.RawMessage{row}); err != nil {
		t.Fatal(err)
	}
	charRepo := &awakenStubCharRepo{char: &domainchar.Character{ID: 1, Name: "hero", Level: 50, AwakenLevel: 0}}
	featRepo := &awakenStubFeatureRepo{}
	svc := appawaken.NewService(featRepo, mgr, zap.NewNop())
	svc.SetCharacterRepository(charRepo)
	svc.SetItemPort(&awakenStubItems{have: haveItems})
	svc.SetProgressionWriter(&awakenStubProgress{charRepo: charRepo})

	h := NewHandler(svc, zap.NewNop())
	h.SetStatRefreshDeps(&awakenStubCharLoader{repo: charRepo}, nil)
	wire := &awakenWire{}
	conn := infrartmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(wire)
	ctx := &infrartmp.RPCContext{
		Context:     context.Background(),
		CharacterID: "1",
		Connection:  conn,
	}
	return h, ctx, wire
}

func TestFIX115B_Awakening_SuccessEmitsUPPAndInitViewProp(t *testing.T) {
	h, ctx, wire := setupAwakenTest(t, 5)
	res, err := h.Awakening(ctx, []interface{}{false})
	if err != nil {
		t.Fatal(err)
	}
	m, _ := res.(map[string]interface{})
	if m["success"] != true {
		t.Fatalf("expected awakening success, got %v", res)
	}
	var hasUPP, hasInit bool
	wire.mu.Lock()
	for _, c := range wire.calls {
		if c.method == "onUPP" {
			hasUPP = true
		}
		if c.method == "onInitViewProp" {
			hasInit = true
		}
	}
	wire.mu.Unlock()
	if !hasUPP || !hasInit {
		t.Fatalf("after awakening success: onUPP=%v onInitViewProp=%v, want both true", hasUPP, hasInit)
	}
}

func TestFIX115B_Awakening_FailureEmitsNoStats(t *testing.T) {
	h, ctx, wire := setupAwakenTest(t, 0)
	_, err := h.Awakening(ctx, []interface{}{false})
	if err != nil {
		t.Fatal(err)
	}
	wire.mu.Lock()
	defer wire.mu.Unlock()
	for _, c := range wire.calls {
		if c.method == "onUPP" || c.method == "onInitViewProp" {
			t.Fatalf("unexpected stat callback %s on non-success awakening", c.method)
		}
	}
}
