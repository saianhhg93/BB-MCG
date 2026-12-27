// FIX_81 part D: Lang Huyệt from the door to the exit, with timed totems, growing fakes, hunted goats and the double boss.
package npc_test

import (
	"context"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
)

const langHuyetTicket = 2016

var langHuyetTotems = []int{1058, 1059, 1060, 1061, 1062}

func enterLangHuyet(t *testing.T, ids ...int64) *dungeonTrip {
	t.Helper()
	d := newFix81Trip(t, 28, ids...)
	d.enter(dungeonrun.LangHuyetKey, langHuyetTicket)
	d.at(510, ids...)
	return d
}

func (d *dungeonTrip) skipTo(mapID int, done ...int) {
	d.t.Helper()
	run, _ := d.runSvc.ActiveRunForChar(d.ids[0])
	if _, err := d.runSvc.MutateProgress(context.Background(), run.ID, func(p *dungeonrun.Progress) bool {
		if p.Marks == nil {
			p.Marks = map[int]bool{}
		}
		for _, id := range done {
			p.Marks[id] = true
		}
		return true
	}); err != nil {
		d.t.Fatal(err)
	}
	for _, id := range d.ids {
		d.conns[id].SetSceneInfo(mapID, id)
	}
}

func (d *dungeonTrip) huntGoats(goats int) {
	d.t.Helper()
	d.huntEnding(goats, combatdomain.SidePlayer, false)
}

func (d *dungeonTrip) huntEnding(goats int, winner combatdomain.Side, fled bool) {
	d.t.Helper()
	enemies := make([]appcombat.NPCTemplateData, goats)
	for i := range enemies {
		enemies[i] = appcombat.NPCTemplateData{ID: 718, Name: "Dê Sói", Level: 100, Life: 10, Attack: 1}
	}
	battle, err := d.combatSvc.StartPVEBattleWithMultipleEnemies(context.Background(), d.ids[0], d.mapOf(d.ids[0]), 1, enemies, true)
	if err != nil {
		d.t.Fatal(err)
	}
	if fled {
		battle.SetPlayerFled()
	}
	d.combatSvc.EndBattle(context.Background(), battle, winner)
	d.combatSvc.EndBattle(context.Background(), battle, winner)
	if _, err := d.combatH.EndBattle(d.ctx(d.ids[0]), []interface{}{battle.ID}); err != nil {
		d.t.Fatal(err)
	}
}

func (d *dungeonTrip) collectAll(npcID, copies int) {
	d.t.Helper()
	d.stands(1, npcID, copies)
	for i := range copies {
		d.touch(d.ids[i%len(d.ids)], npcID)
	}
	d.stands(1, npcID, 0)
}

func TestLangHuyet_FullTrip(t *testing.T) {
	rosters(t, func(t *testing.T, ids ...int64) {
		d := enterLangHuyet(t, ids...)
		d.refusedThenDone(3986, func() {
			d.stands(1, dungeonrun.LangHuyetTreeNPCID, 0)
			d.beat(1052, 1053, 1054, 1055)
		})
		d.refusedThenDone(3987, func() { d.collectAll(dungeonrun.LangHuyetTreeNPCID, 5) })
		d.refusedThenDone(3988, func() { d.collectAll(dungeonrun.LangHuyetHenNPCID, 15) })
		d.refusedThenDone(3989, func() {
			d.stands(1, 1067, 0)
			d.collectAll(dungeonrun.LangHuyetMushroomNPCID, 10)
		})
		d.gate(1067, 511)
		d.refusedThenDone(3990, func() {
			for i := range ids {
				d.stands(1, 1043, 0)
				d.beat(langHuyetTotems[i])
			}
		})
		d.seedActiveQuest(1, 3991)
		if flag, _ := d.tryFinish(1, 3991); flag {
			t.Fatal("quest 3991 accepted before floor 3")
		}
		d.gate(1043, 513)
		d.beat(dungeonrun.LangHuyetShamanNPCID)
		d.stands(1, dungeonrun.LangHuyetFakeShamanNPCID, 0)
		d.gate(921, 511)
		if flag, _ := d.tryFinish(1, 3991); flag {
			t.Fatal("quest 3991 accepted with only the east side done")
		}
		d.gate(1044, 512)
		d.stands(1, 1071, 0)
		for range 5 {
			d.huntGoats(5)
		}
		d.click(1, dungeonrun.LangHuyetBoarNPCID)
		if !d.heard(1, "Đã đủ 25 Dê Sói") {
			t.Fatalf("heard %v", d.said(1))
		}
		d.gate(926, 511)
		d.finish(1, 3991)
	})
}

func TestLangHuyet_BothSidesOpenFloorFourAndTheRealWolfFallsTwice(t *testing.T) {
	rosters(t, func(t *testing.T, ids ...int64) {
		d := enterLangHuyet(t, ids...)
		d.skipTo(512, dungeonrun.LangHuyetShamanNPCID)
		d.huntEnding(5, combatdomain.SideEnemy, false)
		d.huntEnding(5, combatdomain.SidePlayer, true)
		d.huntGoats(5)
		d.click(1, dungeonrun.LangHuyetBoarNPCID)
		if !d.heard(1, "Dê Sói đã hạ: 5/25") {
			t.Fatalf("goats counted wrong: %v", d.said(1))
		}
		d.stands(1, 1071, 0)
		for range 4 {
			d.huntGoats(5)
		}
		d.gate(1071, 514)
		d.refusedThenDone(3992, func() {
			d.beat(dungeonrun.LangHuyetFakeFinalNPCID)
			d.stands(1, dungeonrun.LangHuyetFakeFinalNPCID, 0)
			d.beat(dungeonrun.LangHuyetFinalNPCID)
			d.finalItems(1, map[int]int{4913: 0})
			if !d.heard(ids[len(ids)-1], "Còn 1 trận với Sói Yêu Quái") {
				t.Fatalf("heard %v", d.said(1))
			}
			if flag, _ := d.tryFinish(1, 3992); flag {
				t.Fatal("quest accepted after one win")
			}
			d.restart()
			d.beat(dungeonrun.LangHuyetFinalNPCID)
		})
		d.stands(1, dungeonrun.LangHuyetFinalNPCID, 0)
		d.stands(1, 1068, 1)
		for _, id := range ids {
			d.finalItems(id, map[int]int{5125: 1, 4673: 2, 4913: 10})
		}
		d.click(1, 1072)
		d.pick(1, "Vân Lộc Sơn")
		d.at(28, 1)
	})
}

func TestLangHuyet_FakeShamansGrow(t *testing.T) {
	d := enterLangHuyet(t, 1)
	d.skipTo(513, langHuyetTotems...)
	d.stands(1, dungeonrun.LangHuyetFakeShamanNPCID, 1)
	for _, want := range []int{2, 3, 4, 5, 5, 4, 3, 2, 1, 0} {
		d.beat(dungeonrun.LangHuyetFakeShamanNPCID)
		d.stands(1, dungeonrun.LangHuyetFakeShamanNPCID, want)
	}
	d.stands(1, dungeonrun.LangHuyetShamanNPCID, 1)
	d.stands(1, 921, 0)
}

func TestLangHuyet_TotemsReviveAndFollowTheGroupSize(t *testing.T) {
	d := enterLangHuyet(t, 1, 2, 3)
	now := time.Now()
	d.runSvc.SetClock(func() time.Time { return now })
	d.skipTo(511)
	standing := func() int {
		n := 0
		for _, npcID := range langHuyetTotems {
			n += len(d.standing(1, npcID))
		}
		return n
	}
	first := d.standing(1, 1058)[0]
	d.beat(1058)
	if !d.heard(3, "Đã hạ 1/3 Totem Cận Vệ") {
		t.Fatalf("heard %v", d.said(3))
	}
	now = now.Add(3 * time.Minute)
	d.beat(1059)
	now = now.Add(2 * time.Minute)
	d.life.Tick(context.Background(), now)
	if standing() != 4 || d.npcCalls(2, "onNpcOn")[spawnKey(first)] != 1 {
		t.Fatalf("%d totems stand, revived %v", standing(), d.npcCalls(2, "onNpcOn"))
	}
	d.beat(1060)
	d.stands(1, 1043, 0)
	if _, err := d.groupH.GroupLeave(d.ctx(3), nil); err != nil {
		t.Fatal(err)
	}
	if standing() != 0 {
		t.Fatalf("%d totems stand after a member left", standing())
	}
	d.stands(1, 1043, 1)
	d.stands(2, 1044, 1)
}
