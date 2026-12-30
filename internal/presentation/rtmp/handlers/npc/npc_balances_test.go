// FIX_107: NPCs show the real balances, and no listed menu entry answers with a placeholder.
package npc_test

import (
	"context"
	"strings"
	"testing"
)

type fakeActivityPoints int64

func (f fakeActivityPoints) GetState(context.Context, int64) (map[string]interface{}, error) {
	return map[string]interface{}{"act": int64(f)}, nil
}

func TestNPCBalancesAreReal(t *testing.T) {
	d, _ := newKhongGianTrip(t, 9, 1)
	d.charRepo.chars[1].Spirituality = "37"
	d.charRepo.chars[1].ThreePvpPoint = 12
	d.npcH.SetActivityPoints(fakeActivityPoints(85))
	for script, want := range map[string]string{"view_spirit_points": "37", "battlefield_view_rewards": "12", "view_activity_points": "85"} {
		before := len(d.all(1, "a"))
		d.script(1, script)
		got := d.all(1, "a")
		if len(got) != before+1 || !strings.Contains(got[before][0].(string), want) {
			t.Fatalf("%s: got %+v, want a text with %s", script, got, want)
		}
	}
}

func TestListedMenuEntriesHaveNoPlaceholder(t *testing.T) {
	for _, npcID := range []int{186, 434, 929, 937, 1502, 1666, 1759, 1860, 2351} {
		d, _ := newKhongGianTrip(t, 9, 1)
		d.click(1, npcID)
		_, opts := d.menu(1)
		if len(opts) == 0 {
			t.Fatalf("NPC %d lists nothing", npcID)
		}
		for _, call := range d.all(1, "onList") {
			for _, o := range call[3].([]map[string]interface{}) {
				if fn := o["func"].(string); !strings.HasPrefix(fn, "quy_hut_mau_") || strings.HasPrefix(fn, "quy_hut_mau_auto") {
					d.script(1, fn)
				}
			}
		}
		for _, cb := range []string{"onNpcMsg", "a", "onSystemSay"} {
			for _, msg := range d.all(1, cb) {
				if text, _ := msg[len(msg)-1].(string); strings.Contains(text, "đang phát triển") {
					t.Fatalf("NPC %d answers with a placeholder", npcID)
				}
			}
		}
	}
}
