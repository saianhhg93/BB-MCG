// FIX_27 regression tests verifying CrossPKTransport uses onSceneEnter instead of onChangeScene on Flash and H5.
package crosspk

import (
	"context"
	"sync"
	"testing"

	appcross "mcgame-server/internal/application/crosspk"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type crossFix27Transport struct {
	mu   sync.Mutex
	cmds []string
}

func (t *crossFix27Transport) WriteCommand(_ context.Context, m string, _ []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, m)
	return nil
}
func (t *crossFix27Transport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *crossFix27Transport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *crossFix27Transport) WriteError(context.Context, int64, error) error       { return nil }
func (t *crossFix27Transport) Kind() string                                        { return "mock" }
func (t *crossFix27Transport) Close() error                                        { return nil }
func (t *crossFix27Transport) has(m string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.cmds {
		if c == m {
			return true
		}
	}
	return false
}

func TestCrossPKTransportUsesOnSceneEnterFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		svc := appcross.NewService(nil, nil, nil, nil, zap.NewNop())
		h := NewHandler(svc, nil, nil, rtmp.NewSceneManager(), nil)
		tr := &crossFix27Transport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetSceneInfo(9, 14)
		conn.SetTransport(tr)
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "14", Connection: conn}

		res, err := h.CrossPKTransport(ctx, nil)
		if err != nil || res != true {
			t.Fatalf("ws=%v CrossPKTransport got %v err=%v", ws, res, err)
		}
		if tr.has("onChangeScene") || !tr.has("onSceneEnter") {
			t.Fatalf("ws=%v expected onSceneEnter and no onChangeScene, got %v", ws, tr.cmds)
		}
	}
}
