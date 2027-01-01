// FIX_115 Track B verification test for soultrain pushViewProps emitting both onUPP and onInitViewProp.
package soultrain

import (
	"context"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type stWire struct {
	mu    sync.Mutex
	calls []string
}

func (w *stWire) WriteCommand(_ context.Context, method string, _ []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls = append(w.calls, method)
	return nil
}
func (w *stWire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *stWire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *stWire) WriteError(context.Context, int64, error) error        { return nil }
func (w *stWire) Kind() string                                          { return "rtmp" }
func (w *stWire) Close() error                                          { return nil }

type stCharLoader struct{}

func (stCharLoader) GetByID(context.Context, int64) (*domainchar.Character, error) {
	return &domainchar.Character{ID: 1, Level: 10}, nil
}

func TestFIX115B_SoulTrainPushViewProps_EmitsBoth(t *testing.T) {
	h := NewHandler(zap.NewNop())
	h.SetCharacterService(stCharLoader{})
	wire := &stWire{}
	conn := infrartmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(wire)
	ctx := &infrartmp.RPCContext{Context: context.Background(), Connection: conn}
	h.pushViewProps(ctx, 1)
	if len(wire.calls) != 2 || wire.calls[0] != "onUPP" || wire.calls[1] != "onInitViewProp" {
		t.Fatalf("callbacks = %v, want [onUPP onInitViewProp]", wire.calls)
	}
}
