// The owner of a pet is only sent for the viewer's own pets, and the stored replay stays as it is. A newer replay
// replaces the rounds of the one before it.
package petarena

import (
	"testing"
	"time"
)

func TestReplayStartHidesAbsentOwners(t *testing.T) {
	stored := map[string]interface{}{"guest": false, "cList": map[string]interface{}{
		"0":  map[string]interface{}{"id": 1, "cid": int64(15)},
		"10": map[string]interface{}{"id": 2, "cid": int64(12)},
	}}
	units := replayStart(stored, 12)["cList"].(map[string]interface{})
	if _, sent := units["0"].(map[string]interface{})["cid"]; sent {
		t.Fatal("the owner of an opponent's pet was sent")
	}
	if got := units["10"].(map[string]interface{})["cid"]; got != int64(12) {
		t.Fatalf("own pet lost its owner: %v", got)
	}
	if got := stored["cList"].(map[string]interface{})["0"].(map[string]interface{})["cid"]; got != int64(15) {
		t.Fatalf("the stored replay changed: %v", got)
	}
}

func TestReplayQueueKeepsTheNewest(t *testing.T) {
	queue := replayQueue{delay: 30 * time.Millisecond}
	sent := make(chan string, 2)
	queue.schedule(12, func() { sent <- "first" })
	queue.schedule(12, func() { sent <- "second" })
	if got := <-sent; got != "second" {
		t.Fatalf("sent %q", got)
	}
	select {
	case got := <-sent:
		t.Fatalf("also sent %q", got)
	case <-time.After(60 * time.Millisecond):
	}
}
