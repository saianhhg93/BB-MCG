// FIX_32 RTMP handler tests for Evolution Book activePet and activePetGold on Flash and H5.
package pet

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type petHBTransport struct {
	mu   sync.Mutex
	cmds []string
}

func (t *petHBTransport) WriteCommand(_ context.Context, m string, _ []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, m)
	return nil
}
func (t *petHBTransport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *petHBTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *petHBTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *petHBTransport) Kind() string                                        { return "mock" }
func (t *petHBTransport) Close() error                                        { return nil }
func (t *petHBTransport) has(m string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.cmds {
		if c == m {
			return true
		}
	}
	return false
}

type petHBCharRepo struct {
	domainchar.Repository
	char *domainchar.Character
}

func (r *petHBCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *petHBCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}
func (r *petHBCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *petHBCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *petHBCharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *petHBCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.char = c
	return nil
}
func (r *petHBCharRepo) Delete(context.Context, int64) error { return nil }
func (r *petHBCharRepo) CountByAccountID(context.Context, uuid.UUID) (int, error) {
	return 0, nil
}

type petHBFeatureRepo struct {
	domainfeature.Repository
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *petHBFeatureRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	out := make([]*domainfeature.CharacterFeatureState, 0, len(r.states))
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *petHBFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.states == nil {
		r.states = map[string]*domainfeature.CharacterFeatureState{}
	}
	r.states[st.FeatureKey] = st
	return nil
}
func (r *petHBFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *petHBFeatureRepo) UpsertCharacterProgression(context.Context, *domainfeature.CharacterProgression) error {
	return nil
}
func (r *petHBFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *petHBFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *petHBFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *petHBFeatureRepo) UpsertActiveMount(context.Context, *domainfeature.ActiveMount) error {
	return nil
}
func (r *petHBFeatureRepo) GetAwakenLevelBonuses(context.Context, int) (int, int, int, error) {
	return 0, 0, 0, nil
}
func (r *petHBFeatureRepo) GetSoulLevelBonuses(context.Context, int) (int, int, int, int, error) {
	return 0, 0, 0, 0, nil
}
func (r *petHBFeatureRepo) GetMountTemplate(context.Context, int) (int, int, int, int, int, error) {
	return 0, 0, 0, 0, 0, nil
}

func TestFIX32_ActivePetAndGoldDispatchFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		char := domainchar.NewCharacter(uuid.New(), "BookRPC", 1, 0)
		char.ID = 20
		char.NpPoint = 500
		char.Gold = 500
		char.VIPType = 1
		char.PMExp = 1000
		exp := time.Now().Add(24 * time.Hour)
		char.VIPExpiresAt = &exp

		mgr := gamedata.NewManager(nil, zap.NewNop())
		b1, _ := json.Marshal(models.CreatureHandbookTemplate{ID: 67, ActiveNum1: 100})
		b2, _ := json.Marshal(models.CreatureHandbookTemplate{ID: 68, ActiveNum1: 100})
		_ = mgr.GetCache().LoadTable(models.TableCreatureHandbook, []json.RawMessage{b1, b2})

		svc := apppet.NewService(nil, zap.NewNop())
		svc.SetCharacterRepository(&petHBCharRepo{char: char})
		svc.SetStatFeatureRepository(&petHBFeatureRepo{})
		svc.SetGameDataManager(mgr)

		h := NewHandler(svc, nil, zap.NewNop())
		d := rtmp.NewRPCDispatcher(zap.NewNop())
		h.RegisterHandlers(d)

		tr := &petHBTransport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetTransport(tr)
		conn.SetCharacter("20")
		conn.SetSceneInfo(1, 20)

		res1, err := d.Dispatch(conn, "activePet", []interface{}{map[string]interface{}{"pid": float64(67), "num": float64(100)}})
		if err != nil {
			t.Fatalf("ws=%v activePet dispatch err=%v", ws, err)
		}
		m1, _ := res1.(map[string]interface{})
		if m1["pid"] != 67 || m1["actived"] != true {
			t.Fatalf("ws=%v unexpected activePet result: %#v", ws, res1)
		}
		if !tr.has("onUPP") || !tr.has("updateActivatePetObj") {
			t.Fatalf("ws=%v expected onUPP and updateActivatePetObj callbacks, got %v", ws, tr.cmds)
		}

		res2, err := d.Dispatch(conn, "activePetGold", []interface{}{map[string]interface{}{"pid": float64(68), "moneyType": "gold"}})
		if err != nil {
			t.Fatalf("ws=%v activePetGold dispatch err=%v", ws, err)
		}
		m2, _ := res2.(map[string]interface{})
		if m2["pid"] != 68 || m2["actived"] != true {
			t.Fatalf("ws=%v unexpected activePetGold result: %#v", ws, res2)
		}
	}
}
