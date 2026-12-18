// FIX_27 regression tests verifying SunkenEnter/SunkenLeave emit onSceneEnter (no onChangeScene) and dxdGetIn is detached.
package sunken

import (
	"context"
	"sync"
	"testing"

	appsunken "mcgame-server/internal/application/sunken"
	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type sunkenMockCmd struct {
	method string
	args   []interface{}
}

type sunkenMockTransport struct {
	mu   sync.Mutex
	cmds []sunkenMockCmd
}

func (t *sunkenMockTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, sunkenMockCmd{method: method, args: args})
	return nil
}
func (t *sunkenMockTransport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *sunkenMockTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *sunkenMockTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *sunkenMockTransport) Kind() string                                        { return "mock" }
func (t *sunkenMockTransport) Close() error                                        { return nil }
func (t *sunkenMockTransport) has(m string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.cmds {
		if c.method == m {
			return true
		}
	}
	return false
}
func (t *sunkenMockTransport) reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = nil
}

type sunkenHandlerRepo struct{}

func (sunkenHandlerRepo) UpsertSunkenRun(context.Context, domainpk.SunkenRunRecord) (int64, error) {
	return 1, nil
}
func (sunkenHandlerRepo) ListSunkenRanks(context.Context, string, int) ([]domainpk.SunkenRunRecord, error) {
	return nil, nil
}

type sunkenHandlerCharRepo struct{ c *domainchar.Character }

func (r sunkenHandlerCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}
func (r sunkenHandlerCharRepo) Update(context.Context, *domainchar.Character) error { return nil }
func (r sunkenHandlerCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}

type sunkenHandlerFeatRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *sunkenHandlerFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *sunkenHandlerFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *sunkenHandlerFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *sunkenHandlerFeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.states[st.FeatureKey] = st
	return nil
}
func (r *sunkenHandlerFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *sunkenHandlerFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *sunkenHandlerFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *sunkenHandlerFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type fakeSunkenTransporter struct {
	calls int
	last  int
}

func (f *fakeSunkenTransporter) TransportPlayer(_ int64, mapID, _, _ int) bool {
	f.calls++
	f.last = mapID
	return false
}

func TestSunkenEnterLeaveSceneEnterAndNoDXD(t *testing.T) {
	d := rtmp.NewRPCDispatcher(zap.NewNop())
	svc := appsunken.NewService(sunkenHandlerRepo{}, nil, nil, nil, zap.NewNop())
	h := NewHandler(svc, nil, rtmp.NewSceneManager())
	h.RegisterHandlers(d)
	if _, err := d.Dispatch(rtmp.NewConnection(1, nil, d, zap.NewNop()), "dxdGetIn", nil); err == nil {
		t.Fatalf("dxdGetIn must not be registered in sunken handler")
	}

	for _, ws := range []bool{false, true} {
		c := domainchar.NewCharacter(uuid.New(), "Diver", 1, 0)
		c.ID, c.Level = 55, 80
		feat := &sunkenHandlerFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
		svc := appsunken.NewService(sunkenHandlerRepo{}, sunkenHandlerCharRepo{c: c}, feat, nil, zap.NewNop())
		h := NewHandler(svc, nil, rtmp.NewSceneManager())
		ft := &fakeSunkenTransporter{}
		h.SetSceneTransporter(ft)
		tr := &sunkenMockTransport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetSceneInfo(67, c.ID)
		conn.SetTransport(tr)
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "55", Connection: conn}

		stateDTO := map[string]interface{}{"stage": 1}
		_ = stateDTO
		_, _ = svc.Enter(ctx.Context, 55, []int64{55, 56, 57})
		if tr.has("onChangeScene") {
			t.Fatalf("unexpected onChangeScene")
		}
		feat.states = map[string]*domainfeature.CharacterFeatureState{}
		svc.Leave(ctx.Context, 55)

		tr.reset()
		_, err := h.SunkenLeave(ctx, nil)
		if err != nil {
			t.Fatalf("ws=%v SunkenLeave err=%v", ws, err)
		}
		if tr.has("onChangeScene") || !tr.has("onSceneEnter") || ft.last != appsunken.SunkenPortMapID {
			t.Fatalf("ws=%v SunkenLeave bad transport: onChangeScene=%v onSceneEnter=%v map=%d", ws, tr.has("onChangeScene"), tr.has("onSceneEnter"), ft.last)
		}
	}
}
