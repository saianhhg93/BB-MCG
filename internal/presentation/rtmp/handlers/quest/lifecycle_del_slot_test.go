// Regression test ensuring FinishQuest pushes onDelCharactorSlot with 2 args (itemID, sid).
package quest

import (
	"context"
	"testing"

	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap/zaptest"
)

type delSlotCall struct {
	method string
	args   []interface{}
}

type delSlotTransport struct {
	calls []delSlotCall
}

func (t *delSlotTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.calls = append(t.calls, delSlotCall{method: method, args: args})
	return nil
}
func (t *delSlotTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *delSlotTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *delSlotTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *delSlotTransport) Kind() string                                          { return "test" }
func (t *delSlotTransport) Close() error                                          { return nil }

func TestFinishQuest_OnDelCharactorSlotSendsTwoArgs(t *testing.T) {
	tr := &delSlotTransport{}
	conn := infrartmp.NewConnection(1, nil, nil, zaptest.NewLogger(t))
	conn.SetTransport(tr)
	ctx := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn}

	consumed := []map[string]interface{}{
		{"deleted": true, "id": int64(77), "sid": 2198},
		{"deleted": true, "sid": 2199},
	}
	sendConsumedItemCallbacks(ctx, consumed)

	if len(tr.calls) != 1 {
		t.Fatalf("expected 1 valid callback, got %d (%+v)", len(tr.calls), tr.calls)
	}
	call := tr.calls[0]
	if call.method != "onDelCharactorSlot" || len(call.args) != 2 {
		t.Fatalf("expected onDelCharactorSlot with 2 args, got %s %+v", call.method, call.args)
	}
	if call.args[0] != float64(77) || call.args[1] != float64(2198) {
		t.Fatalf("unexpected onDelCharactorSlot args: %+v", call.args)
	}
}
