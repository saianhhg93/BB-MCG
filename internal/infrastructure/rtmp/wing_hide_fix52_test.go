// Regression test ensuring setWingHide is not suppressed on WebSocket sessions and uses 400ms rate limit.
package rtmp

import (
	"testing"
	"time"
)

func TestSetWingHideWSAndRateLimit(t *testing.T) {
	wsSession := &SessionContext{Protocol: "ws"}
	if shouldSuppressWSResult(wsSession, "setWingHide") {
		t.Fatal("setWingHide must NOT be in wsNotifyOnlyRPCList")
	}
	d := NewRPCDispatcher(nil)
	if got := d.rateLimits["setWingHide"]; got != 400*time.Millisecond {
		t.Fatalf("setWingHide rate limit = %v, want 400ms", got)
	}
}
