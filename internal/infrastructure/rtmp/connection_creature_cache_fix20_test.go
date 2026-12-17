// Regression tests for FIX_20.4 SendOnAddPet preload routing and WebSocket skip behavior.
package rtmp

import (
	"context"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
)

type capturedCmd struct {
	method string
	args   []interface{}
}

type commandCaptureTransport struct {
	mu   sync.Mutex
	cmds []capturedCmd
}

func (t *commandCaptureTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, capturedCmd{method: method, args: args})
	return nil
}

func (t *commandCaptureTransport) WriteCommandSync(_ context.Context, method string, args []interface{}) error {
	return t.WriteCommand(context.Background(), method, args)
}

func (t *commandCaptureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *commandCaptureTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *commandCaptureTransport) Kind() string                                        { return "mock" }
func (t *commandCaptureTransport) Close() error                                        { return nil }

func TestSendOnAddPet_WSSkipsPreload_FlashPreloadsSilent(t *testing.T) {
	newConn := func(protocol string) (*Connection, *commandCaptureTransport) {
		tr := &commandCaptureTransport{}
		conn := NewConnection(1, &mockConn{}, NewRPCDispatcher(zap.NewNop()), zap.NewNop())
		conn.SetTransport(tr)
		conn.mutex.Lock()
		conn.session.Protocol = protocol
		conn.mutex.Unlock()
		return conn, tr
	}

	petDTO := map[string]interface{}{
		"data": map[string]interface{}{
			"id":      float64(99),
			"tid":     float64(2331),
			"petName": "Bạch Biến",
		},
	}

	wsConn, wsTr := newConn("ws")
	if !wsConn.IsWebSocket() {
		t.Fatalf("expected IsWebSocket() = true")
	}
	if err := SendOnAddPet(wsConn, petDTO, 0, "", 10*time.Millisecond); err != nil {
		t.Fatalf("ws SendOnAddPet failed: %v", err)
	}
	if len(wsTr.cmds) != 1 || wsTr.cmds[0].method != "onAddPet" {
		t.Fatalf("expected only [onAddPet] on ws, got %+v", wsTr.cmds)
	}

	flashConn, flashTr := newConn("rtmp")
	if flashConn.IsWebSocket() {
		t.Fatalf("expected IsWebSocket() = false for rtmp")
	}
	if err := SendOnAddPet(flashConn, petDTO, 0, "", 5*time.Millisecond); err != nil {
		t.Fatalf("flash SendOnAddPet failed: %v", err)
	}
	if len(flashTr.cmds) != 2 {
		t.Fatalf("expected 2 commands [onSay, onAddPet] on flash, got %+v", flashTr.cmds)
	}
	if flashTr.cmds[0].method != "onSay" {
		t.Fatalf("expected first command onSay, got %s", flashTr.cmds[0].method)
	}
	sayPayload, ok := flashTr.cmds[0].args[0].(map[string]interface{})
	if !ok || sayPayload["channelId"] != 4 || sayPayload["id"] != 2331 {
		t.Fatalf("expected silent channelId=4 preload for tid=2331, got %+v", flashTr.cmds[0].args)
	}
	if flashTr.cmds[1].method != "onAddPet" {
		t.Fatalf("expected second command onAddPet, got %s", flashTr.cmds[1].method)
	}
}
