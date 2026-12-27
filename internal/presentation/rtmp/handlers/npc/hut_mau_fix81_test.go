// FIX_81 part C: Quỷ Hút Máu from the letter to the exit, its seals, and the three difficulties.
package npc_test

import (
	"context"
	"testing"

	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/pkg/gametime"
)

const hutMauTicket = 3444

func enterHutMau(t *testing.T, script string, ids ...int64) *dungeonTrip {
	t.Helper()
	d := newFix81Trip(t, 67, ids...)
	for _, id := range ids {
		d.give(id, hutMauTicket, 1)
	}
	d.script(1, script)
	return d
}

func TestHutMau_FullTrip(t *testing.T) {
	rosters(t, func(t *testing.T, ids ...int64) {
		d := enterHutMau(t, "quy_hut_mau_1_1759", ids...)
		d.at(69, ids...)
		d.refusedThenDone(5448, func() { d.beat(1732, 1733, 1734, 1735) })
		for _, id := range ids {
			d.finalItems(id, map[int]int{3440: 1, 3441: 1})
		}
		d.refusedThenDone(5449, func() {
			if d.startsBattle(1, d.spawnID(1, dungeonrun.HutMauGeneralNPCID)) || !d.heard(1, "Phong ấn còn che chở Muỗi Tướng Quân") {
				t.Fatalf("fought the sealed general; heard %v", d.said(1))
			}
			d.touch(1, dungeonrun.HutMauGeneralSealNPCID)
			d.stands(1, dungeonrun.HutMauGeneralSealNPCID, 0)
			d.finalItems(1, map[int]int{3440: 0, 3441: 1})
			d.beat(dungeonrun.HutMauGeneralNPCID)
		})
		d.refusedThenDone(5450, func() {
			if d.startsBattle(1, d.spawnID(1, dungeonrun.HutMauStrategistNPCID)) {
				t.Fatal("fought the sealed strategist")
			}
			d.stands(1, dungeonrun.HutMauKingNPCID, 0)
			d.touch(ids[len(ids)-1], dungeonrun.HutMauStrategistSealNPCID)
			d.beat(dungeonrun.HutMauStrategistNPCID)
		})
		d.refusedThenDone(5451, func() {
			d.stands(1, dungeonrun.HutMauFinalNPCID, 0)
			d.beat(dungeonrun.HutMauKingNPCID)
		})
		d.refusedThenDone(5452, func() { d.beat(dungeonrun.HutMauFinalNPCID) })
		for _, id := range ids {
			d.finalItems(id, map[int]int{5126: 1, 4673: 3, 4913: 12})
		}
		d.stands(1, 1744, 1)
		d.stands(1, 1743, 1)
		d.touch(1, 1745)
		d.pick(1, "Vĩnh Dạ Cảng")
		d.at(67, 1)
	})
}

func TestHutMau_DifficultyDecidesStatsAndReward(t *testing.T) {
	type result struct {
		life, attack, defense int
		money                 int64
		shards                int
	}
	results := map[int]result{}
	for level, script := range map[int]string{1: "quy_hut_mau_1_1759", 2: "quy_hut_mau_2_1759", 3: "quy_hut_mau_3_1759"} {
		d := enterHutMau(t, script, 1)
		run, ok := d.runSvc.ActiveRunForChar(1)
		if !ok || run.Difficulty != level {
			t.Fatalf("difficulty %+v, want %d", run, level)
		}
		d.restart()
		d.beat(1732, 1733, 1734, 1735)
		d.touch(1, dungeonrun.HutMauGeneralSealNPCID)
		d.touch(1, dungeonrun.HutMauStrategistSealNPCID)
		d.beat(dungeonrun.HutMauGeneralNPCID, dungeonrun.HutMauStrategistNPCID, dungeonrun.HutMauKingNPCID)
		before := d.moneyBind(1)
		boss := *d.openBattle(1, dungeonrun.HutMauFinalNPCID).GetParticipantsBySide(combatdomain.SideEnemy)[0]
		d.closeBattle(1)
		results[level] = result{boss.MaxHP, boss.Attack, boss.Defense, d.moneyBind(1) - before, d.countBagItem(1, 4913)}
	}
	easy := results[1]
	for level, pct := range map[int][2]int{2: {150, 125}, 3: {200, 150}} {
		got := results[level]
		if got.life != easy.life*pct[0]/100 || got.attack != easy.attack*pct[0]/100 || got.defense != easy.defense {
			t.Errorf("difficulty %d: stats %+v from %+v", level, got, easy)
		}
		if got.money != easy.money*int64(pct[1])/100 || got.shards != 12*pct[1]/100 {
			t.Errorf("difficulty %d: reward %+v from %+v", level, got, easy)
		}
	}
}

func TestHutMau_MenuAsksDifficultyAndConfirmKeepsIt(t *testing.T) {
	d := enterHutMau(t, "classic_fb_"+dungeonrun.HutMauKey, 1)
	d.at(67, 1)
	d.pick(1, "Khó")
	run, ok := d.runSvc.ActiveRunForChar(1)
	if !ok || run.Difficulty != 3 {
		t.Fatalf("run %+v", run)
	}
	d.runRepo.daily = map[string]map[int64]bool{dungeonrun.HutMauKey + gametime.DayKey(d.runSvc.Now()): {1: true}}
	if _, err := d.runSvc.EndRun(context.Background(), run.ID); err != nil {
		t.Fatal(err)
	}
	d.conns[1].SetSceneInfo(67, 1)
	d.give(1, hutMauTicket, 1)
	d.script(1, "quy_hut_mau_2_1759")
	d.at(67, 1)
	d.pick(1, "Vẫn vào")
	if run, ok = d.runSvc.ActiveRunForChar(1); !ok || run.Difficulty != 2 {
		t.Fatalf("second run %+v", run)
	}
}

func TestHutMau_FullBagGetsTheSealItemLater(t *testing.T) {
	d := enterHutMau(t, "quy_hut_mau_1_1759", 1)
	d.beat(1732, 1733)
	d.charRepo.chars[1].BagSlots = 0
	for d.bagHasRoom(1) {
		d.give(1, 2001, 1)
	}
	d.beat(1734, 1735)
	d.finalItems(1, map[int]int{3440: 0})
	d.touch(1, dungeonrun.HutMauGeneralSealNPCID)
	d.stands(1, dungeonrun.HutMauGeneralSealNPCID, 1)
	items, err := d.itemSvc.GetInventory(context.Background(), 1)
	if err != nil || len(items) == 0 {
		t.Fatalf("bag %v %v", items, err)
	}
	if _, _, err := d.itemSvc.ConsumeItemStackByID(context.Background(), 1, items[0].ID, items[0].StackCount); err != nil {
		t.Fatal(err)
	}
	d.touch(1, dungeonrun.HutMauGeneralSealNPCID)
	d.stands(1, dungeonrun.HutMauGeneralSealNPCID, 0)
}
