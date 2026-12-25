// FIX_63(N2): verifies sendOfflineCharacterExpRefresh emits the passed maxVigor instead of hardcoded 110.
package activity

import (
	"context"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type offlineExpCaptureWriter struct {
	mu   sync.Mutex
	sent map[string][][]interface{}
}

func (w *offlineExpCaptureWriter) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.sent == nil {
		w.sent = map[string][][]interface{}{}
	}
	w.sent[method] = append(w.sent[method], args)
	return nil
}
func (w *offlineExpCaptureWriter) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *offlineExpCaptureWriter) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *offlineExpCaptureWriter) WriteError(context.Context, int64, error) error        { return nil }
func (w *offlineExpCaptureWriter) Kind() string                                          { return "rtmp" }
func (w *offlineExpCaptureWriter) Close() error                                          { return nil }

func TestFIX63N2_OfflineExpEmitsCharMaxVigor(t *testing.T) {
	writer := &offlineExpCaptureWriter{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(writer)
	conn.SetCharacter("1")
	rpcCtx := &rtmp.RPCContext{Context: context.Background(), Connection: conn, CharacterID: "1"}

	char := &domainchar.Character{ID: 1, Level: 55, MaxVigor: 100, AttrPoints: 10}
	h := &Handler{}
	h.sendOfflineCharacterExpRefresh(rpcCtx, char, char.MaxVigor, true)

	calls := writer.sent["onPlayerLevelUp"]
	if len(calls) != 1 || len(calls[0]) != 1 {
		t.Fatalf("expected 1 onPlayerLevelUp callback, got %v", calls)
	}
	payload := calls[0][0].(map[string]interface{})
	if payload["maxVigor"] != 100 {
		t.Fatalf("maxVigor = %v, want 100", payload["maxVigor"])
	}
	if payload["maxMovePnt"] != 110 || payload["maxAct"] != 1160 {
		t.Fatalf("maxMovePnt/maxAct changed unexpectedly: %v/%v", payload["maxMovePnt"], payload["maxAct"])
	}
}
