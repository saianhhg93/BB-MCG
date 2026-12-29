// Prizes of the original scripts, gold purchases, and the three awards after the event.
package expedition

import (
	"context"
	"fmt"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	appexpedition "mcgame-server/internal/application/expedition"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/expedition"
	"mcgame-server/internal/gamedata/predef"
)

func stageEnd(b *bench, at int) appcombat.StageBattleResult {
	last := b.log[at]
	return appcombat.StageBattleResult{StageFloor: last.boss.StageFloor, SpawnSlot: last.boss.SpawnSlot, PlayerIDs: last.roster, Won: true, EndedAt: b.now}
}

func TestWinsPayWhatTheOriginalScriptsPaid(t *testing.T) {
	never := func(n int) int { return n - 1 }
	for _, c := range []struct {
		area, fort int
		roll       func(int) int
		pve, seal  int
		expPct     int64
		goods      string
		stone      string
	}{
		{20, 1, never, 10, 0, 30, "[]", ""},
		{20, 100, nil, 20, 20, 120, "[{101 1 false}]", "1/1/7"},
		{8, 60, nil, 23, 30, 120, "[{102 2 false}]", "1/2/7"},
		{4, 100, nil, 40, 40, 180, "[{103 3 false}]", "2/2/7"},
		{2, 1, nil, 25, 45, 100, "[{104 4 false}]", "3/1/7"},
		{1, 100, nil, 110, 50, 220, "[{105 5 false}]", "4/2/7"},
		{20, 0, never, 150, 30, 500, "[{100 9 false} {4181 1 false}]", "1/1/7"},
		{8, 0, nil, 325, 40, 1000, "[{102 2 false} {4181 2 false}]", "2/1/7"},
		{8, 0, never, 325, 40, 1000, "[{100 9 false} {4181 2 false}]", "1/2/7"},
		{1, 0, never, 900, 70, 2500, "[{100 9 false} {4181 4 false} {4179 1 false}]", "4/3/7"},
	} {
		b := newBench(t, 0, 1)
		if c.roll != nil {
			b.roll = c.roll
		}
		name := fmt.Sprint(c.area, "/", c.fort)
		pay, err := b.h.War.PayWin(context.Background(), 1, c.area, c.fort)
		if err != nil {
			t.Fatal(err)
		}
		want(t, name+" hero points", pay.Pve, c.pve)
		want(t, name+" seal", pay.Seal, c.seal)
		want(t, name+" exp", pay.Exp, predef.BasicGetExp[100]*c.expPct/100)
		want(t, name+" goods", fmt.Sprint(pay.Goods), c.goods)
		want(t, name+" saved", b.chars.Get(1).PvePoint+b.chars.Get(1).StoneSealPoint, c.pve+c.seal)
		stones := ""
		if len(b.rec.stones) > 0 {
			stones = b.rec.stones[0]
		}
		want(t, name+" stone", stones, c.stone)
	}
}

func TestAFullBagGetsItsLootByMail(t *testing.T) {
	b := newBench(t, 0, 1)
	b.items.FillBag(1, 9999, 400)
	b.rec.full = true
	pay, err := b.h.War.PayWin(context.Background(), 1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	want(t, "mails", fmt.Sprint(b.rec.mails), "[105 4181 4179]")
	want(t, "mailed", pay.Goods[0].Mailed, true)
	want(t, "stone lost", pay.StoneLost, true)
	want(t, "text", b.h.summary(pay), fmt.Sprintf("Nhận 900 Điểm Anh Linh, %d kinh nghiệm, 70 điểm phong ấn, 5 V105 (gửi qua thư), 4 V4181 (gửi qua thư), 1 V4179 (gửi qua thư). "+
		"Túi Thiên Phú Thạch đã đầy nên không nhận được thạch rơi ra.", pay.Exp))
}

func TestGoldBuysFightsAndEndsTheRest(t *testing.T) {
	b := newBench(t, 0, 1)
	buy := func(what float64, pve bool) int64 {
		b.h.Buy(b.ctx(1), []interface{}{what, pve})
		return b.chars.Get(1).Gold
	}
	want(t, "no rest to end", buy(-2, true), int64(1000))
	want(t, "no sparring", buy(-1, false), int64(1000))
	want(t, "unknown", buy(-3, true), int64(1000))
	b.win(1, home, 1, false)
	want(t, "rest ended", buy(-2, true), int64(990))
	b.win(1, home, 2, false)
	want(t, "fight bought", buy(-1, true), int64(790))
	want(t, "limit", b.spies[1].got("onAddCrossContentionFlag")["PVE"].(dict)["validnum"], interface{}(21))
	want(t, "used", b.spies[1].got("onAddCrossContentionFlag")["PVE"].(dict)["fightnum"], interface{}(2))
	b.set(1, func(c *domainchar.Character) { c.Gold = 199 })
	want(t, "too poor", buy(-1, true), int64(199))
	b.set(1, func(c *domainchar.Character) { c.Gold = 1000 })
	b.now = opening.Add(37 * time.Hour)
	want(t, "event over", buy(-1, true), int64(1000))
}

func TestAwardsArePaidOnceAfterTheEvent(t *testing.T) {
	b := newBench(t, 0, 1, 2)
	ctx := context.Background()
	b.win(1, home, 1, false)
	b.now = opening.Add(2 * time.Hour)
	b.win(1, home, 100, false)
	b.now = opening.Add(5 * time.Hour)
	b.h.GiveUp(b.ctx(1), []interface{}{float64(home), float64(100)})
	b.hold(1, home, 0, 0)
	base := b.chars.Get(1).PvePoint
	claim := func(id int64, kind string) interface{} {
		none := map[string]int{appexpedition.KindFirst: 95, appexpedition.KindTime: 129, appexpedition.KindScore: 103}[kind]
		res, err := b.h.claim(kind, none, 1)(b.ctx(id), nil)
		if err != nil {
			t.Fatal(err)
		}
		if res == nil {
			return nil
		}
		if d := res.(dict); d["flag"] == false {
			return d["data"]
		}
		return true
	}
	want(t, "during the event", claim(1, appexpedition.KindFirst), nil)
	want(t, "told", b.spies[1].saw(appexpedition.NoteRunning), true)

	b.now = opening.Add(100 * time.Hour)
	b.h.show("onShowFirstOccupyAward", firstAward)(b.ctx(1), nil)
	points := b.spies[1].got("onShowFirstOccupyAward")["data"].(dict)[fmt.Sprint(home*10000)].(dict)
	want(t, "white points", points["1"], interface{}(1))
	want(t, "orange points", points["5"], interface{}(6))
	b.h.show("onShowTimeAward", timeAward)(b.ctx(1), nil)
	held := b.spies[1].got("onShowTimeAward")["data"].(dict)["time"].(dict)
	want(t, "white held to the end", held["1"], interface{}(float64((35*time.Hour + 58*time.Minute).Milliseconds())))
	want(t, "orange held for three hours", held["5"], interface{}(float64((3 * time.Hour).Milliseconds())))

	want(t, "first", claim(1, appexpedition.KindFirst), interface{}(true))
	want(t, "first pays", b.chars.Get(1).PvePoint-base, 70)
	want(t, "first again", claim(1, appexpedition.KindFirst), interface{}(95))
	want(t, "time", claim(1, appexpedition.KindTime), interface{}(true))
	want(t, "time pays", b.chars.Get(1).PvePoint-base, 70+35+18)
	want(t, "time again", claim(1, appexpedition.KindTime), interface{}(129))
	want(t, "a bystander", claim(2, appexpedition.KindTime), interface{}(129))
	want(t, "score below 90", claim(1, appexpedition.KindScore), interface{}(103))

	event := domain.EventAt(b.now).Key()
	for range 27 {
		_ = b.store.AddScore(ctx, event, home, []int64{1}, true)
	}
	_ = b.store.AddScore(ctx, event, home, []int64{1}, false)
	_ = b.store.AddScore(ctx, event, home, []int64{1}, false)
	want(t, "score 89", claim(1, appexpedition.KindScore), interface{}(103))
	_ = b.store.AddScore(ctx, event, home, []int64{1}, false)
	b.items.FillBag(1, 9999, 400)
	want(t, "full bag", claim(1, appexpedition.KindScore), nil)
	want(t, "nothing paid", b.chars.Get(1).PvePoint-base, 123)
	junk, _ := b.items.FindByCharacterID(ctx, 1)
	for _, it := range junk {
		_ = b.items.Delete(ctx, it.ID)
	}
	want(t, "score 90", claim(1, appexpedition.KindScore), interface{}(true))
	want(t, "score pays", b.chars.Get(1).PvePoint-base, 623)
	want(t, "score item", b.items.Total(4181), 1)
	want(t, "score again", claim(1, appexpedition.KindScore), interface{}(103))

	b.now = opening.AddDate(0, 0, 8)
	want(t, "the next week is new", len(must(b.h.War.War(ctx)).Holds), 0)
}

func TestTheOverviewHasTheShapeOfThePanel(t *testing.T) {
	b := newBench(t, 0, 1)
	b.win(1, home, 7, false)
	b.h.Overview(b.ctx(1), nil)
	seen := b.spies[1].got("onGetCrossContentionTotalState")
	want(t, "born", fmt.Sprint(seen["born"]), fmt.Sprintf("map[%d:[1]]", home))
	want(t, "unit", fmt.Sprint(seen["unit"]), "map[1:1]")
	want(t, "mine", fmt.Sprint(seen["my"]), fmt.Sprintf("map[%d:map[state:1]]", home*10000+7))
	want(t, "forts", fmt.Sprint(seen["ownInfo"]), fmt.Sprintf("map[%d:map[1:1]]", home))
	want(t, "nothing owned", len(seen["own"].(dict)), 0)
	want(t, "open", fmt.Sprint(seen["open"], seen["giveup"], seen["lvlType"], seen["originalServerId"]), "true true 4 1")
	want(t, "bosses", len(seen["boss"].(dict)), 39)
	b.h.LookBattles(b.ctx(1), nil)
	want(t, "log", b.spies[1].saw(fmt.Sprintf("bm:map[leader:P1] bosid:1 mid:%d om:map[leader:P1] rid:7", home)), true)
}
