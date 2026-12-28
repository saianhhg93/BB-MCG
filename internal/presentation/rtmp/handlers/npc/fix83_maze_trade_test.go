// FIX_83 end to end: refreshes, the shop, the lottery, questions, charges, and the ways a walk is cut short.
package npc_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	appmaze "mcgame-server/internal/application/maze"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/predef"
)

func (mt *mazeTrip) pre(raw interface{}) map[string]interface{} {
	return raw.(map[string]interface{})["preData"].(map[string]interface{})
}

func TestFix83_MazeRefresh(t *testing.T) {
	mt := newMazeTrip(t, 1)
	for want := 2; want <= 3; want++ {
		if got := mt.pre(mt.call(1, "refreshMaze")); got["level"] != want || mt.char(1).Gold != 1000 {
			t.Fatalf("free refresh %v, gold %d", got, mt.char(1).Gold)
		}
	}
	mt.dice = []int{70}
	if got := mt.pre(mt.call(1, "refreshMaze")); got["level"] != 3 || mt.char(1).Gold != 995 {
		t.Fatalf("a failed paid refresh: %v, gold %d", got, mt.char(1).Gold)
	}
	mt.states.down = true
	mt.call(1, "refreshMaze")
	mt.states.down = false
	mt.charRepo.chars[1].Gold = 4
	if got := mt.pre(mt.call(1, "refreshMaze")); got["level"] != 3 || mt.char(1).Gold != 4 || !mt.heard(1, "Không đủ vàng") {
		t.Fatalf("no gold: %v; heard %v", got, mt.said(1))
	}
	mt.charRepo.chars[1].Gold = 995
	for want := 4; want <= 5; want++ {
		mt.dice = []int{69}
		if got := mt.pre(mt.call(1, "refreshMaze")); got["level"] != want {
			t.Fatalf("paid refresh %v", got)
		}
	}
	mt.call(1, "refreshMaze")
	if mt.char(1).Gold != 985 {
		t.Fatalf("a full colour must cost nothing, gold %d", mt.char(1).Gold)
	}
	mt.goIn(1)
	if mt.walk(1).Colour != 5 {
		t.Fatal("the chest colour did not come along")
	}
}

func TestFix83_MazeShop(t *testing.T) {
	mt := newMazeTrip(t, 1)
	buy := func(i int) interface{} {
		return mt.call(1, "buyMazeShopItem", map[string]interface{}{"sid": float64(i), "index": float64(i)})
	}
	mt.goIn(1)
	if buy(1) != 0 {
		t.Fatal("sold away from the shop cell")
	}
	mt.open(1, appmaze.CellShop)
	mt.call(1, "mazeConfirm")
	if len(mt.all(1, "showMazeShopPanel")) != 1 {
		t.Fatal("the shop did not open")
	}
	offers := mt.call(1, "getMazeShopItem").(map[string]interface{})
	if offers["item1"].(map[string]interface{})["goldAfter"] != int64(10) || offers["item2"].(map[string]interface{})["itemId"] != 4674 {
		t.Fatalf("offers %v", offers)
	}
	step := mt.walk(1).Step
	if mt.call(1, "mazeConfirm"); mt.walk(1).Step != step {
		t.Fatal("a second confirm must not leave the shop")
	}
	mt.runRepo.failProgress = true
	if buy(1) != 0 || mt.char(1).Gold != 1000 || mt.countBagItem(1, 4724) != 0 {
		t.Fatalf("a failed sale must give everything back, gold %d", mt.char(1).Gold)
	}
	mt.runRepo.failProgress = false
	mt.charRepo.chars[1].Gold = 9
	if buy(1) != 0 || mt.countBagItem(1, 4724) != 0 {
		t.Fatal("sold without gold")
	}
	mt.charRepo.chars[1].Gold = 1000
	if buy(1) != 1 || buy(1) != 0 || mt.char(1).Gold != 990 || mt.countBagItem(1, 4724) != 1 {
		t.Fatalf("each offer sells once, gold %d", mt.char(1).Gold)
	}
	if buy(2) != 2 || mt.char(1).Gold != 975 || mt.countBagItem(1, 4674) != 1 || mt.walk(1).Step != step+1 {
		t.Fatalf("a sold out shop must let the player go on, gold %d", mt.char(1).Gold)
	}
	mt.open(1, appmaze.CellShop)
	mt.call(1, "mazeConfirm")
	mt.touch(1, appmaze.GuideNPC)
	mt.pick(1, "Đi tiếp")
	if mt.walk(1).Phase != "" {
		t.Fatal("the guide must lead out of the shop")
	}
}

func TestFix83_MazeLottery(t *testing.T) {
	mt := newMazeTrip(t, 1)
	drop := func(seat int) map[string]interface{} {
		return mt.call(1, "mazeDrop", map[string]interface{}{"index": float64(seat)}).(map[string]interface{})
	}
	draw := func() int { return mt.call(1, "getMazeLottery").(map[string]interface{})["index"].(int) }
	mt.goIn(1)
	if draw() != 0 || drop(1)["index"] != 0 {
		t.Fatal("drew away from the lottery cell")
	}
	mt.open(1, appmaze.CellLottery)
	mt.call(1, "mazeConfirm")
	panel := mt.all(1, "showMazeLotteryPanel")
	if len(panel) != 1 || len(panel[0][0].(map[string]interface{})["planId"].(map[string]interface{})) != 5 {
		t.Fatalf("panel %v", panel)
	}
	gold := int64(1000)
	for n := 1; n <= 4; n++ {
		gold -= int64(5 * n)
		if got := drop(n); got["index"] != n || got["dropNum"] != n || mt.char(1).Gold != gold {
			t.Fatalf("drop %d: %v, gold %d want %d", n, got, mt.char(1).Gold, gold)
		}
		if got := drop(n); got["index"] != 0 || mt.char(1).Gold != gold {
			t.Fatal("dropped the same prize twice")
		}
	}
	if got := drop(5); got["index"] != 0 {
		t.Fatal("the last prize must stay")
	}
	left := mt.walk(1).OpenPrizes()[0]
	step := mt.walk(1).Step
	if draw() != 5 || mt.countBagItem(1, left.ItemID) != left.Count || mt.walk(1).Step != step+1 {
		t.Fatalf("the prize was not given; heard %v", mt.said(1))
	}
	if draw() != 0 || mt.countBagItem(1, left.ItemID) != left.Count {
		t.Fatal("drew twice")
	}
}

func TestFix83_MazeLotteryNeedsRoom(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.goIn(1)
	mt.open(1, appmaze.CellLottery)
	mt.call(1, "mazeConfirm")
	if _, err := mt.itemSvc.AddItemToSlot(context.Background(), 1, 3816, domainitem.ItemTypeConsumable, 1, true, domainitem.SlotTypeBag); err != nil {
		t.Fatal(err)
	}
	mt.fillBag(1)
	got := mt.call(1, "getMazeLottery").(map[string]interface{})["index"]
	if got != 0 || mt.walk(1).Phase != appmaze.PhaseLottery || !mt.heard(1, "Túi đồ đã đầy") {
		t.Fatalf("drew %v into a full bag; heard %v", got, mt.said(1))
	}
}

func TestFix83_MazeQuiz(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.goIn(1)
	mt.call(1, "answerMazeQuestion", map[string]interface{}{"answerNum": 5, "rightNum": 5})
	mt.open(1, appmaze.CellQuiz)
	mt.call(1, "mazeConfirm")
	mt.call(1, "answerMazeQuestion", map[string]interface{}{"answerNum": 5, "rightNum": 5})
	if mt.walk(1).Asked != 0 || mt.heard(1, "EXP Mê Trận") {
		t.Fatal("the score sent by the client must not count")
	}
	step := mt.walk(1).Step
	for n, label := range []string{"C.", "A.", "C.", "D.", "C."} {
		text, options := mt.menu(1)
		if !strings.HasPrefix(text, fmt.Sprintf("Câu %d/5", n+1)) {
			t.Fatalf("question %d: %s", n+1, text)
		}
		mt.pick(1, label)
		if n == 0 {
			mt.script(1, options[2]["func"].(string))
			if mt.walk(1).Asked != 1 {
				t.Fatal("one question was answered twice")
			}
		}
	}
	paid := 0
	for _, text := range mt.said(1) {
		if text == fmt.Sprintf("Nhận %d EXP Mê Trận.", predef.BasicGetExp[120]/10) {
			paid++
		}
	}
	if paid != 3 || mt.walk(1).Step != step+1 {
		t.Fatalf("paid %d times, want 3; heard %v", paid, mt.said(1))
	}
}

func TestFix83_MazeCharges(t *testing.T) {
	mt := newMazeTrip(t, 1)
	yes := map[string]interface{}{"recover": true}
	mt.charRepo.chars[1].CurrentHP = 7
	if mt.call(1, "mazeRecover", yes) != false || mt.call(1, "mazeRecover", float64(100000)) != false || mt.char(1).CurrentHP != 7 {
		t.Fatal("healed outside the maze")
	}
	mt.goIn(1)
	mt.call(1, "mazeRecover", map[string]interface{}{"recover": false})
	mt.call(1, "mazeRecover", float64(100000))
	if mt.char(1).CurrentHP != 7 || mt.walk(1).Recovers != 3 {
		t.Fatal("healed without asking for it")
	}
	if mt.call(1, "mazeRecover", yes) != true || mt.walk(1).Recovers != 2 {
		t.Fatalf("heard %v", mt.said(1))
	}
	full := mt.char(1).CurrentHP
	if full <= 7 || mt.call(1, "mazeRecover", yes) != false || mt.walk(1).Recovers != 2 {
		t.Fatal("full health must not use a charge")
	}
	mt.edit(1, map[string]interface{}{"recovers": 0, "skips": 0})
	mt.charRepo.chars[1].CurrentHP = 7
	step := mt.walk(1).Step
	mt.call(1, "mazeRecover", yes)
	mt.call(1, "mazeSkip")
	if mt.char(1).CurrentHP != 7 || mt.walk(1).Step != step {
		t.Fatal("used a charge that is not there")
	}
	if got := mt.call(1, "mazeBuyRecoverNum").(map[string]interface{}); got["recoverNum"] != 1 || mt.char(1).Gold != 995 {
		t.Fatalf("bought %v, gold %d", got, mt.char(1).Gold)
	}
	if got := mt.call(1, "mazeBuySkipNum").(map[string]interface{}); got["skipNum"] != 1 || mt.char(1).Gold != 990 {
		t.Fatalf("bought %v, gold %d", got, mt.char(1).Gold)
	}
	mt.call(1, "mazeSkip")
	if mt.walk(1).Step != step+1 || mt.walk(1).Skips != 0 {
		t.Fatal("the bought skip did not work")
	}
}

func TestFix83_MazeFlashGetsMenus(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.conns[1].GetSession().Protocol = "rtmp"
	mt.goIn(1)
	if len(mt.all(1, "showMazeDiscPanel")) != 0 {
		t.Fatal("the Flash client has no listener for panels")
	}
	mt.open(1, appmaze.CellRest, 0)
	mt.touch(1, appmaze.GuideNPC)
	_, stale := mt.menu(1)
	step := mt.walk(1).Step
	mt.pick(1, "Xác nhận")
	mt.script(1, stale[0]["func"].(string))
	if mt.walk(1).Step != step+1 {
		t.Fatalf("an old menu settled a new cell, step %d", mt.walk(1).Step)
	}
	mt.pick(1, "Rời Mê Trận")
	mt.at(appmaze.MapID, 1)
	mt.pick(1, "Vẫn rời")
	mt.at(appmaze.ExitMapID, 1)
}

func TestFix83_MazeTimeAndLogin(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.goIn(1)
	mt.open(1, appmaze.CellBoss)
	step := mt.walk(1).Step
	back := *mt.char(1)
	back.MapID = appmaze.MapID
	mt.conns[1].SetInstanceRunID(0)
	mt.restart()
	mt.life.HandlePreLogin(mt.ctx(1), &back)
	mt.h.OnLogin(1)
	mt.wait()
	if back.MapID != appmaze.MapID || mt.walk(1).Step != step || mt.lastDisc(1) != appmaze.CellBoss {
		t.Fatalf("logging back in must show the same cell, last panel %d", mt.lastDisc(1))
	}
	mt.now = mt.now.Add(appmaze.RunMinutes*time.Minute + time.Second)
	mt.life.Tick(context.Background(), mt.now)
	mt.at(appmaze.ExitMapID, 1)
	if _, _, in := mt.svc.WalkFor(1); in || len(mt.all(1, "leaveMaze")) != 1 || len(mt.gifts.tasks) != 0 {
		t.Fatal("the walk must end without a chest when the time is over")
	}
}

func TestFix83_MazeChestWaitsForTheBag(t *testing.T) {
	mt := newMazeTrip(t, 1)
	mt.goIn(1)
	mt.fillBag(1)
	mt.open(1, appmaze.CellWarp, 1, 99)
	mt.call(1, "mazeConfirm")
	mt.at(appmaze.ExitMapID, 1)
	if mt.countBagItem(1, 3804) != 0 || !mt.heard(1, "Túi đồ đã đầy") {
		t.Fatalf("heard %v", mt.said(1))
	}
	mt.dropAll(1, 1977)
	back := *mt.char(1)
	mt.life.HandlePreLogin(mt.ctx(1), &back)
	if mt.countBagItem(1, 3804) != 1 {
		t.Fatal("the chest must be paid at the next login")
	}
}

func TestFix83_MazeIsPrivate(t *testing.T) {
	mt := newMazeTrip(t, 1, 2)
	mt.separateGroups()
	mt.goIn(1)
	mt.goIn(2)
	mt.open(1, appmaze.CellRiot)
	mt.call(1, "mazeConfirm")
	if mt.battle(2) != nil || mt.shareScene(1, 2) {
		t.Fatal("two walkers must not meet")
	}
	mt.settle(1, combatdomain.SidePlayer)
	if mt.walk(2).Step != 1 {
		t.Fatal("a battle of one walker moved the other")
	}
}
