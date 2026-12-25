// FIX_57: Flash adds the NPCs of onCreateNpcs to the map, so only the ones that just appeared may be sent to it.
package scene

import "testing"

func TestFix57_OnlyRevealedNPCsForFlash(t *testing.T) {
	list := map[string]interface{}{"2486": 1, "2487": 2}
	got := onlyRevealed(list, map[int]struct{}{2487: {}, 9: {}})
	if len(got) != 1 || got["2487"] != 2 {
		t.Fatalf("got %v", got)
	}
}
