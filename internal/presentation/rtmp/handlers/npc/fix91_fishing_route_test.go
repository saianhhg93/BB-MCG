// The client's clickNpc, npcScript and quitGathering reach the fishing contest before any older handler of the same NPC.
package npc_test

import (
	"fmt"
	"testing"

	infrartmp "mcgame-server/internal/infrastructure/rtmp"
)

type contestProbe struct{ seen []string }

func (p *contestProbe) Click(_ *infrartmp.RPCContext, _ int64, npcID int) bool {
	p.seen = append(p.seen, fmt.Sprint("click ", npcID))
	return true
}

func (p *contestProbe) Script(_ *infrartmp.RPCContext, _ int64, funcID string) bool {
	p.seen = append(p.seen, "script "+funcID)
	return true
}

func (p *contestProbe) Cancel(*infrartmp.Connection) bool {
	p.seen = append(p.seen, "cancel")
	return true
}

func TestFix91_NPCRequestsReachTheContest(t *testing.T) {
	h, probe := newDTHarness(t, []int64{1}, 102), &contestProbe{}
	h.npcH.SetFishingContest(probe)
	ctx := h.ctx(1)
	if _, err := h.npcH.ClickNpc(ctx, []interface{}{float64(1573)}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.npcH.NpcScript(ctx, []interface{}{"fishing_enter"}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.npcH.QuitGatheringClinet(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(probe.seen); got != "[click 1573 script fishing_enter cancel]" {
		t.Fatal(got)
	}
}
