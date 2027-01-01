// FIX_115 Track B verification test for star pushStatRefresh emitting onUPP and onInitViewProp.
package star

import (
	"context"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appstar "mcgame-server/internal/application/star"
	domainchar "mcgame-server/internal/domain/character"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type starWire struct {
	mu    sync.Mutex
	calls []string
}

func (w *starWire) WriteCommand(_ context.Context, method string, _ []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls = append(w.calls, method)
	return nil
}
func (w *starWire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *starWire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *starWire) WriteError(context.Context, int64, error) error        { return nil }
func (w *starWire) Kind() string                                          { return "rtmp" }
func (w *starWire) Close() error                                          { return nil }

func TestFIX115B_StarPushStatRefresh_EmitsBoth(t *testing.T) {
	charRepo := memrepo.NewCharacters(&domainchar.Character{ID: 3, Name: "hero", Level: 30})
	svc := appstar.NewService(memrepo.NewFeatures(), charRepo, nil, zap.NewNop())
	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	h := NewHandler(svc, zap.NewNop())
	h.SetItemService(itemSvc)

	wire := &starWire{}
	conn := infrartmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(wire)
	ctx := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "3", Connection: conn}

	h.pushStatRefresh(ctx, 3)
	if len(wire.calls) != 2 || wire.calls[0] != "onUPP" || wire.calls[1] != "onInitViewProp" {
		t.Fatalf("callbacks = %v, want [onUPP onInitViewProp]", wire.calls)
	}
}
