// FIX_27 regression tests verifying LeavePVPRoom uses onSceneEnter instead of onChangeScene on Flash and H5.
package pk

import (
	"context"
	"sync"
	"testing"

	apppk "mcgame-server/internal/application/pk"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type pkFix27Transport struct {
	mu   sync.Mutex
	cmds []string
}

func (t *pkFix27Transport) WriteCommand(_ context.Context, m string, _ []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, m)
	return nil
}
func (t *pkFix27Transport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *pkFix27Transport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *pkFix27Transport) WriteError(context.Context, int64, error) error       { return nil }
func (t *pkFix27Transport) Kind() string                                        { return "mock" }
func (t *pkFix27Transport) Close() error                                        { return nil }
func (t *pkFix27Transport) has(m string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.cmds {
		if c == m {
			return true
		}
	}
	return false
}

func TestLeavePVPRoomUsesOnSceneEnterFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		h := NewHandler(nil, nil, zap.NewNop())
		h.SetRoomService(apppk.NewRoomService(nil, nil, zap.NewNop()))
		h.SetSceneManager(rtmp.NewSceneManager())
		tr := &pkFix27Transport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetSceneInfo(90, 12)
		conn.SetTransport(tr)
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "12", Connection: conn}

		if _, err := h.LeavePVPRoom(ctx, nil); err != nil {
			t.Fatalf("ws=%v LeavePVPRoom err=%v", ws, err)
		}
		if tr.has("onChangeScene") || !tr.has("onSceneEnter") {
			t.Fatalf("ws=%v expected onSceneEnter and no onChangeScene, got %v", ws, tr.cmds)
		}
	}
}
