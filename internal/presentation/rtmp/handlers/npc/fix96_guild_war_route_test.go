// The client's clickNpc and npcScript for Bang Hội Chiến reach the war handler.
package npc_test

import (
	"fmt"
	"testing"
)

func TestFix96_NPCRequestsReachTheWar(t *testing.T) {
	h, probe := newDTHarness(t, []int64{1}, 9), &hallProbe{}
	h.npcH.SetGuildWar(probe)
	for _, id := range []float64{211, 920000003} {
		if _, err := h.npcH.ClickNpc(h.ctx(1), []interface{}{id}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.npcH.NpcScript(h.ctx(1), []interface{}{"guild_war_enter"}); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(probe.seen); got != "[click 211 click 920000003 script guild_war_enter]" {
		t.Fatal(got)
	}
}
