// Tests that the dashboard switch closes the marriage requests and opens them again without a restart.
package marriage

import (
	"testing"

	"mcgame-server/internal/infrastructure/rtmp"
)

func TestMarriageSwitch(t *testing.T) {
	open, calls := false, 0
	h := &Handler{}
	h.SetSwitch(func() bool { return open })
	call := h.whenOpen(func(*rtmp.RPCContext, []interface{}) (interface{}, error) {
		calls++
		return true, nil
	}, false)
	if got, err := call(&rtmp.RPCContext{}, nil); got != false || err != nil || calls != 0 {
		t.Fatalf("closed: got %v err %v calls %d", got, err, calls)
	}
	open = true
	if got, _ := call(&rtmp.RPCContext{}, nil); got != true || calls != 1 {
		t.Fatalf("open: got %v calls %d", got, calls)
	}
}
