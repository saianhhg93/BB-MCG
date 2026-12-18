// FIX_27 regression tests verifying EnterMaze/MazeLeave use onSceneEnter and getFLottData is detached from maze.
package maze

import (
	"context"
	"sync"
	"testing"

	appmaze "mcgame-server/internal/application/maze"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mazeMockTransport struct {
	mu   sync.Mutex
	cmds []string
}

func (t *mazeMockTransport) WriteCommand(_ context.Context, m string, _ []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, m)
	return nil
}
func (t *mazeMockTransport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *mazeMockTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *mazeMockTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *mazeMockTransport) Kind() string                                        { return "mock" }
func (t *mazeMockTransport) Close() error                                        { return nil }
func (t *mazeMockTransport) has(m string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.cmds {
		if c == m {
			return true
		}
	}
	return false
}
func (t *mazeMockTransport) reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = nil
}

type mazeCharRepo struct{ c *domainchar.Character }

func (r mazeCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}
func (r mazeCharRepo) Update(context.Context, *domainchar.Character) error { return nil }
func (r mazeCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}

type mazeFeatRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *mazeFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *mazeFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *mazeFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *mazeFeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.states[st.FeatureKey] = st
	return nil
}
func (r *mazeFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *mazeFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *mazeFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *mazeFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func TestMazeSceneEnterAndNoFLottData(t *testing.T) {
	d := rtmp.NewRPCDispatcher(zap.NewNop())
	hReg := NewHandler(nil, rtmp.NewSceneManager())
	hReg.RegisterHandlers(d)
	if _, err := d.Dispatch(rtmp.NewConnection(1, nil, d, zap.NewNop()), "getFLottData", nil); err == nil {
		t.Fatalf("getFLottData must not be registered in maze handler")
	}

	for _, ws := range []bool{false, true} {
		c := domainchar.NewCharacter(uuid.New(), "MazeRunner", 1, 0)
		c.ID, c.Level = 33, 125
		svc := appmaze.NewService(&mazeFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}, mazeCharRepo{c: c}, nil, nil, zap.NewNop())
		h := NewHandler(svc, rtmp.NewSceneManager())
		tr := &mazeMockTransport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetSceneInfo(9, c.ID)
		conn.SetTransport(tr)
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "33", Connection: conn}

		entered, err := h.EnterMaze(ctx, nil)
		if err != nil || entered != true {
			t.Fatalf("ws=%v EnterMaze got %v err=%v", ws, entered, err)
		}
		if tr.has("onChangeScene") || !tr.has("onSceneEnter") {
			t.Fatalf("ws=%v EnterMaze expected onSceneEnter and no onChangeScene, got %v", ws, tr.cmds)
		}

		tr.reset()
		_, _ = h.MazeLeave(ctx, nil)
		if tr.has("onChangeScene") || !tr.has("onSceneEnter") || !tr.has("leaveMaze") {
			t.Fatalf("ws=%v MazeLeave expected leaveMaze + onSceneEnter and no onChangeScene, got %v", ws, tr.cmds)
		}
	}
}
