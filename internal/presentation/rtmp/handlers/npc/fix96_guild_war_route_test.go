// The client's clickNpc and npcScript for Bang Hội Chiến and Đoạt Bảo Kỳ Binh reach their handlers.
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
	hunt := &hallProbe{}
	h.npcH.SetTreasureHunt(hunt)
	h.npcH.SetGuildWar(nil)
	for _, id := range []float64{47, 930000003} {
		if _, err := h.npcH.ClickNpc(h.ctx(1), []interface{}{id}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.npcH.NpcScript(h.ctx(1), []interface{}{"treasure_hunt_enter"}); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(hunt.seen); got != "[click 47 click 930000003 script treasure_hunt_enter]" {
		t.Fatal(got)
	}
	if got := fmt.Sprint(probe.seen); got != "[click 211 click 920000003 script guild_war_enter]" {
		t.Fatal(got)
	}
}
