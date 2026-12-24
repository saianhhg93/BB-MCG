// FIX_45: slot callbacks after a fusion. Both transports receive the same calls: one delete per sub wing,
// then the refreshed main wing, or the restored sub wings when storage failed.
package wing

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appwing "mcgame-server/internal/application/wing"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type fusionCall struct {
	method string
	args   []interface{}
}

type fusionTransport struct {
	kind  string
	calls []fusionCall
}

func (f *fusionTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	f.calls = append(f.calls, fusionCall{method, args})
	return nil
}
func (f *fusionTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return f.WriteCommand(ctx, method, args)
}
func (f *fusionTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (f *fusionTransport) WriteError(context.Context, int64, error) error        { return nil }
func (f *fusionTransport) Kind() string                                          { return f.kind }
func (f *fusionTransport) Close() error                                          { return nil }

func TestFix45_FusionPushesEverySlot(t *testing.T) {
	main := &domainitem.Item{ID: 1, CharacterID: 30, TemplateID: 8001, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, StackCount: 1}
	removed := []appwing.RemovedWing{{ID: 2, SID: 102}, {ID: 3, SID: 103}, {ID: 4, SID: 104}, {ID: 5, SID: 105}}
	for _, protocol := range []string{"rtmp", "ws"} {
		for _, success := range []bool{true, false} {
			out := &fusionTransport{kind: protocol}
			conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
			conn.GetSession().Protocol = protocol
			conn.SetTransport(out)
			svc := appwing.NewService(nil, nil, appitem.NewService(nil, zap.NewNop()), nil, zap.NewNop())
			h := NewHandler(svc, nil, zap.NewNop())
			h.pushFusionSlots(conn, &appwing.FusionOutcome{Response: map[string]interface{}{"f": success}, Main: main, Removed: removed})
			if len(out.calls) != 5 {
				t.Fatalf("%s: calls %+v", protocol, out.calls)
			}
			for i, sub := range removed {
				call := out.calls[i]
				if call.method != "onDelCharactorSlot" || call.args[0] != float64(sub.ID) || call.args[1] != float64(sub.SID) {
					t.Fatalf("%s: call %d = %+v", protocol, i, call)
				}
			}
			if out.calls[4].method != "onChangeEquiptInst" {
				t.Fatalf("%s: main wing pushed with %s", protocol, out.calls[4].method)
			}
		}
	}
}
