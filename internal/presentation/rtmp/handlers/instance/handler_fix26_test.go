// Open-sourced by BaoLT

// FIX_26 handler tests covering Trials (no push inside trialsPanelInit, onSceneEnter
// instead of onChangeScene, nf >= 1) and HMT (getHMTXLSData/enterPubRoom push
// callbacks without nmldata when empty and real name/iconCode when cultivating).
package instance

import (
	"context"
	"sync"
	"testing"

	appinstance "mcgame-server/internal/application/instance"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type instHandlerCmd struct {
	method string
	args   []interface{}
}

type instHandlerTransport struct {
	mu   sync.Mutex
	cmds []instHandlerCmd
}

func (t *instHandlerTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, instHandlerCmd{method: method, args: args})
	return nil
}
func (t *instHandlerTransport) WriteCommandSync(_ context.Context, method string, args []interface{}) error {
	return t.WriteCommand(context.Background(), method, args)
}
func (t *instHandlerTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *instHandlerTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *instHandlerTransport) Kind() string                                          { return "mock" }
func (t *instHandlerTransport) Close() error                                          { return nil }

func (t *instHandlerTransport) reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = nil
}

func (t *instHandlerTransport) findCmd(method string) (instHandlerCmd, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.cmds {
		if c.method == method {
			return c, true
		}
	}
	return instHandlerCmd{}, false
}

type instHandlerCharRepo struct {
	c *domainchar.Character
}

func (r *instHandlerCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}
func (r *instHandlerCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *instHandlerCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *instHandlerCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *instHandlerCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *instHandlerCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}
func (r *instHandlerCharRepo) Delete(context.Context, int64) error { return nil }
func (r *instHandlerCharRepo) ExistsByName(context.Context, string) (bool, error) {
	return false, nil
}
func (r *instHandlerCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *instHandlerCharRepo) UpdateStats(context.Context, int64, int, int, int) error {
	return nil
}

func (r *instHandlerCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type instHandlerFeatureRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *instHandlerFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *instHandlerFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *instHandlerFeatureRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *instHandlerFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.states == nil {
		r.states = map[string]*domainfeature.CharacterFeatureState{}
	}
	r.states[st.FeatureKey] = st
	return nil
}
func (r *instHandlerFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *instHandlerFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *instHandlerFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *instHandlerFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func newTestInstanceHarness(t *testing.T, ws bool) (*Handler, *rtmp.RPCContext, *instHandlerTransport) {
	t.Helper()
	c := domainchar.NewCharacter(uuid.New(), "MinhChau", 1, 0)
	c.ID, c.Level = 77, 120
	charRepo := &instHandlerCharRepo{c: c}
	featRepo := &instHandlerFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	svc := appinstance.NewService(featRepo, charRepo, nil, zap.NewNop())
	svc.SetPortraitResolver(func(classID, gender int) int64 { return 4130110001111 })
	h := NewHandler(svc, charRepo, rtmp.NewSceneManager(), nil)
	tr := &instHandlerTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	if ws {
		conn.SetProtocol("ws")
	}
	conn.SetSceneInfo(9, c.ID)
	conn.SetTransport(tr)
	return h, &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "77", Connection: conn}, tr
}

func TestTrialsHandlersFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		h, ctx, tr := newTestInstanceHarness(t, ws)
		res, err := h.TrialsPanelInit(ctx, nil)
		if err != nil {
			t.Fatalf("ws=%v TrialsPanelInit err=%v", ws, err)
		}
		m := res.(map[string]interface{})
		if m["nf"] != 1 {
			t.Fatalf("ws=%v nf=%v, want 1", ws, m["nf"])
		}
		if _, pushed := tr.findCmd("onUpdateTrialsCharData"); pushed {
			t.Fatalf("ws=%v TrialsPanelInit must not push onUpdateTrialsCharData", ws)
		}

		startRes, err := h.TrialsStart(ctx, []interface{}{float64(1)})
		if err != nil || startRes != true {
			t.Fatalf("ws=%v TrialsStart res=%v err=%v", ws, startRes, err)
		}
		if _, bad := tr.findCmd("onChangeScene"); bad {
			t.Fatalf("ws=%v TrialsStart must not send onChangeScene", ws)
		}
		if _, ok := tr.findCmd("onSceneEnter"); !ok {
			t.Fatalf("ws=%v TrialsStart must send onSceneEnter", ws)
		}
		patchCmd, ok := tr.findCmd("onUpdateTrialsCharData")
		if !ok || patchCmd.args[0].(map[string]interface{})["nf"] != 1 {
			t.Fatalf("ws=%v TrialsStart patch missing nf=1: %+v", ws, patchCmd)
		}

		tr.reset()
		outRes, _ := h.TrialsOut(ctx, nil)
		if outRes != true {
			t.Fatalf("ws=%v TrialsOut=%v, want true", ws, outRes)
		}
		if _, bad := tr.findCmd("onChangeScene"); bad {
			t.Fatalf("ws=%v TrialsOut must not send onChangeScene", ws)
		}
		if _, ok := tr.findCmd("onSceneEnter"); !ok {
			t.Fatalf("ws=%v TrialsOut must send onSceneEnter", ws)
		}
	}
}

func TestHMTHandlersPushRealDataFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		h, ctx, tr := newTestInstanceHarness(t, ws)
		ret, err := h.GetHMTXLSData(ctx, nil)
		if err != nil || ret != nil {
			t.Fatalf("ws=%v GetHMTXLSData ret=%v err=%v", ws, ret, err)
		}
		cmd, ok := tr.findCmd("onHMTXLSData")
		if !ok {
			t.Fatalf("ws=%v expected onHMTXLSData push", ws)
		}
		payload := cmd.args[0].(map[string]interface{})
		if _, hasNml := payload["nmldata"]; hasNml {
			t.Fatalf("ws=%v idle open must not contain nmldata", ws)
		}

		tr.reset()
		ret, err = h.EnterPubRoom(ctx, nil)
		if err != nil || ret != nil {
			t.Fatalf("ws=%v EnterPubRoom ret=%v err=%v", ws, ret, err)
		}
		cmd, ok = tr.findCmd("onHMTXLSData")
		if !ok {
			t.Fatalf("ws=%v EnterPubRoom expected onHMTXLSData push", ws)
		}
		nml := cmd.args[0].(map[string]interface{})["nmldata"].(map[string]interface{})
		if nml["name"] != "MinhChau" || nml["iconCode"] != int64(4130110001111) {
			t.Fatalf("ws=%v bad nmldata: %#v", ws, nml)
		}
	}
}
