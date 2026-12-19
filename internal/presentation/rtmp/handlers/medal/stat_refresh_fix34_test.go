// Regression tests verifying Medal move, upgrade, and break operations push live onUPP and onInitViewProp callbacks.
package medal

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	appmedal "mcgame-server/internal/application/medal"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type medalCapturedCmd struct {
	method string
	args   []interface{}
}

type medalCaptureTransport struct {
	mu   sync.Mutex
	cmds []medalCapturedCmd
}

func (t *medalCaptureTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, medalCapturedCmd{method: method, args: args})
	return nil
}

func (t *medalCaptureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *medalCaptureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *medalCaptureTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *medalCaptureTransport) Kind() string                                         { return "ws" }
func (t *medalCaptureTransport) Close() error                                         { return nil }

func (t *medalCaptureTransport) hasStatPush() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	hasUPP := false
	hasView := false
	for _, c := range t.cmds {
		if c.method == "onUPP" {
			hasUPP = true
		}
		if c.method == "onInitViewProp" {
			hasView = true
		}
	}
	return hasUPP && hasView
}

type medalStatRefreshStub struct{}

func (medalStatRefreshStub) ApplyCharacterElementState(context.Context, *domainchar.Character) {}
func (medalStatRefreshStub) ApplyCharacterMakerSetState(context.Context, *domainchar.Character) {}
func (medalStatRefreshStub) AggregateEquipmentStats(context.Context, int64) domainchar.EquipmentStatBonuses {
	b := domainchar.NewEquipmentStatBonuses()
	b.AddFlat(domainchar.PropAttack, 10)
	return b
}

type medalCharLoader struct {
	char *domainchar.Character
}

func (l *medalCharLoader) GetByID(context.Context, int64) (*domainchar.Character, error) {
	cp := *l.char
	return &cp, nil
}

type medalFeatureRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (f *medalFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (f *medalFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (f *medalFeatureRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	out := make([]*domainfeature.CharacterFeatureState, 0, len(f.states))
	for _, st := range f.states {
		out = append(out, st)
	}
	return out, nil
}
func (f *medalFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	f.states[st.FeatureKey] = st
	return nil
}
func (f *medalFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (f *medalFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (f *medalFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (f *medalFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func TestMedalOperationsPushLiveStatRefresh(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	rows := []json.RawMessage{
		json.RawMessage(`{"id":100,"basic_tid":100,"level":1,"up_exp":10,"exp":5,"q":1,"prop_type":1,"prop_val":500}`),
		json.RawMessage(`{"id":101,"basic_tid":100,"level":2,"up_exp":20,"exp":10,"q":1,"prop_type":1,"prop_val":1000}`),
	}
	if err := mgr.GetCache().LoadTable("TBL_MEDAL", rows); err != nil {
		t.Fatalf("LoadTable TBL_MEDAL: %v", err)
	}

	featRepo := &medalFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{
		domainfeature.FeatureMedal: {
			CharacterID: 901,
			FeatureKey:  domainfeature.FeatureMedal,
			State: map[string]interface{}{
				"exp": 50,
				"bag": map[string]interface{}{
					"1": map[string]interface{}{"i": 1, "t": 100, "n": 2},
				},
			},
		},
	}}
	char := domainchar.NewCharacter(uuid.New(), "MedalHero", 1, 0)
	char.ID = 901

	svc := appmedal.NewService(featRepo, mgr, zap.NewNop())
	h := NewHandler(svc, zap.NewNop())
	h.SetItemService(medalStatRefreshStub{})
	h.SetCharacterService(&medalCharLoader{char: char})

	tr := &medalCaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("ws")
	conn.SetCharacter("901")
	ctx := &rtmp.RPCContext{ConnID: 1, CharacterID: "901", Context: context.Background(), Connection: conn}

	if _, err := h.MoveMedal(ctx, []interface{}{float64(1), float64(2001)}); err != nil {
		t.Fatalf("MoveMedal err=%v", err)
	}
	if !tr.hasStatPush() {
		t.Fatalf("MoveMedal expected onUPP + onInitViewProp, got %+v", tr.cmds)
	}

	tr.cmds = nil
	if res, err := h.UpMedal(ctx, []interface{}{float64(2001)}); err != nil || res == nil {
		t.Fatalf("UpMedal err=%v res=%#v", err, res)
	}
	if !tr.hasStatPush() {
		t.Fatalf("UpMedal expected onUPP + onInitViewProp, got %+v", tr.cmds)
	}

	tr.cmds = nil
	if res, err := h.BreakMedal(ctx, []interface{}{float64(2001), float64(1), float64(1)}); err != nil || res == nil {
		t.Fatalf("BreakMedal err=%v res=%#v", err, res)
	}
	if !tr.hasStatPush() {
		t.Fatalf("BreakMedal expected onUPP + onInitViewProp, got %+v", tr.cmds)
	}
}
