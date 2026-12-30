// Tests that the dashboard switch refuses open PK before anything else is looked up.
package pk

import (
	"testing"

	"mcgame-server/internal/infrastructure/rtmp"
)

func TestOpenPKSwitch(t *testing.T) {
	h := &Handler{}
	if h.openPKClosed(&rtmp.RPCContext{}) {
		t.Fatal("closed without a switch")
	}
	h.SetOpenPKSwitch(func() bool { return false })
	got, err := h.PKInvite(&rtmp.RPCContext{}, []interface{}{float64(2)})
	reply, ok := got.(map[string]interface{})
	if err != nil || !ok || reply["blocked"] != "pk_closed" {
		t.Fatalf("PKInvite = %v, %v", got, err)
	}
}
