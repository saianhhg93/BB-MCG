// FIX_31B handler tests verifying MonthWelfare and Groupon do not push mismatched callbacks.
package phase6events

import (
	"context"
	"sync"
	"testing"

	appp6e "mcgame-server/internal/application/phase6events"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type p6eFix31BTransport struct {
	mu      sync.Mutex
	methods []string
}

func (t *p6eFix31BTransport) WriteCommand(_ context.Context, m string, _ []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.methods = append(t.methods, m)
	return nil
}
func (t *p6eFix31BTransport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *p6eFix31BTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *p6eFix31BTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *p6eFix31BTransport) Kind() string                                        { return "mock" }
func (t *p6eFix31BTransport) Close() error                                        { return nil }

func TestFIX31B_HandlerNoMismatchedPushes(t *testing.T) {
	svc := appp6e.NewService(nil, nil, nil, nil, nil, zap.NewNop())
	h := NewHandler(svc)

	for _, ws := range []bool{false, true} {
		tr := &p6eFix31BTransport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetTransport(tr)
		conn.SetCharacter("10")
		conn.SetSceneInfo(1, 10)
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "10", Connection: conn}

		if _, err := h.InitMonthWelfarePanelData(ctx, nil); err != nil {
			t.Fatalf("ws=%v InitMonthWelfarePanelData err=%v", ws, err)
		}
		for _, m := range tr.methods {
			if m == "onGetMonthlyWelfare" {
				t.Fatalf("ws=%v InitMonthWelfarePanelData must not emit onGetMonthlyWelfare", ws)
			}
		}

		res, err := h.GetGrouponInfo(ctx, nil)
		if err != nil {
			t.Fatalf("ws=%v GetGrouponInfo err=%v", ws, err)
		}
		out, ok := res.(map[string]interface{})
		if !ok || out["ocid"] != "10" || out["cf"] != 1 || out["conf"] == nil || out["stat"] == nil {
			t.Fatalf("ws=%v unexpected GetGrouponInfo response: %#v", ws, res)
		}
		for _, m := range tr.methods {
			if m == "updateGrouponConf" || m == "updateGrouponStat" {
				t.Fatalf("ws=%v GetGrouponInfo must not push %s", ws, m)
			}
		}

		if _, err := h.InitTreasureBowl(ctx, nil); err != nil {
			t.Fatalf("ws=%v InitTreasureBowl err=%v", ws, err)
		}
		for _, m := range tr.methods {
			if m == "onFreshCharTreasureBowl" {
				t.Fatalf("ws=%v InitTreasureBowl must not push onFreshCharTreasureBowl", ws)
			}
		}
	}
}
