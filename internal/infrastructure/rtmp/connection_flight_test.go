// FIX_115 Part C tests: concurrent read/write safety of the connection flight state flag.
package rtmp

import (
	"sync"
	"testing"
)

func TestFix115_ConnectionFlightFlagConcurrent(t *testing.T) {
	conn := NewConnection(1, nil, nil, nil)
	if conn.IsFlying() {
		t.Fatalf("new connection must start grounded")
	}
	conn.SetFlying(true)
	if !conn.IsFlying() {
		t.Fatalf("expected IsFlying true after SetFlying(true)")
	}
	conn.SetFlying(false)
	if conn.IsFlying() {
		t.Fatalf("expected IsFlying false after SetFlying(false)")
	}

	var nilConn *Connection
	if nilConn.IsFlying() {
		t.Fatalf("nil connection must report grounded")
	}
	nilConn.SetFlying(true)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func(v bool) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				conn.SetFlying(v && j%2 == 0)
			}
		}(i%2 == 0)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_ = conn.IsFlying()
			}
		}()
	}
	wg.Wait()
}

func TestFix115_R4_SetSceneInfoHookBehaviorAndNoDeadlock(t *testing.T) {
	conn := NewConnection(1, nil, nil, nil)
	var calls [][2]int
	conn.SetOnMapChangeCallback(func(c *Connection, charID int64, oldMapID, newMapID int) {
		calls = append(calls, [2]int{oldMapID, newMapID})
		if newMapID == 10 {
			c.SetFlying(false)
		}
	})

	conn.SetSceneInfo(32, 100)
	if len(calls) != 0 {
		t.Fatalf("first entry 0->32 must not trigger mapChange hook, got %v", calls)
	}
	conn.SetFlying(true)

	conn.SetSceneInfo(32, 100)
	if len(calls) != 0 {
		t.Fatalf("same map 32->32 must not trigger mapChange hook, got %v", calls)
	}

	conn.SetSceneInfo(10, 100)
	if len(calls) != 1 || calls[0] != [2]int{32, 10} {
		t.Fatalf("expected 32->10 hook call, got %v", calls)
	}
	if conn.IsFlying() {
		t.Fatalf("hook must be able to call SetFlying(false) without deadlock")
	}

	conn.SetSceneInfo(0, 0)
	if len(calls) != 1 {
		t.Fatalf("leaving to 0 (BackToCharSelect) must not trigger mapChange hook, got %v", calls)
	}
}
