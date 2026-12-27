// FIX_81 harness: real handlers on database rows of Liệt Diễm, Lang Huyệt and Quỷ Hút Máu, with clicks on per-run NPC ids.
package npc_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"

	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
)

func loadFix81Data(t *testing.T, h *dtHarness) {
	t.Helper()
	raw, err := os.ReadFile("testdata/fix81_gamedata.json")
	if err != nil {
		t.Fatal(err)
	}
	var tables map[string][]json.RawMessage
	if err := json.Unmarshal(raw, &tables); err != nil {
		t.Fatal(err)
	}
	for name, rows := range tables {
		if err := h.gd.GetCache().LoadTable(name, rows); err != nil {
			t.Fatalf("load %s: %v", name, err)
		}
	}
}

func newFix81Trip(t *testing.T, startMap int, ids ...int64) *dungeonTrip {
	t.Helper()
	h := newDTHarness(t, ids, startMap)
	loadFix81Data(t, h)
	for _, id := range ids {
		h.charRepo.chars[id].Level = 120
		h.charRepo.chars[id].BagSlots = 60
	}
	h.itemSvc.SetGameDataManager(h.gd)
	h.itemSvc.SetCharacterRepository(h.charRepo)
	return &dungeonTrip{dtHarness: h, ids: ids}
}

func (d *dungeonTrip) standing(cid int64, npcID int) []dungeonrun.Spawn {
	var out []dungeonrun.Spawn
	for _, sp := range d.runSvc.SpawnsFor(cid, d.mapOf(cid)) {
		if sp.NPCID == npcID {
			out = append(out, sp)
		}
	}
	return out
}

func (d *dungeonTrip) stands(cid int64, npcID, want int) {
	d.t.Helper()
	if got := len(d.standing(cid, npcID)); got != want {
		d.t.Fatalf("npc %d: %d copies for player %d on map %d, want %d", npcID, got, cid, d.mapOf(cid), want)
	}
}

func (d *dungeonTrip) spawnID(cid int64, npcID int) int {
	d.t.Helper()
	copies := d.standing(cid, npcID)
	if len(copies) == 0 {
		d.t.Fatalf("npc %d is not standing for player %d on map %d; heard %v", npcID, cid, d.mapOf(cid), d.said(cid))
	}
	return copies[0].ID
}

func (d *dungeonTrip) openBattle(cid int64, npcID int) *combatdomain.Battle {
	d.t.Helper()
	res, _ := d.touch(cid, npcID).(map[string]interface{})
	id, _ := res["battleId"].(string)
	battle, err := d.bRepo.GetByID(id)
	if err != nil || battle == nil {
		d.t.Fatalf("npc %d: no battle in %v; heard %v", npcID, res, d.said(cid))
	}
	return battle
}

func (d *dungeonTrip) closeBattle(ids ...int64) {
	d.t.Helper()
	battle, err := d.combatSvc.GetPlayerBattle(ids[0])
	if err != nil || battle == nil {
		d.t.Fatalf("no battle to close: %v", err)
	}
	d.combatSvc.EndBattle(context.Background(), battle, combatdomain.SidePlayer)
	for _, id := range ids {
		if _, err := d.combatH.EndBattle(d.ctx(id), []interface{}{battle.ID}); err != nil {
			d.t.Fatal(err)
		}
	}
}

func (d *dungeonTrip) beat(npcIDs ...int) {
	d.t.Helper()
	for _, npcID := range npcIDs {
		d.fightAndFinish(d.t, d.ids[0], d.spawnID(d.ids[0], npcID), d.ids)
	}
}

func (d *dungeonTrip) beatAll(npcID, copies int) {
	d.t.Helper()
	d.stands(d.ids[0], npcID, copies)
	for range copies {
		d.beat(npcID)
	}
	d.stands(d.ids[0], npcID, 0)
}

func (d *dungeonTrip) touch(cid int64, npcID int) interface{} {
	d.t.Helper()
	return d.click(cid, d.spawnID(cid, npcID))
}

func (d *dungeonTrip) gate(npcID, toMap int) {
	d.t.Helper()
	d.touch(d.ids[0], npcID)
	d.at(toMap, d.ids...)
}

func (d *dungeonTrip) refusedThenDone(questID int, work func()) {
	d.t.Helper()
	leader := d.ids[0]
	d.seedActiveQuest(leader, questID)
	if flag, info := d.tryFinish(leader, questID); flag {
		d.t.Fatalf("quest %d paid out before any work: %v", questID, info)
	}
	work()
	d.finish(leader, questID)
}

func (d *dungeonTrip) tryFinish(cid int64, questID int) (bool, string) {
	d.t.Helper()
	res, err := d.questH.FinishQuest(d.ctx(cid), []interface{}{float64(questID)})
	if err != nil {
		d.t.Fatalf("finish %d: %v", questID, err)
	}
	m, _ := res.(map[string]interface{})
	return m["flag"] == true, fmt.Sprint(m["info"])
}

func (d *dungeonTrip) restart() {
	d.t.Helper()
	if _, err := d.runSvc.LoadActiveRuns(d.ctx(d.ids[0]).Context); err != nil {
		d.t.Fatal(err)
	}
}

func (d *dungeonTrip) npcCalls(cid int64, method string) map[string]int {
	out := map[string]int{}
	for _, args := range d.all(cid, method) {
		id := fmt.Sprint(args[0])
		if payload, ok := args[0].(map[string]interface{}); ok {
			id = fmt.Sprint(payload["id"])
		}
		out[id]++
	}
	return out
}

func (d *dungeonTrip) listed(cid int64) map[string]interface{} {
	d.t.Helper()
	if _, err := d.sceneH.CreateNpcs(d.ctx(cid), nil); err != nil {
		d.t.Fatal(err)
	}
	lists := d.all(cid, "onCreateNpcs")
	list, _ := lists[len(lists)-1][0].(map[string]interface{})
	return list
}

func (d *dungeonTrip) finalItems(cid int64, want map[int]int) {
	d.t.Helper()
	for tid, qty := range want {
		if got := d.countBagItem(cid, tid); got != qty {
			d.t.Fatalf("player %d has %d of %d, want %d; heard %v", cid, got, tid, qty, d.said(cid))
		}
	}
}

func rosters(t *testing.T, fn func(t *testing.T, ids ...int64)) {
	t.Run("một mình", func(t *testing.T) { fn(t, 1) })
	t.Run("ba người", func(t *testing.T) { fn(t, 1, 2, 3) })
}

func spawnKey(sp dungeonrun.Spawn) string { return strconv.Itoa(sp.ID) }
