// FIX_81 part B: Liệt Diễm Thâm Uyên from the door to the exit, and the rules of per-run NPCs seen through real handlers.
package npc_test

import (
	"context"
	"testing"

	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
)

const lietDiemTicket = 2845

func enterLietDiem(t *testing.T, ids ...int64) *dungeonTrip {
	t.Helper()
	d := newFix81Trip(t, 23, ids...)
	d.enter(dungeonrun.LietDiemKey, lietDiemTicket)
	d.at(517, ids...)
	return d
}

func TestLietDiem_FullTrip(t *testing.T) {
	rosters(t, func(t *testing.T, ids ...int64) {
		d := enterLietDiem(t, ids...)
		d.stands(1, 1563, 0)
		d.refusedThenDone(5185, func() {
			for i := range 10 {
				d.touch(ids[i%len(ids)], dungeonrun.LietDiemCrystalNPCID)
			}
		})
		if !d.heard(ids[len(ids)-1], "Tinh Lạp Ma Hóa: 30/30") {
			t.Fatalf("group not told: %v", d.said(ids[len(ids)-1]))
		}
		d.beatAll(dungeonrun.LietDiemGuardNPCID, 10)
		before := d.moneyBind(1)
		d.touch(1, 1564)
		d.touch(1, 1564)
		if got := d.moneyBind(1) - before; got != dungeonrun.ChestMoney(120) {
			t.Fatalf("chest paid %d, want one time %d", got, dungeonrun.ChestMoney(120))
		}
		d.gate(1563, 518)
		d.refusedThenDone(5186, func() {
			d.stands(1, dungeonrun.LietDiemCarlNPCID, 0)
			d.beatAll(dungeonrun.LietDiemPatrolNPCID, 12)
			d.beat(dungeonrun.LietDiemCarlNPCID)
		})
		d.gate(1567, 519)
		d.refusedThenDone(5187, func() {
			d.beatAll(dungeonrun.LietDiemFiendNPCID, 9)
			d.beat(dungeonrun.LietDiemMamunNPCID)
		})
		d.gate(1579, 520)
		d.refusedThenDone(5188, func() {
			d.stands(1, dungeonrun.LietDiemFinalNPCID, 0)
			d.beat(dungeonrun.LietDiemWarlockNPCID, dungeonrun.LietDiemFinalNPCID)
		})
		for _, id := range ids {
			d.finalItems(id, map[int]int{5124: 1, 4673: 2, 4913: 8})
		}
		d.touch(1, 1584)
		d.pick(1, "Phục Ma Cốc")
		d.at(23, 1)
		if _, ok := d.runSvc.ActiveRunForChar(1); ok {
			t.Fatal("still in the run after leaving")
		}
	})
}

func TestLietDiem_NPCsComeAndGoForTheWholeGroup(t *testing.T) {
	d := enterLietDiem(t, 1, 2, 3)
	list := d.listed(3)
	for _, sp := range append(d.standing(3, dungeonrun.LietDiemCrystalNPCID), d.standing(3, dungeonrun.LietDiemGuardNPCID)...) {
		row, _ := list[spawnKey(sp)].(map[string]interface{})
		if row["nid"] != sp.NPCID || row["x"] != sp.X || row["y"] != sp.Y || row["resCode"] == int64(0) || row["name"] == "" {
			t.Fatalf("copy %d listed as %v", sp.ID, row)
		}
	}
	if len(list) != 21 {
		t.Fatalf("%d NPCs listed, want Kamera, 10 crystals and 10 guards", len(list))
	}
	crystal := d.standing(1, dungeonrun.LietDiemCrystalNPCID)[0]
	d.click(2, crystal.ID)
	for _, id := range d.ids {
		if d.npcCalls(id, "onNpcOff")[spawnKey(crystal)] != 1 {
			t.Fatalf("player %d not told once that the crystal is gone: %v", id, d.npcCalls(id, "onNpcOff"))
		}
	}
	for range 9 {
		d.beat(dungeonrun.LietDiemGuardNPCID)
	}
	last := d.standing(1, dungeonrun.LietDiemGuardNPCID)[0]
	res, _ := d.click(1, last.ID).(map[string]interface{})
	battle, err := d.bRepo.GetByID(res["battleId"].(string))
	if err != nil {
		t.Fatal(err)
	}
	d.combatSvc.EndBattle(context.Background(), battle, combatdomain.SidePlayer)
	if d.npcCalls(2, "onNpcOff")[spawnKey(last)] != 0 {
		t.Fatal("the guard vanished while the battle was still playing")
	}
	for _, id := range d.ids {
		if _, err := d.combatH.EndBattle(d.ctx(id), []interface{}{battle.ID}); err != nil {
			t.Fatal(err)
		}
		gate := d.spawnID(id, 1563)
		if d.npcCalls(id, "onNpcOff")[spawnKey(last)] != 1 || d.npcCalls(id, "onNpcOn")[spawnKey(dungeonrun.Spawn{ID: gate})] != 1 {
			t.Fatalf("player %d: off %v on %v", id, d.npcCalls(id, "onNpcOff"), d.npcCalls(id, "onNpcOn"))
		}
	}
}

func TestLietDiem_OnlyOwnStandingCopiesAnswer(t *testing.T) {
	d := newFix81Trip(t, 23, 1, 2)
	d.separateGroups()
	for _, id := range d.ids {
		d.give(id, lietDiemTicket, 1)
		d.script(id, "inst_door_enter_"+dungeonrun.LietDiemKey)
	}
	d.at(517, 1, 2)
	mine := d.standing(1, dungeonrun.LietDiemGuardNPCID)[0]
	if d.startsBattle(2, mine.ID) {
		t.Fatal("fought a guard of another run")
	}
	if d.startsBattle(2, dungeonrun.LietDiemGuardNPCID) || d.startsBattle(2, dungeonrun.LietDiemFinalNPCID) {
		t.Fatal("fought by template id")
	}
	for _, script := range []string{"dungeon_fight_1581", "dungeon_fight_1562"} {
		d.script(2, script)
		if battle, _ := d.combatSvc.GetPlayerBattle(2); battle != nil || d.conns[2].IsInBattle() {
			t.Fatalf("%s started a battle", script)
		}
	}
	d.click(2, 1563)
	d.script(2, "dungeon_try_1563")
	d.at(517, 2)
	d.fightAndFinish(t, 1, mine.ID, []int64{1})
	if d.startsBattle(1, mine.ID) {
		t.Fatal("fought a guard that is already gone")
	}
	d.stands(1, dungeonrun.LietDiemGuardNPCID, 9)
	d.stands(2, dungeonrun.LietDiemGuardNPCID, 10)
	if len(d.npcCalls(2, "onNpcOff")) != 0 {
		t.Fatal("the other run was told about a guard that is not theirs")
	}
	d.restart()
	d.stands(1, dungeonrun.LietDiemGuardNPCID, 9)
	if len(d.listed(1)) != 20 {
		t.Fatalf("%d NPCs listed after a restart, want 20", len(d.listed(1)))
	}
}

func TestLietDiem_OpenGateNeedsAClickOnItsCopy(t *testing.T) {
	d := enterLietDiem(t, 1)
	d.beatAll(dungeonrun.LietDiemGuardNPCID, 10)
	for _, script := range []string{"dungeon_try_1563", "dungeon_key_1563"} {
		d.script(1, script)
		d.at(517, 1)
	}
	d.gate(1563, 518)
}

func TestLietDiem_WildMonstersDropShards(t *testing.T) {
	d := enterLietDiem(t, 1, 2)
	d.life.OnMapBattleWon(context.Background(), 517, []int64{1, 2}, []int{954, 955, 956})
	if !d.heard(2, "Tinh Lạp Ma Hóa: 2/30") {
		t.Fatalf("heard %v", d.said(2))
	}
}

func TestLietDiem_MemberOnAnotherFloorIsNotTold(t *testing.T) {
	d := enterLietDiem(t, 1, 2)
	d.conns[2].SetSceneInfo(518, 1)
	crystal := d.standing(1, dungeonrun.LietDiemCrystalNPCID)[0]
	d.click(1, crystal.ID)
	if len(d.npcCalls(1, "onNpcOff")) != 1 || len(d.npcCalls(2, "onNpcOff")) != 0 {
		t.Fatalf("off calls: %v and %v", d.npcCalls(1, "onNpcOff"), d.npcCalls(2, "onNpcOff"))
	}
}
