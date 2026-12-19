// FIX_31A regression tests verifying LeavePVPRoom no longer emits closePVPShadePanel on Flash or H5.
package pk

import (
	"context"
	"sync"
	"testing"

	apppk "mcgame-server/internal/application/pk"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type pkFix31ACmd struct {
	method string
	args   []interface{}
}

type pkFix31ATransport struct {
	mu   sync.Mutex
	cmds []pkFix31ACmd
}

func (t *pkFix31ATransport) WriteCommand(_ context.Context, m string, a []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, pkFix31ACmd{method: m, args: a})
	return nil
}
func (t *pkFix31ATransport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *pkFix31ATransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *pkFix31ATransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *pkFix31ATransport) Kind() string                                        { return "mock" }
func (t *pkFix31ATransport) Close() error                                        { return nil }

func TestLeavePVPRoom_NoClosePVPShadePanel(t *testing.T) {
	for _, ws := range []bool{false, true} {
		tr := &pkFix31ATransport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetTransport(tr)
		conn.SetCharacter("10")

		h := &Handler{
			roomService: apppk.NewRoomService(nil, nil, zap.NewNop()),
		}
		ctx := &rtmp.RPCContext{
			Context:     context.Background(),
			ConnID:      1,
			CharacterID: "10",
			Connection:  conn,
		}
		if _, err := h.LeavePVPRoom(ctx, nil); err != nil {
			t.Fatalf("ws=%v LeavePVPRoom err=%v", ws, err)
		}

		sawSceneEnter := false
		for _, c := range tr.cmds {
			if c.method == "closePVPShadePanel" {
				t.Fatalf("ws=%v LeavePVPRoom must not emit closePVPShadePanel", ws)
			}
			if c.method == "onSceneEnter" {
				sawSceneEnter = true
			}
		}
		if !sawSceneEnter {
			t.Fatalf("ws=%v expected onSceneEnter on LeavePVPRoom", ws)
		}
	}
}
