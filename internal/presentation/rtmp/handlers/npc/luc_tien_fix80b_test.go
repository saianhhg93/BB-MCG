// FIX_80B part B: gates, random floor 2 gate, examiners, flowers, fake leaders, and both witches of Lục Tiên Cảnh.
package npc_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"mcgame-server/internal/application/dungeonrun"
)

const lucTienTicket = 1973

var lucTienFloor2Gates = []int{970, 972, 994, 995, 1038}

func newLucTien(t *testing.T, ids ...int64) *dungeonTrip {
	d := newDungeonTrip(t, 35, ids...)
	d.enter("luc_tien_canh", lucTienTicket)
	d.at(505, ids...)
	return d
}

func (d *dungeonTrip) correctGate(cid int64) int {
	run, _ := d.runSvc.ActiveRunForChar(cid)
	return run.Progress.CorrectGates["luc_tien_floor_2"]
}

func TestLucTien_MissingTicketTakesNoTicket(t *testing.T) {
	d := newDungeonTrip(t, 35, 1, 2)
	d.give(1, lucTienTicket, 1)
	d.script(1, "inst_door_enter_luc_tien_canh")
	if _, ok := d.runSvc.ActiveRunForChar(1); ok || d.countBagItem(1, lucTienTicket) != 1 {
		t.Fatalf("entered or lost the ticket: %d", d.countBagItem(1, lucTienTicket))
	}
	d.at(35, 1, 2)
}

func TestLucTien_GatesWaitForLeaderQuests(t *testing.T) {
	d := newLucTien(t, 1, 2)
	d.completed(2, 3813)
	d.click(1, 968)
	d.at(505, 1, 2)
	d.completed(1, 3813)
	d.click(1, 968)
	d.at(506, 1, 2)
	d.completed(1, 3814)
	d.click(1, d.correctGate(1))
	d.at(507, 1, 2)
	d.click(1, 1039)
	d.at(507, 1, 2)
	d.completed(1, 3816)
	d.click(1, 1039)
	d.at(508, 1, 2)
	d.click(1, 819)
	d.at(508, 1, 2)
	d.completed(1, 3817)
	d.click(1, 819)
	d.at(509, 1, 2)
	d.click(1, 968)
	d.at(509, 1, 2)
}

func TestLucTien_OneRandomGateAndItSurvivesReload(t *testing.T) {
	d := newLucTien(t, 1, 2)
	d.completed(1, 3813)
	d.click(1, 968)
	d.click(1, 970)
	d.at(506, 1, 2)
	d.completed(1, 3814)
	want := d.correctGate(1)

	reloaded := dungeonrun.NewService(d.runRepo)
	if _, err := reloaded.LoadActiveRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	d.npcH.SetDungeonRunService(reloaded)
	for _, gate := range lucTienFloor2Gates {
		if gate == want {
			continue
		}
		before := len(d.all(2, "onSceneEnter"))
		d.click(1, gate)
		d.at(506, 1, 2)
		if len(d.all(2, "onSceneEnter")) != before+1 {
			t.Fatalf("gate %d did not send member 2 back with the leader", gate)
		}
	}
	d.click(1, want)
	d.at(507, 1, 2)
}

func TestLucTien_KeyOpensAnyFloor2Gate(t *testing.T) {
	d := newLucTien(t, 1)
	d.completed(1, 3813)
	d.click(1, 968)
	wrong := 970
	if d.correctGate(1) == wrong {
		wrong = 972
	}
	d.script(1, fmt.Sprintf("dungeon_key_%d", wrong))
	d.at(506, 1)
	d.give(1, 1996, 1)
	d.click(1, wrong)
	d.at(506, 1)
	d.pick(1, "Dùng")
	d.at(507, 1)
	if d.countBagItem(1, 1996) != 0 {
		t.Fatal("key not taken")
	}
}

func (d *dungeonTrip) onFloor(mapID int) {
	d.t.Helper()
	for _, id := range d.ids {
		from := d.mapOf(id)
		d.conns[id].SetSceneInfo(mapID, id)
		d.sceneMgr.MoveToScene(1, from, mapID, d.conns[id])
	}
}

func (d *dungeonTrip) answer(cid int64, choice int) string {
	d.t.Helper()
	_, options := d.menu(cid)
	fn := options[choice]["func"].(string)
	d.script(cid, fn)
	return fn
}

func TestLucTien_ExaminerRewardsOnceAndKeepsAnswerSecret(t *testing.T) {
	d := newLucTien(t, 1)
	d.onFloor(507)
	d.click(1, 973)
	if len(d.all(1, "onList")) != 0 {
		t.Fatal("asked a player without the quest")
	}
	d.seedActiveQuest(1, 3816)
	d.click(1, 973)
	text, options := d.menu(1)
	if len(options) != 4 || !strings.Contains(text, "Một cộng hai") {
		t.Fatalf("question %q options %v", text, options)
	}
	base := ""
	for i, o := range options {
		if len(o) != 2 {
			t.Fatalf("option leaks extra fields: %v", o)
		}
		fn := o["func"].(string)
		cut := strings.LastIndex(fn, "_")
		if base == "" {
			base = fn[:cut]
		}
		if fn[:cut] != base || fn[cut+1:] != fmt.Sprint(i) {
			t.Fatalf("option codes differ by more than the index: %v", options)
		}
	}
	d.script(1, base+"_9")
	d.script(1, "dungeon_quiz_973_1_2")
	if d.countBagItem(1, 1984) != 0 {
		t.Fatal("odd codes were rewarded")
	}
	old := d.answer(1, 0)
	if d.countBagItem(1, 1984) != 0 || len(d.all(1, "onList")) != 2 {
		t.Fatal("a wrong answer must bring another question and no shells")
	}
	d.script(1, strings.TrimSuffix(old, "_0")+"_2")
	if d.countBagItem(1, 1984) != 0 {
		t.Fatal("an answered question was answered again")
	}
	right := d.answer(1, 2)
	d.script(1, right)
	if got := d.countBagItem(1, 1984); got != 2 {
		t.Fatalf("shells %d, want 2", got)
	}
	d.click(1, 973)
	if len(d.all(1, "onList")) != 2 {
		t.Fatal("examiner 973 asked again after rewarding")
	}
	for _, npcID := range []int{996, 997, 1002, 1003} {
		d.click(1, npcID)
		d.answer(1, 2)
	}
	if got := d.countBagItem(1, 1984); got != 10 {
		t.Fatalf("shells %d, want 10", got)
	}
	d.dropAll(1, 1984)
	d.click(1, 973)
	d.answer(1, 2)
	if got := d.countBagItem(1, 1984); got != 2 {
		t.Fatalf("lost shells cannot be earned again: %d", got)
	}
}

func (d *dungeonTrip) dropAll(cid int64, tid int) {
	d.t.Helper()
	items, _ := d.itemSvc.GetInventory(context.Background(), cid)
	for _, it := range items {
		if it.TemplateID == tid {
			if _, _, err := d.itemSvc.ConsumeItemStackByID(context.Background(), cid, it.ID, it.StackCount); err != nil {
				d.t.Fatal(err)
			}
		}
	}
}

func TestLucTien_TenFlowersGiveTenClovers(t *testing.T) {
	d := newLucTien(t, 1)
	d.onFloor(508)
	flowers := []int{976, 978, 979, 980, 982, 998, 1004, 1005, 1045, 1046}
	d.click(1, 976)
	if d.countBagItem(1, 1985) != 0 {
		t.Fatal("picked without the quest")
	}
	d.seedActiveQuest(1, 3817)
	for i, npcID := range flowers {
		d.click(1, npcID)
		d.click(1, npcID)
		if got := d.countBagItem(1, 1985); got != i+1 {
			t.Fatalf("after flower %d: %d clovers", npcID, got)
		}
		if res, err := d.npcH.OnProductReady(d.ctx(1), []interface{}{map[string]interface{}{"npcId": float64(npcID), "gloveId": float64(1)}}); err != nil || res != "e" {
			t.Fatalf("OnProductReady(%d) = %v %v", npcID, res, err)
		}
	}
	d.click(1, 976)
	items, _ := d.itemSvc.GetInventory(context.Background(), 1)
	for _, it := range items {
		if it.TemplateID != 1985 {
			t.Fatalf("unexpected item %d", it.TemplateID)
		}
	}
	if d.countBagItem(1, 1985) != 10 {
		t.Fatalf("clovers %d", d.countBagItem(1, 1985))
	}
	d.dropAll(1, 1985)
	d.click(1, 976)
	if d.countBagItem(1, 1985) != 1 {
		t.Fatal("lost clovers cannot be picked again")
	}
}

func TestLucTien_FakeLeaderMovesOnlyTheClicker(t *testing.T) {
	d := newLucTien(t, 1, 2)
	d.onFloor(509)
	d.click(1, 993)
	if m := d.mapOf(1); m < 505 || m > 508 {
		t.Fatalf("leader on map %d", m)
	}
	d.at(509, 2)
	if _, ok := d.runSvc.ActiveRunForChar(1); !ok || len(d.all(1, "onCreateBattle"))+len(d.all(2, "onCreateBattle")) != 0 {
		t.Fatal("the clicker left the run or a battle began")
	}
}

func TestLucTien_SecretWitchChain(t *testing.T) {
	d := newLucTien(t, 1)
	if d.startsBattle(1, 967) {
		t.Fatal("fought the witch before anyone took 3818")
	}
	d.give(1, 1998, 1)
	d.take(1, 3818, 967)
	d.fightAndFinish(t, 1, 967, []int64{1})
	d.finish(1, 3818)
	if d.countBagItem(1, 1977) != 1 {
		t.Fatalf("rose count %d", d.countBagItem(1, 1977))
	}
	if d.startsBattle(1, 967) {
		t.Fatal("the witch can be beaten again with nobody needing it")
	}
}

func TestLucTien_LeaderQuestMenuFightAndDailyReward(t *testing.T) {
	d := newLucTien(t, 1, 2)
	d.onFloor(509)
	if d.startsBattle(1, 984) {
		t.Fatal("fought 984 without 3821")
	}
	d.completed(1, 3820)
	d.click(1, 984)
	if len(d.all(1, "npcFuncInit")) == 0 {
		t.Fatal("984 does not offer 3821")
	}
	d.give(1, 1997, 1)
	d.take(1, 3821, 984)
	before := d.moneyBind(2)
	d.fightAndFinish(t, 1, 984, []int64{1, 2})
	for _, id := range d.ids {
		if d.countBagItem(id, 5123) != 1 || d.countBagItem(id, 4673) != 1 || d.countBagItem(id, 4913) != 5 {
			t.Fatalf("player %d reward: 5123=%d 4673=%d 4913=%d", id, d.countBagItem(id, 5123), d.countBagItem(id, 4673), d.countBagItem(id, 4913))
		}
	}
	if d.moneyBind(2) <= before {
		t.Fatal("no bound money")
	}
	d.finish(1, 3821)
	d.script(1, "inst_exit_983")
	d.at(35, 1)
	d.at(509, 2)
	d.script(2, "inst_exit_983")
	d.at(35, 2)

	for _, id := range d.ids {
		d.give(id, lucTienTicket, 1)
	}
	d.script(1, "inst_door_enter_luc_tien_canh")
	d.at(35, 1, 2)
	if text, _ := d.menu(1); !strings.Contains(text, "P1, P2") && !strings.Contains(text, "P2, P1") {
		t.Fatalf("rewarded members not named: %q", text)
	}
	d.pick(1, "Vẫn vào")
	d.at(505, 1, 2)
	d.onFloor(509)
	d.fightAndFinish(t, 1, 984, []int64{1, 2})
	if d.countBagItem(1, 4673) != 1 || d.countBagItem(2, 4913) != 5 {
		t.Fatal("the final reward was paid twice in a day")
	}
}

func TestLucTien_CollectedItemsFinishTheirQuests(t *testing.T) {
	d := newLucTien(t, 1)
	d.onFloor(507)
	d.completed(1, 3815)
	d.take(1, 3816, 977)
	for _, npcID := range []int{973, 996, 997, 1002, 1003} {
		d.click(1, npcID)
		d.answer(1, 2)
	}
	d.finish(1, 3816)
	d.onFloor(508)
	d.take(1, 3817, 981)
	for _, npcID := range []int{976, 978, 979, 980, 982, 998, 1004, 1005, 1045, 1046} {
		d.click(1, npcID)
	}
	d.finish(1, 3817)
	if d.countBagItem(1, 1984) != 0 || d.countBagItem(1, 1985) != 0 || d.countBagItem(1, 1979) != 1 || d.countBagItem(1, 1982) != 1 {
		t.Fatal("quest items or awards are wrong")
	}
	d.click(1, 819)
	d.at(509, 1)
}
