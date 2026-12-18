// FIX_27 regression tests verifying BloodyBattle enter/leave/safe handlers emit onSceneEnter instead of onChangeScene.
package bloodybattle

import (
	"context"
	"sync"
	"testing"

	appbb "mcgame-server/internal/application/bloodybattle"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type bbFix27Transport struct {
	mu   sync.Mutex
	cmds []string
}

func (t *bbFix27Transport) WriteCommand(_ context.Context, m string, _ []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, m)
	return nil
}
func (t *bbFix27Transport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *bbFix27Transport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *bbFix27Transport) WriteError(context.Context, int64, error) error       { return nil }
func (t *bbFix27Transport) Kind() string                                        { return "mock" }
func (t *bbFix27Transport) Close() error                                        { return nil }
func (t *bbFix27Transport) has(m string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.cmds {
		if c == m {
			return true
		}
	}
	return false
}
func (t *bbFix27Transport) reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = nil
}

func TestBloodyBattleSceneEnterFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		svc := appbb.NewService(nil, nil, zap.NewNop())
		h := NewHandler(svc, rtmp.NewSceneManager())
		tr := &bbFix27Transport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetSceneInfo(9, 25)
		conn.SetTransport(tr)
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "25", Connection: conn}

		res, err := h.EnterBloodyBattle(ctx, nil)
		if err != nil || res != true {
			t.Fatalf("ws=%v EnterBloodyBattle got %v err=%v", ws, res, err)
		}
		if tr.has("onChangeScene") || !tr.has("onSceneEnter") {
			t.Fatalf("ws=%v EnterBloodyBattle bad callbacks: %v", ws, tr.cmds)
		}

		tr.reset()
		_, _ = h.BBTransToSafe(ctx, nil)
		if tr.has("onChangeScene") || !tr.has("onSceneEnter") {
			t.Fatalf("ws=%v BBTransToSafe bad callbacks: %v", ws, tr.cmds)
		}

		tr.reset()
		_, _ = h.BBLeaveScene(ctx, nil)
		if tr.has("onChangeScene") || !tr.has("onSceneEnter") {
			t.Fatalf("ws=%v BBLeaveScene bad callbacks: %v", ws, tr.cmds)
		}
	}
}
