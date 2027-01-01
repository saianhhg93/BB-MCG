// FIX_115 Track B verification tests for warsprite stat refresh helper.
package warsprite

import (
	"context"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type wsWire struct {
	mu    sync.Mutex
	calls []string
}

func (w *wsWire) WriteCommand(_ context.Context, method string, _ []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls = append(w.calls, method)
	return nil
}
func (w *wsWire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *wsWire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *wsWire) WriteError(context.Context, int64, error) error        { return nil }
func (w *wsWire) Kind() string                                          { return "rtmp" }
func (w *wsWire) Close() error                                          { return nil }

type wsStubItems struct{}

func (wsStubItems) ApplyCharacterElementState(context.Context, *domainchar.Character)  {}
func (wsStubItems) ApplyCharacterMakerSetState(context.Context, *domainchar.Character) {}
func (wsStubItems) AggregateEquipmentStats(context.Context, int64) domainchar.EquipmentStatBonuses {
	return domainchar.NewEquipmentStatBonuses()
}

func TestFIX115B_WarSpritePushStatRefreshFor_EmitsBoth(t *testing.T) {
	h := NewHandler(nil, zap.NewNop())
	h.SetItemService(wsStubItems{})
	wire := &wsWire{}
	conn := infrartmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(wire)
	ctx := &infrartmp.RPCContext{Context: context.Background(), Connection: conn}
	h.pushStatRefreshFor(ctx, &domainchar.Character{ID: 1, Level: 10})
	if len(wire.calls) != 2 || wire.calls[0] != "onUPP" || wire.calls[1] != "onInitViewProp" {
		t.Fatalf("callbacks = %v, want [onUPP onInitViewProp]", wire.calls)
	}
}
