// Regression test ensuring setWingHide and setDressHide are not suppressed on WS and use 50ms rate limit.
package rtmp

import (
	"testing"
	"time"
)

func TestSetWingAndDressHideWSAndRateLimit(t *testing.T) {
	wsSession := &SessionContext{Protocol: "ws"}
	d := NewRPCDispatcher(nil)
	for _, method := range []string{"setWingHide", "setDressHide"} {
		if shouldSuppressWSResult(wsSession, method) {
			t.Fatalf("%s must NOT be in wsNotifyOnlyRPCList", method)
		}
		if got := d.rateLimits[method]; got != 50*time.Millisecond {
			t.Fatalf("%s rate limit = %v, want 50ms", method, got)
		}
		conn := &Connection{ID: 1, session: &SessionContext{RateLimits: map[string]time.Time{}}}
		if err := d.checkRateLimit(conn, method); err != nil {
			t.Fatalf("%s first call rejected: %v", method, err)
		}
		time.Sleep(60 * time.Millisecond)
		if err := d.checkRateLimit(conn, method); err != nil {
			t.Fatalf("%s second call after 60ms rejected: %v", method, err)
		}
	}
}
