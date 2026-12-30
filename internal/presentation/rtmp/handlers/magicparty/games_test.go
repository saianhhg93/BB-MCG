// The three panels from the first opening to the end: what is sent, what is paid, and that nothing is lost or won twice.
package magicparty

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"
	"time"

	domain "mcgame-server/internal/domain/magicparty"
)

func text(v interface{}) string { return fmt.Sprint(v) }

func TestFarmGame(t *testing.T) {
	b := newBench(t)
	b.dice = rand.New(rand.NewSource(4)).Intn
	d := b.data("getFarmMasterData")
	want(t, "start", text([]interface{}{d["pos"], d["dir"], d["lastNum"], d["totalNum"], d["score"]}), "[[6 0] 0 3 3 0]")
	want(t, "same field again", text(b.data("getFarmMasterData")), text(d))
	d = b.data("openUpWasteland", 5.0, 0.0)
	m := d["map"].([][]int)
	want(t, "jumped", [3]int{m[6][0], m[5][0], len(m)}, [3]int{domain.Planted, domain.Planted, 7})
	want(t, "place", text(d["pos"]), "[5 0]")
	want(t, "refused jump shows the field", text(b.data("openUpWasteland", 0.0, 0.0)), text(d))
	b.said("Thỏ Con không thể nhảy vào ô này.")
	row, col := -1, -1
	for r := range m {
		for c := range m[r] {
			if m[r][c] == domain.Rock {
				row, col = r, c
			}
		}
	}
	d = b.data("clearRock", float64(row), float64(col))
	want(t, "blown up", text([]interface{}{d["lastNum"], d["totalNum"]}), "[2 3]")
	b.data("clearRock", float64(row), float64(col))
	b.said("Ô này không có Nham Thạch.")
	want(t, "bought", text(b.data("addFarmMasterTimes")), "map[cnum:3 lnum:4]")
	want(t, "gold", b.gold(), 950)
	want(t, "gold shown", b.spies[1].count("onUPP[map[gold:950]]"), 1)
	want(t, "score while playing", text(b.data("getFarmMasterData")["score"]), "0")
	want(t, "result", text(b.ask(1, "endFarmMaster")), "2")
	want(t, "points", b.points(), 9)
	want(t, "points shown", b.spies[1].count("onAddMoney[1 anni2017 2 9]"), 1)
	b.said("bạn được 2 điểm và 2 Điểm Chu Niên")
	want(t, "ended again", text(b.ask(1, "endFarmMaster")), "2")
	want(t, "points kept", b.points(), 9)
	b.said("Hôm nay bạn đã chơi xong trò này")
	d = b.data("getFarmMasterData")
	want(t, "closed panel", text([]interface{}{d["score"], d["state"], d["pos"]}), "[2 0 [5 0]]")
	b.data("addFarmMasterTimes")
	want(t, "nothing sold after the end", b.gold(), 950)
	b.now = b.now.Add(24 * time.Hour)
	want(t, "a new day", text(b.data("getFarmMasterData")["score"]), "0")
}

func TestFarmRunsOutOfDynamite(t *testing.T) {
	b := newBench(t)
	b.dice = rand.New(rand.NewSource(4)).Intn
	m, used := b.data("getFarmMasterData")["map"].([][]int), 0
	for r := range m {
		for c := range m[r] {
			if m[r][c] == domain.Rock && used < 4 {
				b.data("clearRock", float64(r), float64(c))
				used++
			}
		}
	}
	want(t, "used", text(b.data("getFarmMasterData")["lastNum"]), "0")
	want(t, "refused once", b.spies[1].count("Đã hết Thuốc Nổ"), 1)
}

func TestScaleGame(t *testing.T) {
	b := newBench(t)
	d := b.data("getWeightMasterData")
	want(t, "start", text(d), "map[lastNum:3 openFlag:false score:0 state:1 steelyardArr:[0 0 0 0 0 0 0 0 0 0] steelyardWeight:0 stoneNum:0 targetWeight:2600 totalNum:3]")
	b.data("seeTheTrueWeight")
	b.said("không cần Nhìn Trộm")
	want(t, "no gold for nothing", b.gold(), 1000)
	for i := 0; i < 6; i++ {
		d = b.data("addStoneToSteelyard", 6.0)
	}
	want(t, "2400", text([]interface{}{d["steelyardWeight"], d["stoneNum"]}), "[2400 6]")
	b.dice = func(n int) int { return min(n-1, 36) }
	d = b.data("addStoneToSteelyard", 7.0)
	want(t, "covered below 2500", text(d["steelyardWeight"]), "2430")
	d = b.data("addStoneToSteelyard", 8.0)
	want(t, "covered above 2500", text(d["steelyardWeight"]), "2500")
	d = b.data("seeTheTrueWeight")
	want(t, "seen", text([]interface{}{d["steelyardWeight"], d["openFlag"]}), "[2523 true]")
	want(t, "paid for the look", b.gold(), 950)
	b.data("seeTheTrueWeight")
	want(t, "no second look", b.gold(), 950)
	d = b.data("removeStoneFromSteelyard", 7.0, 7.0)
	want(t, "one stone gone", text([]interface{}{d["steelyardArr"], d["steelyardWeight"], d["lastNum"], d["openFlag"]}), "[[6 6 6 6 6 6 0 8 0 0] 2480 2 false]")
	b.data("removeStoneFromSteelyard", 7.0, 7.0)
	b.said("Viên đá này không có trên Bàn Cân.")
	d = b.data("addWeightMasterTimes")
	want(t, "shovel", text([]interface{}{d["lastNum"], d["totalNum"], b.gold()}), "[3 4 930]")
	d = b.data("endWeightMasterGame")
	want(t, "end", text([]interface{}{d["steelyardWeight"], d["openFlag"], d["state"], d["score"]}), "[2486 true 0 10]")
	want(t, "points", b.points(), 17)
	want(t, "ended again", text(b.data("endWeightMasterGame")), text(d))
	want(t, "points kept", b.points(), 17)
}

func TestScaleLimits(t *testing.T) {
	b := newBench(t)
	for i := 0; i < 11; i++ {
		b.data("addStoneToSteelyard", 1.0)
	}
	want(t, "full", b.spies[1].count("Bàn Cân chỉ đặt được 10 viên đá."), 1)
	for i := 1; i <= 4; i++ {
		b.data("removeStoneFromSteelyard", 1.0, float64(i))
	}
	want(t, "no shovel", b.spies[1].count("Đã hết Xẻng"), 1)
	want(t, "stones", text(b.data("getWeightMasterData")["stoneNum"]), "7")
}

func TestCubeGame(t *testing.T) {
	b := newBench(t)
	d := b.data("getMagicCubeData")
	want(t, "turns", text([]interface{}{d["lastNum"], d["totalNum"], d["state"], d["score"]}), "[15 15 1 0]")
	moved := b.data("moveMagicCubeByClient", 0.0, 1.0, 0.0)
	mid, now := d["middle"].([][]int), moved["middle"].([][]int)
	want(t, "row moved", text(now[1]), text([]int{mid[1][1], mid[1][2], d["right"].([][]int)[1][0]}))
	want(t, "one used", text(moved["lastNum"]), "14")
	b.data("addmoveMagicCubeTimes")
	want(t, "move bought", b.gold(), 990)
	d = b.data("changeMagicCube")
	want(t, "new colour", d["replaceCube"] != moved["replaceCube"], true)
	want(t, "colour paid", b.gold(), 980)
	spare := d["replaceCube"].(int)
	row, col := -1, -1
	for i := 0; i < 9; i++ {
		if now[i/3][i%3] != spare {
			row, col = i/3, i%3
		}
	}
	d = b.data("replaceMagicCube", float64(row), float64(col))
	want(t, "swapped", [2]int{d["middle"].([][]int)[row][col], d["replaceCube"].(int)}, [2]int{spare, now[row][col]})
	want(t, "swap paid", b.gold(), 880)
	b.data("replaceMagicCube", 3.0, 0.0)
	want(t, "no gold for a refused swap", b.gold(), 880)
	for i := 0; i < 16; i++ {
		b.data("moveMagicCubeByClient", 1.0, 0.0, 1.0)
	}
	want(t, "out of moves", b.spies[1].count("đã hết số lần di chuyển"), 1)
	res := b.ask(1, "endMagicCubeGame").(int)
	want(t, "credited", b.points(), 7+res)
	want(t, "some points", res >= 5, true)
	d = b.data("getMagicCubeData")
	want(t, "closed", text([]interface{}{d["state"], d["score"]}), text([]int{0, res}))
}

func TestNoGold(t *testing.T) {
	b := newBench(t)
	c := b.chars.Get(1)
	c.Gold = 9
	_ = b.chars.Update(t.Context(), c)
	for i := 0; i < 6; i++ {
		b.data("addStoneToSteelyard", 6.0)
	}
	for method, total := range map[string]string{"addWeightMasterTimes": "3", "addmoveMagicCubeTimes": "15", "seeTheTrueWeight": "3", "changeMagicCube": "15"} {
		want(t, method, text(b.data(method)["totalNum"]), total)
	}
	want(t, "dynamite", text(b.data("addFarmMasterTimes")), "map[cnum:3 lnum:3]")
	want(t, "told", b.spies[1].count("Không đủ tiền vàng!"), 5)
	want(t, "gold", b.gold(), 9)
	want(t, "bound gold is not taken", b.chars.Get(1).GoldBind, 1000)
	want(t, "not seen", text(b.data("getWeightMasterData")["openFlag"]), "false")
}

func TestStorageFailures(t *testing.T) {
	b := newBench(t)
	b.data("getFarmMasterData")
	b.store.fail["save"] = errTest
	want(t, "not bought", text(b.data("addFarmMasterTimes")), "map[cnum:3 lnum:3]")
	want(t, "gold given back", b.gold(), 1000)
	want(t, "not told a new balance", b.spies[1].count("onUPP"), 0)
	want(t, "no new game", b.ask(1, "getMagicCubeData") == nil, true)
	delete(b.store.fail, "save")
	b.chars.FailNext(1)
	want(t, "gold not taken, nothing bought", text(b.data("addFarmMasterTimes")), "map[cnum:3 lnum:3]")
	b.store.fail["finish"] = errTest
	want(t, "not ended", text(b.ask(1, "endFarmMaster")), "0")
	want(t, "no points", b.points(), 7)
	delete(b.store.fail, "finish")
	b.chars.FailNext(1)
	want(t, "points not credited", text(b.ask(1, "endFarmMaster")), "0")
	want(t, "still open", text(b.data("getFarmMasterData")["state"]), "1")
	want(t, "ended later", text(b.ask(1, "endFarmMaster")), "1")
	want(t, "credited", b.points(), 8)
	b.store.fail["load"] = errTest
	want(t, "not read", b.ask(1, "getFarmMasterData") == nil, true)
	b.said(noteFailed)
}

func TestEverythingAtOnce(t *testing.T) {
	b := newBench(t)
	b.data("getWeightMasterData")
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b.ask(1, "addWeightMasterTimes")
			b.ask(1, "addStoneToSteelyard", 1.0)
		}()
	}
	wg.Wait()
	d := b.data("getWeightMasterData")
	want(t, "all bought and paid", text([]interface{}{d["totalNum"], d["stoneNum"], b.gold()}), "[11 8 840]")
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); b.ask(1, "endWeightMasterGame") }()
	}
	wg.Wait()
	want(t, "credited once", b.points(), 12)
}

func TestStrangeArguments(t *testing.T) {
	b := newBench(t)
	for _, args := range [][]interface{}{nil, {1.0}, {"1", 1.0}, {1.5, 1.0}, {1e300, 1.0}, {nil, nil}} {
		want(t, fmt.Sprint(args), b.ask(1, "openUpWasteland", args...) == nil, true)
	}
	want(t, "nothing stored", len(b.store.rows), 0)
	b.data("openUpWasteland", -1.0, 99.0)
	b.data("clearRock", -1.0, 99.0)
	b.data("replaceMagicCube", -1.0, 99.0)
	b.data("moveMagicCubeByClient", 5.0, -7.0, 9.0)
	b.data("addStoneToSteelyard", -1.0)
	b.data("removeStoneFromSteelyard", 0.0, -5.0)
	want(t, "gold", b.gold(), 1000)
}
