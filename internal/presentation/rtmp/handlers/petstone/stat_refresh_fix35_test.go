// FIX_35 handler tests confirming PetStone pushes onRefreshPetProp on Set/Remove and onUPP on Resolve.
package petstone

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	apppetstone "mcgame-server/internal/application/petstone"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type psCaptureTransport struct {
	mu   sync.Mutex
	cmds []string
}

func (t *psCaptureTransport) WriteCommand(_ context.Context, m string, _ []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, m)
	return nil
}
func (t *psCaptureTransport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *psCaptureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *psCaptureTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *psCaptureTransport) Kind() string                                        { return "mock" }
func (t *psCaptureTransport) Close() error                                        { return nil }
func (t *psCaptureTransport) has(m string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.cmds {
		if c == m {
			return true
		}
	}
	return false
}

type psFeatRepo struct {
	domainfeature.Repository
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *psFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	out := make([]*domainfeature.CharacterFeatureState, 0, len(r.states))
	for _, s := range r.states {
		out = append(out, s)
	}
	return out, nil
}
func (r *psFeatRepo) UpsertCharacterFeatureState(_ context.Context, s *domainfeature.CharacterFeatureState) error {
	if r.states == nil {
		r.states = map[string]*domainfeature.CharacterFeatureState{}
	}
	r.states[s.FeatureKey] = s
	return nil
}

type psCharRepo struct {
	domainchar.Repository
	char *domainchar.Character
}

func (r *psCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) { return r.char, nil }
func (r *psCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.char = c
	return nil
}

type psItems struct{}

func (psItems) GetItemByID(_ context.Context, charID int64, itemID int64) (*domainitem.Item, error) {
	return &domainitem.Item{ID: itemID, CharacterID: charID, TemplateID: 7001, ItemType: domainitem.ItemTypeEquipment, StackCount: 1}, nil
}

type psPetList struct{ pets []*domainpet.Pet }

func (p psPetList) GetPetList(context.Context, int64) ([]*domainpet.Pet, error) { return p.pets, nil }

func TestFIX35_PetStoneLivePush(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	stRaw, _ := json.Marshal(models.PetStoneTemplate{ID: 14, Level: 2, PropType: 4, PropNum: 200, ResolveNum: 10})
	_ = gd.GetCache().LoadTable(models.TablePetStone, []json.RawMessage{stRaw})

	eqRaw, _ := json.Marshal(models.EquiptTemplateTemplate{ID: 7001, Kind: 9, Position: 50})
	_ = gd.GetCache().LoadTable(models.TableEquiptTemplate, []json.RawMessage{eqRaw})

	featRepo := &psFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{
		domainfeature.FeaturePetStone: {
			CharacterID: 9,
			FeatureKey:  domainfeature.FeaturePetStone,
			State: map[string]interface{}{
				"b": map[string]interface{}{"0": map[string]interface{}{"g": 14, "n": 2, "s": 0}},
			},
		},
	}}
	char := domainchar.NewCharacter(uuid.New(), "StoneUser", 1, 0)
	char.ID = 9
	svc := apppetstone.NewService(featRepo, &psCharRepo{char: char}, psItems{}, gd, zap.NewNop())
	h := NewHandler(svc, zap.NewNop())
	h.SetPetService(psPetList{pets: []*domainpet.Pet{
		{ID: 88, CharacterID: 9, Property: map[string]interface{}{"equ1": int64(9001)}},
	}})

	d := rtmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(d)

	tr := &psCaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetCharacter("9")

	if _, err := d.Dispatch(conn, "petStoneSet", []interface{}{float64(9001), float64(2), float64(0)}); err != nil {
		t.Fatalf("petStoneSet err=%v", err)
	}
	if !tr.has("onRefreshPetProp") {
		t.Fatalf("expected onRefreshPetProp after petStoneSet, got %v", tr.cmds)
	}

	tr.cmds = nil
	if _, err := d.Dispatch(conn, "resolvePetStone", []interface{}{float64(0), float64(1)}); err != nil {
		t.Fatalf("resolvePetStone err=%v", err)
	}
	if !tr.has("onUPP") {
		t.Fatalf("expected onUPP after resolvePetStone, got %v", tr.cmds)
	}

	tr.cmds = nil
	if _, err := d.Dispatch(conn, "removePetStone", []interface{}{float64(9001), float64(2)}); err != nil {
		t.Fatalf("removePetStone err=%v", err)
	}
	if !tr.has("onRefreshPetProp") {
		t.Fatalf("expected onRefreshPetProp after removePetStone, got %v", tr.cmds)
	}
}
