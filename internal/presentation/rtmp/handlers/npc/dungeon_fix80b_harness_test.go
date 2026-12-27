// FIX_80B harness: real handlers on real game data rows for Lục Tiên Cảnh, Mê Huyễn Động, and Thám Hiểm Di Tích.
package npc_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
)

type dungeonTrip struct {
	*dtHarness
	ids []int64
}

func newDungeonTrip(t *testing.T, startMap int, ids ...int64) *dungeonTrip {
	t.Helper()
	h := newDTHarness(t, ids, startMap)
	raw, err := os.ReadFile("testdata/fix80b_gamedata.json")
	if err != nil {
		t.Fatal(err)
	}
	var tables map[string][]json.RawMessage
	if err := json.Unmarshal(raw, &tables); err != nil {
		t.Fatal(err)
	}
	tables[models.TableAnswer] = []json.RawMessage{
		json.RawMessage(`{"id":1,"t":"Thiếu phương án?","a":"x","b":"y","c":"","d":"z","r":"A"}`),
		json.RawMessage(`{"id":2,"t":"Đáp án lạ?","a":"x","b":"y","c":"w","d":"z","r":"E"}`),
		json.RawMessage(`{"id":3,"t":"Một cộng hai bằng mấy?","a":"một","b":"hai","c":"ba","d":"bốn","r":"c"}`),
	}
	for name, rows := range tables {
		if err := h.gd.GetCache().LoadTable(name, rows); err != nil {
			t.Fatalf("load %s: %v", name, err)
		}
	}
	for _, id := range ids {
		h.charRepo.chars[id].Level = 80
		h.charRepo.chars[id].BagSlots = 60
	}
	h.itemSvc.SetGameDataManager(h.gd)
	h.itemSvc.SetCharacterRepository(h.charRepo)
	return &dungeonTrip{dtHarness: h, ids: ids}
}

func (d *dungeonTrip) give(cid int64, tid, qty int) {
	d.t.Helper()
	if _, err := d.itemSvc.AddItemToSlot(context.Background(), cid, tid, domainitem.ItemTypeConsumable, qty, false, domainitem.SlotTypeBag); err != nil {
		d.t.Fatalf("give %d x%d: %v", tid, qty, err)
	}
}

func (d *dungeonTrip) script(cid int64, fn string) {
	d.t.Helper()
	if _, err := d.npcH.NpcScript(d.ctx(cid), []interface{}{fn}); err != nil {
		d.t.Fatalf("script %s: %v", fn, err)
	}
}

func (d *dungeonTrip) click(cid int64, npcID int) interface{} {
	d.t.Helper()
	res, err := d.npcH.ClickNpc(d.ctx(cid), []interface{}{float64(npcID)})
	if err != nil {
		d.t.Fatalf("click %d: %v", npcID, err)
	}
	return res
}

func (d *dungeonTrip) startsBattle(cid int64, npcID int) bool {
	d.t.Helper()
	res, _ := d.click(cid, npcID).(map[string]interface{})
	return res["success"] == true
}

func (d *dungeonTrip) enter(key string, ticket int) *dungeonrun.Run {
	d.t.Helper()
	for _, id := range d.ids {
		d.give(id, ticket, 1)
	}
	d.script(d.ids[0], "inst_door_enter_"+key)
	run, ok := d.runSvc.ActiveRunForChar(d.ids[0])
	if !ok {
		d.t.Fatalf("no run after entering %s: %v", key, d.said(d.ids[0]))
	}
	for _, id := range d.ids {
		if d.countBagItem(id, ticket) != 0 {
			d.t.Fatalf("player %d kept the ticket", id)
		}
	}
	return run
}

func (d *dungeonTrip) mapOf(cid int64) int {
	m, _ := d.conns[cid].GetSceneInfo()
	return m
}

func (d *dungeonTrip) at(want int, ids ...int64) {
	d.t.Helper()
	for _, id := range ids {
		if got := d.mapOf(id); got != want {
			d.t.Fatalf("player %d on map %d, want %d; heard %v", id, got, want, d.said(id))
		}
	}
}

func (d *dungeonTrip) all(cid int64, method string) [][]interface{} {
	spy := d.spies[cid]
	spy.mu.Lock()
	defer spy.mu.Unlock()
	var out [][]interface{}
	for _, m := range spy.msgs {
		if m.method == method {
			out = append(out, m.args)
		}
	}
	return out
}

func (d *dungeonTrip) said(cid int64) []string {
	var out []string
	for _, args := range append(d.all(cid, "onSystemMidMsg"), d.all(cid, "onNpcMsg")...) {
		out = append(out, fmt.Sprint(args[len(args)-1]))
	}
	return out
}

func (d *dungeonTrip) heard(cid int64, part string) bool {
	return slices.ContainsFunc(d.said(cid), func(s string) bool { return strings.Contains(s, part) })
}

func (d *dungeonTrip) menu(cid int64) (string, []map[string]interface{}) {
	d.t.Helper()
	lists := d.all(cid, "onList")
	if len(lists) == 0 {
		d.t.Fatalf("player %d got no onList; heard %v", cid, d.said(cid))
	}
	last := lists[len(lists)-1]
	return fmt.Sprint(last[2]), last[3].([]map[string]interface{})
}

func (d *dungeonTrip) pick(cid int64, label string) {
	d.t.Helper()
	_, options := d.menu(cid)
	for _, o := range options {
		if strings.Contains(o["label"].(string), label) {
			d.script(cid, o["func"].(string))
			return
		}
	}
	d.t.Fatalf("no option %q in %v", label, options)
}

func (d *dungeonTrip) finish(cid int64, qid int) {
	d.t.Helper()
	res, err := d.questH.FinishQuest(d.ctx(cid), []interface{}{float64(qid)})
	if m, _ := res.(map[string]interface{}); err != nil || m["flag"] != true {
		d.t.Fatalf("finish %d: %v %v", qid, res, err)
	}
}

func (d *dungeonTrip) take(cid int64, qid, npcID int) {
	d.t.Helper()
	res, err := d.questH.TakeQuest(d.ctx(cid), []interface{}{float64(qid), float64(npcID)})
	if m, _ := res.(map[string]interface{}); err != nil || m["flag"] == false {
		d.t.Fatalf("take %d: %v %v", qid, res, err)
	}
}

func (d *dungeonTrip) completed(cid int64, quests ...int) {
	for _, qid := range quests {
		_ = d.questRepo.RecordHistory(context.Background(), &domainquest.QuestHistory{CharacterID: cid, QuestID: qid})
	}
}

func (d *dungeonTrip) sees(cid int64, npcID int) bool {
	_, hidden := d.runSvc.HiddenNPCs(cid, d.mapOf(cid))[npcID]
	return !hidden
}

func (d *dungeonTrip) moneyBind(cid int64) int64 {
	ch, err := d.charSvc.GetByID(context.Background(), cid)
	if err != nil {
		d.t.Fatal(err)
	}
	return ch.MoneyBind
}

func (d *dungeonTrip) bagHasRoom(cid int64) bool {
	return d.itemSvc.OpenLedger(cid).Room(context.Background(), appitem.BagGrant{TemplateID: 6099, ItemType: domainitem.ItemTypeConsumable, Count: 1}) == nil
}
