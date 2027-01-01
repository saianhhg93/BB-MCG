// FIX_115 Track B verification test for changeProperty stat refresh callbacks.
package character

import (
	"context"
	"sync"
	"testing"

	appchar "mcgame-server/internal/application/character"
	domainchar "mcgame-server/internal/domain/character"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type charStatWire struct {
	mu    sync.Mutex
	calls []struct {
		method string
		args   []interface{}
	}
}

func (w *charStatWire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls = append(w.calls, struct {
		method string
		args   []interface{}
	}{method: method, args: args})
	return nil
}
func (w *charStatWire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *charStatWire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *charStatWire) WriteError(context.Context, int64, error) error        { return nil }
func (w *charStatWire) Kind() string                                          { return "rtmp" }
func (w *charStatWire) Close() error                                          { return nil }

func TestFIX115B_ChangeProperty_EmitsUPPAndInitViewProp(t *testing.T) {
	charRepo := memrepo.NewCharacters(&domainchar.Character{
		ID:         10,
		Name:       "hero",
		Level:      10,
		Strength:   10,
		AttrPoints: 5,
		Ee:         "3",
	})
	charSvc := appchar.NewService(charRepo, zap.NewNop())
	h := NewHandler(charSvc, zap.NewNop())

	wire := &charStatWire{}
	conn := infrartmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(wire)
	ctx := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "10", Connection: conn}

	_, err := h.ChangeProperty(ctx, []interface{}{map[string]interface{}{"addStrength": "3"}})
	if err != nil {
		t.Fatal(err)
	}
	var upp, vp map[string]interface{}
	wire.mu.Lock()
	for _, c := range wire.calls {
		if c.method == "onUPP" && len(c.args) > 0 {
			if m, ok := c.args[0].(map[string]interface{}); ok {
				if p, ok := m["property"].(map[string]interface{}); ok {
					upp = p
				}
			}
		}
		if c.method == "onInitViewProp" && len(c.args) > 0 {
			if m, ok := c.args[0].(map[string]interface{}); ok {
				vp = m
			}
		}
	}
	wire.mu.Unlock()
	if upp == nil || vp == nil {
		t.Fatalf("missing callbacks: onUPP=%v onInitViewProp=%v", upp != nil, vp != nil)
	}
	if upp["finalStrength"] != vp["finalStrength"] {
		t.Fatalf("finalStrength mismatch: onUPP=%v onInitViewProp=%v", upp["finalStrength"], vp["finalStrength"])
	}
	if upp["attLastPoint"] != 2 || vp["attLastPoint"] != 2 {
		t.Fatalf("attLastPoint mismatch: onUPP=%v onInitViewProp=%v", upp["attLastPoint"], vp["attLastPoint"])
	}
}
