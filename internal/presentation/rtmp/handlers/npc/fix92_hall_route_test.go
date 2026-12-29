// The client's clickNpc and npcScript for Chu Ma Điện reach the hall handler, and nobody walks into the hall by ToMovable.
package npc_test

import (
	"fmt"
	"testing"

	infrartmp "mcgame-server/internal/infrastructure/rtmp"
)

type hallProbe struct{ seen []string }

func (p *hallProbe) Click(_ *infrartmp.RPCContext, _ int64, npcID int) bool {
	p.seen = append(p.seen, fmt.Sprint("click ", npcID))
	return true
}

func (p *hallProbe) Script(_ *infrartmp.RPCContext, _ int64, funcID string) bool {
	p.seen = append(p.seen, "script "+funcID)
	return true
}

func TestFix92_NPCRequestsReachTheHall(t *testing.T) {
	h, probe := newDTHarness(t, []int64{1}, 61), &hallProbe{}
	h.npcH.SetDemonHall(probe)
	for _, id := range []float64{1776, 910000009} {
		if _, err := h.npcH.ClickNpc(h.ctx(1), []interface{}{id}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.npcH.NpcScript(h.ctx(1), []interface{}{"chu_ma_dien_enter_1776"}); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(probe.seen); got != "[click 1776 click 910000009 script chu_ma_dien_enter_1776]" {
		t.Fatal(got)
	}
}
