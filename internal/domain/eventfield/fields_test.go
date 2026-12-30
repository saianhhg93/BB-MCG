// Every event map is closed to outsiders, and no ordinary map is.
package eventfield

import "testing"

func TestSealed(t *testing.T) {
	for mapID, want := range map[int]bool{54: true, 60: true, 78: true, 101: true, 535: true, 557: true, 9: false, 30: false, 534: false, 558: false} {
		if Sealed(mapID) != want {
			t.Fatalf("map %d", mapID)
		}
	}
}
