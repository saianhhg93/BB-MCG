// FIX_80B part D: Thám Hiểm Di Tích: ticket, elementals, steles, two wins per guard, money chests, and the last floor.
package npc_test

import (
	"strings"
	"sync"
	"testing"

	"mcgame-server/internal/application/dungeonrun"
)

const diTichTicket = 6104

func newDiTich(t *testing.T, ids ...int64) *dungeonTrip {
	d := newDungeonTrip(t, 42, ids...)
	d.enter("tham_hiem_di_tich", diTichTicket)
	d.at(582, ids...)
	return d
}

func TestDiTich_NeedsATicketFromEveryone(t *testing.T) {
	d := newDungeonTrip(t, 42, 1, 2)
	d.give(1, diTichTicket, 1)
	d.script(1, "inst_door_enter_tham_hiem_di_tich")
	d.at(42, 1, 2)
	if _, ok := d.runSvc.ActiveRunForChar(1); ok || d.countBagItem(1, diTichTicket) != 1 {
		t.Fatal("entered, or player 1 lost the ticket")
	}
	d.click(1, 2513)
	if text, _ := d.menu(1); !strings.Contains(text, "cấp 50") {
		t.Fatalf("door text %q", text)
	}
}

func TestDiTich_TwoGroupsKeepApart(t *testing.T) {
	d := twoSeparateRuns(t, 42, "tham_hiem_di_tich", diTichTicket)
	d.fightAndFinish(t, 1, 2481, []int64{1})
	d.click(1, 2476)
	if d.sees(1, 2481) || !d.sees(2, 2481) {
		t.Fatal("progress leaked between runs")
	}
	run, _ := d.runSvc.ActiveRunForChar(2)
	if run.Progress.Marks[2476] || d.countBagItem(2, 6099) != 0 {
		t.Fatal("stele or stone leaked between runs")
	}
}

func TestDiTich_FullBagGetsTheStoneInARematch(t *testing.T) {
	d := newDiTich(t, 1, 2)
	d.charRepo.chars[2].BagSlots = 0
	d.give(2, 1977, 1)
	for d.itemSvc != nil && d.bagHasRoom(2) {
		d.give(2, 1977, 1)
	}
	d.fightAndFinish(t, 1, 2481, d.ids)
	if d.countBagItem(1, 6099) != 1 || d.countBagItem(2, 6099) != 0 || !d.heard(2, "Túi đồ đã đầy") {
		t.Fatalf("stones %d %d, heard %v", d.countBagItem(1, 6099), d.countBagItem(2, 6099), d.said(2))
	}
	if !d.sees(1, 2481) {
		t.Fatal("the elemental left while player 2 is owed a stone")
	}
	d.dropAll(2, 1977)
	d.fightAndFinish(t, 1, 2481, d.ids)
	if d.countBagItem(1, 6099) != 1 || d.countBagItem(2, 6099) != 1 {
		t.Fatalf("stones after the rematch %d %d", d.countBagItem(1, 6099), d.countBagItem(2, 6099))
	}
	if d.sees(1, 2481) || d.startsBattle(1, 2481) {
		t.Fatal("the elemental is still there")
	}
}

func TestDiTich_GuardGateNeedsTwoWins(t *testing.T) {
	d := newDiTich(t, 1, 2)
	d.onFloor(583)
	for wins := range 2 {
		d.click(1, 2492)
		d.at(583, 1, 2)
		d.fightAndFinish(t, 1, 2501, d.ids)
		if wins == 0 && !d.heard(2, "Còn 1 Vệ Sĩ nữa") {
			t.Fatalf("no notice after the first win: %v", d.said(2))
		}
	}
	if d.startsBattle(1, 2501) {
		t.Fatal("the guard fights a third time")
	}
	d.click(1, 2492)
	d.at(584, 1, 2)
}

func TestDiTich_ChestPaysEachMemberOnce(t *testing.T) {
	d := newDiTich(t, 1, 2)
	d.onFloor(583)
	want := dungeonrun.ChestMoney(80)
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = d.npcH.ClickNpc(d.ctx(1), []interface{}{float64(2488)})
		}()
	}
	wg.Wait()
	if got := d.moneyBind(1); got != want {
		t.Fatalf("paid %d, want %d", got, want)
	}
	d.click(2, 2488)
	d.click(2, 2488)
	if got := d.moneyBind(2); got != want {
		t.Fatalf("player 2 paid %d, want %d", got, want)
	}
	d.click(1, 2491)
	if d.moneyBind(1) != want {
		t.Fatal("opened a chest of another floor")
	}
}

func TestDiTich_FullTrip(t *testing.T) {
	d := newDiTich(t, 1, 2)
	for i := range 5 {
		d.click(1, 2487)
		d.at(582, d.ids...)
		d.fightAndFinish(t, 1, 2481+i, d.ids)
		d.click(1, 2476+i)
		d.click(2, 2476+i)
		if d.countBagItem(1, 6099+i) != 0 || d.countBagItem(2, 6099+i) != 1 {
			t.Fatalf("stele %d took %d and %d stones", 2476+i, 1-d.countBagItem(1, 6099+i), 1-d.countBagItem(2, 6099+i))
		}
	}
	d.click(1, 2487)
	for i, gate := range []int{2492, 2493, 2496, 2499, 2507} {
		d.at(583+i, d.ids...)
		if i == 1 {
			before := d.moneyBind(1)
			d.fightAndFinish(t, 1, 2511, d.ids)
			if d.moneyBind(1) != before+dungeonrun.ChestMoney(80) || d.startsBattle(1, 2511) {
				t.Fatal("patrol paid wrongly or fights again")
			}
		}
		d.fightAndFinish(t, 1, 2501+i, d.ids)
		d.fightAndFinish(t, 1, 2501+i, d.ids)
		d.click(1, gate)
	}
	d.at(588, d.ids...)
	d.click(1, 2510)
	d.fightAndFinish(t, 1, 2509, d.ids)
	if d.countBagItem(1, 4673) != 2 || d.countBagItem(2, 4673) != 2 || d.sees(1, 2512) {
		t.Fatalf("4673 %d %d", d.countBagItem(1, 4673), d.countBagItem(2, 4673))
	}
	before := d.moneyBind(1)
	d.click(1, 2510)
	if d.moneyBind(1) != before {
		t.Fatal("the last chest opened before both bosses fell")
	}
	d.fightAndFinish(t, 1, 2508, d.ids)
	d.click(1, 2510)
	if d.moneyBind(1) != before+dungeonrun.ChestMoney(80) || !d.sees(1, 2512) {
		t.Fatal("the last chest or the exit stays closed")
	}
	for _, id := range d.ids {
		d.click(id, 2512)
		d.pick(id, "Quay về")
	}
	d.at(42, d.ids...)
}

func TestDiTich_SteleGivesTheStoneBackWhenNotSaved(t *testing.T) {
	d := newDiTich(t, 1)
	d.give(1, 6099, 1)
	run, _ := d.runSvc.ActiveRunForChar(1)
	d.runRepo.mu.Lock()
	saved := d.runRepo.runs[run.ID]
	delete(d.runRepo.runs, run.ID)
	d.runRepo.mu.Unlock()
	d.click(1, 2476)
	if now, _ := d.runSvc.ActiveRunForChar(1); d.countBagItem(1, 6099) != 1 || now.Progress.Marks[2476] {
		t.Fatalf("stone lost or stele filled without a save: %v", d.said(1))
	}
	d.runRepo.mu.Lock()
	d.runRepo.runs[run.ID] = saved
	d.runRepo.mu.Unlock()
	d.click(1, 2476)
	if now, _ := d.runSvc.ActiveRunForChar(1); d.countBagItem(1, 6099) != 0 || !now.Progress.Marks[2476] {
		t.Fatalf("stele not filled on the second try: %v", d.said(1))
	}
}
