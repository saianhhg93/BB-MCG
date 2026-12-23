// FIX_35 handler tests confirming PetTalent pushes onFillOrTakeOffTalentStone, onUPP, and onRefreshPetProp.
package pettalent

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	apppettalent "mcgame-server/internal/application/pettalent"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ptCaptureTransport struct {
	mu   sync.Mutex
	cmds []string
}

func (t *ptCaptureTransport) WriteCommand(_ context.Context, m string, _ []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, m)
	return nil
}
func (t *ptCaptureTransport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *ptCaptureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *ptCaptureTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *ptCaptureTransport) Kind() string                                          { return "mock" }
func (t *ptCaptureTransport) Close() error                                          { return nil }
func (t *ptCaptureTransport) has(m string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.cmds {
		if c == m {
			return true
		}
	}
	return false
}

type ptFeatRepo struct {
	domainfeature.Repository
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *ptFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	out := make([]*domainfeature.CharacterFeatureState, 0, len(r.states))
	for _, s := range r.states {
		out = append(out, s)
	}
	return out, nil
}
func (r *ptFeatRepo) UpsertCharacterFeatureState(_ context.Context, s *domainfeature.CharacterFeatureState) error {
	if r.states == nil {
		r.states = map[string]*domainfeature.CharacterFeatureState{}
	}
	r.states[s.FeatureKey] = s
	return nil
}

type ptCharRepo struct {
	domainchar.Repository
	char *domainchar.Character
}

func (r *ptCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}
func (r *ptCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.char = c
	return nil
}

type ptPetRefresher struct{ pet *domainpet.Pet }

func (r ptPetRefresher) GetActivePet(context.Context, int64) (*domainpet.Pet, error) {
	return r.pet, nil
}

func TestFIX35_PetTalentLivePushCallbackNames(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	r1, _ := json.Marshal(models.PetTalentTemplate{ID: 1, Sid: 10001, Lv: 4, PropType: 1, PropVal: 0, UpExp: 0})
	r2, _ := json.Marshal(models.PetTalentTemplate{ID: 2, Sid: 10001, Lv: 5, PropType: 1, PropVal: 24000, UpExp: 480})
	r3, _ := json.Marshal(models.PetTalentTemplate{ID: 100, BasicTid: 100, Sid: 10011, Lv: 1, PropType: 4, PropVal: 5000, Exp: 10})
	_ = gd.GetCache().LoadTable(models.TablePetTalent, []json.RawMessage{r1, r2, r3})

	rHigh, _ := json.Marshal(models.PetTalentTemplate{ID: 6, Sid: 10002, Lv: 5, PropType: 1, PropVal: 1000, UpExp: 0})
	rSocket, _ := json.Marshal(models.PetTalentTemplate{ID: 56, Sid: 10010, Lv: 1, UpExp: 729})
	_ = gd.GetCache().LoadTable(models.TablePetTalent, []json.RawMessage{r1, r2, r3, rHigh, rSocket})
	tal := map[string]interface{}{
		"10001": 1,
		"10002": 6, "10003": 6, "10004": 6, "10005": 6, "10010": 56,
	}

	featRepo := &ptFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{
		domainfeature.FeaturePetTalent: {
			CharacterID: 9,
			FeatureKey:  domainfeature.FeaturePetTalent,
			State: map[string]interface{}{
				"tal":   tal,
				"inTal": map[string]interface{}{},
				"b":     map[string]interface{}{"0": map[string]interface{}{"t": 100, "n": 1}},
			},
		},
	}}
	char := domainchar.NewCharacter(uuid.New(), "TalentUser", 1, 0)
	char.ID = 9
	char.PvePoint = 1000
	svc := apppettalent.NewService(featRepo, &ptCharRepo{char: char}, nil, gd, zap.NewNop())
	h := NewHandler(svc, zap.NewNop())
	h.SetPetService(ptPetRefresher{pet: &domainpet.Pet{ID: 77, CharacterID: 9, Property: map[string]interface{}{"state": 1}}})

	d := rtmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(d)

	tr := &ptCaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetCharacter("9")

	if _, err := d.Dispatch(conn, "upTalentSlotLv", []interface{}{float64(10001), false}); err != nil {
		t.Fatalf("upTalentSlotLv err=%v", err)
	}
	if !tr.has("onUPP") || !tr.has("onRefreshPetProp") {
		t.Fatalf("expected onUPP + onRefreshPetProp after upTalentSlotLv, got %v", tr.cmds)
	}

	tr.cmds = nil
	if _, err := d.Dispatch(conn, "fillTalentStone", []interface{}{float64(0), float64(10010), float64(100)}); err != nil {
		t.Fatalf("fillTalentStone err=%v", err)
	}
	if !tr.has("onFillOrTakeOffTalentStone") || !tr.has("onRefreshPetProp") {
		t.Fatalf("expected onFillOrTakeOffTalentStone + onRefreshPetProp after fillTalentStone, got %v", tr.cmds)
	}

	tr.cmds = nil
	if _, err := d.Dispatch(conn, "takeOffTalentStone", []interface{}{float64(10010), float64(0), float64(100)}); err != nil {
		t.Fatalf("takeOffTalentStone err=%v", err)
	}
	if !tr.has("onFillOrTakeOffTalentStone") || !tr.has("onRefreshPetProp") {
		t.Fatalf("expected onFillOrTakeOffTalentStone + onRefreshPetProp after takeOffTalentStone, got %v", tr.cmds)
	}
}
