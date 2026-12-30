// A call that the gate forbids never reaches its handler and answers with nothing.
package rtmp

import (
	"testing"

	"go.uber.org/zap"
)

func TestForbiddenCallsDoNotReachTheHandler(t *testing.T) {
	d, calls := NewRPCDispatcher(zap.NewNop()), 0
	d.Register("newTrade", func(*RPCContext, []interface{}) (interface{}, error) { calls++; return "done", nil })
	conn := newTestConnection(t, d)
	if res, err := d.Dispatch(conn, "newTrade", nil); res != "done" || err != nil {
		t.Fatal(res, err)
	}
	closed := true
	d.SetForbids(func(ctx *RPCContext) bool { return closed && ctx.Method == "newTrade" && ctx.Connection == conn })
	if res, err := d.Dispatch(conn, "newTrade", nil); res != nil || err != nil || calls != 1 {
		t.Fatal(res, err, calls)
	}
	closed = false
	if res, _ := d.Dispatch(conn, "newTrade", nil); res != "done" || calls != 2 {
		t.Fatal(res, calls)
	}
}
