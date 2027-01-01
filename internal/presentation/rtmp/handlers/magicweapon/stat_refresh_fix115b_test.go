// FIX_115 Track B verification test for magicweapon push emitting onUPP and onInitViewProp once.
package magicweapon

import (
	"context"
	"sync"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	appmw "mcgame-server/internal/application/magicweapon"
	domainchar "mcgame-server/internal/domain/character"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type mwWire struct {
	mu    sync.Mutex
	calls []string
}

func (w *mwWire) WriteCommand(_ context.Context, method string, _ []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls = append(w.calls, method)
	return nil
}
func (w *mwWire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *mwWire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *mwWire) WriteError(context.Context, int64, error) error        { return nil }
func (w *mwWire) Kind() string                                          { return "rtmp" }
func (w *mwWire) Close() error                                          { return nil }

func TestFIX115B_MagicWeaponPush_WornAndSpiritEmitSinglePair(t *testing.T) {
	charRepo := memrepo.NewCharacters(&domainchar.Character{ID: 7, Name: "hero", Level: 50, Spirituality: "100"})
	charSvc := appchar.NewService(charRepo, zap.NewNop())
	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	h := NewHandler(nil, itemSvc, charSvc, nil, zap.NewNop())

	wire := &mwWire{}
	conn := infrartmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(wire)
	ctx := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "7", Connection: conn}

	h.push(ctx, &appmw.Outcome{Worn: true})
	if len(wire.calls) != 2 || wire.calls[0] != "onUPP" || wire.calls[1] != "onInitViewProp" {
		t.Fatalf("worn push callbacks = %v, want [onUPP onInitViewProp]", wire.calls)
	}

	wire.calls = nil
	h.push(ctx, &appmw.Outcome{Worn: true, Wallet: map[string]interface{}{"spirituality": "120"}})
	uppCount, initCount := 0, 0
	for _, m := range wire.calls {
		if m == "onUPP" {
			uppCount++
		}
		if m == "onInitViewProp" {
			initCount++
		}
	}
	if uppCount != 2 || initCount != 1 {
		t.Fatalf("worn+spirit callbacks = %v (want 2 onUPP [wallet + stat] and 1 onInitViewProp)", wire.calls)
	}

	wire.calls = nil
	h.push(ctx, &appmw.Outcome{Worn: false})
	if len(wire.calls) != 0 {
		t.Fatalf("non-worn push unexpectedly emitted %v", wire.calls)
	}
}
