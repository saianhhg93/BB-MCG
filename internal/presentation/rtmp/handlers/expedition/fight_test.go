// Who may attack what and when, what an attack costs, and what a win or a loss leaves behind.
package expedition

import (
	"context"
	"fmt"
	"testing"
	"time"

	appexpedition "mcgame-server/internal/application/expedition"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/expedition"
	domaingroup "mcgame-server/internal/domain/group"
)

func neighbour() int {
	for area := domain.FirstOuter; area <= domain.LastArea; area++ {
		if area != home && domain.Reachable(area, home, func(a int) bool { return a == home }) {
			return area
		}
	}
	return 0
}

func TestAFortIsARealBattleAndFallsToTheWholeTeam(t *testing.T) {
	b := newBench(t, 3)
	want(t, "battle", b.attack(1, home, 100, false), true)
	fight := b.log[0]
	want(t, "team", fmt.Sprint(fight.roster), "[1 2 3]")
	want(t, "guards", len(fight.enemies), 3)
	want(t, "lead", fight.enemies[0].Name, "C1536")
	want(t, "soldier", fight.enemies[2].Name, "C1537")
	want(t, "guard npc", fight.boss.BossNID, 2031)
	want(t, "nothing held yet", len(b.store.holds["2026-03-06"]), 0)
	b.end(0, true)
	for id := int64(1); id <= 3; id++ {
		want(t, "hero points", b.chars.Get(id).PvePoint, 20)
		want(t, "points shown", b.spies[id].saw("onUPP[map[pvePoint:20"), true)
		want(t, "news", b.spies[id].saw("onCrossContentionBattleInfo"), true)
	}
	b.h.Area(b.ctx(2), []interface{}{float64(home)})
	fort := b.spies[2].got("onGetCrossContentionSingleState")["mData"].(dict)["100"].(dict)
	want(t, "occupied", fort["state1"], interface{}(1))
	want(t, "holders", fort["members"].(dict)["len"], interface{}(3))
	want(t, "leader first", fort["members"].(dict)["head"].(dict)["obj"], interface{}(int64(1)))
	want(t, "portrait", fort["members"].(dict)["head"].(dict)["iconCode"], interface{}(int64(4130220000324)))
	b.now = b.now.Add(time.Hour)
	want(t, "own fort attacked", b.attack(1, home, 100, false), false)
}

func TestTheEventIsClosedOutsideFridayNoonToSaturdayNight(t *testing.T) {
	b := newBench(t, 0, 1)
	for _, at := range []time.Time{opening.Add(-time.Second), opening.Add(36 * time.Hour), opening.Add(35*time.Hour + 59*time.Minute)} {
		b.now = at
		want(t, "attack at "+at.String(), b.attack(1, domain.EventAt(at).HomeArea(), 1, false), false)
	}
	want(t, "told when", b.spies[1].saw("12:00 thứ sáu"), true)
	b.now = opening.Add(35*time.Hour + 58*time.Minute)
	want(t, "last minute", b.attack(1, home, 1, false), true)
	b.now = b.now.Add(2 * time.Minute)
	b.end(0, true)
	want(t, "late win held", len(b.store.holds["2026-03-06"]), 0)
	want(t, "late win paid", b.chars.Get(1).PvePoint, 0)
	want(t, "late win told", b.spies[1].saw("không được tính"), true)
}

func TestSixtyFortsOpenTheNextAreasAndTheBoss(t *testing.T) {
	b := newBench(t, 0, 1, 2)
	next := neighbour()
	want(t, "neighbour at the start", b.attack(1, next, 1, false), false)
	b.hold(9, home, 1, 59)
	want(t, "neighbour with 59", b.attack(1, next, 1, false), false)
	want(t, "boss with 59", b.attack(1, home, 0, true), false)
	b.hold(9, home, 60, 60)
	want(t, "neighbour with 60", b.attack(1, next, 1, false), true)
	b.end(0, false)
	b.win(2, home, 0, true)
	want(t, "boss prize", b.chars.Get(2).PvePoint, 150)
	b.now = b.now.Add(time.Hour)
	want(t, "boss a second time", b.attack(1, home, 0, true), false)
	want(t, "told the boss is dead", b.spies[1].saw("đã bị tiêu diệt trong tuần này"), true)
	want(t, "boss next door", b.attack(1, next, 0, true), false)
	b.h.Overview(b.ctx(1), nil)
	seen := b.spies[1].got("onGetCrossContentionTotalState")
	dead := seen["boss"].(dict)[fmt.Sprint(home)].(dict)["data"].([]interface{})[0].(dict)
	want(t, "boss shown dead", dead["state"], interface{}(2))
	want(t, "area owned", seen["own"].(dict)[fmt.Sprint(home)], interface{}(1))
	want(t, "boss is no fort", seen["ownInfo"].(dict)[fmt.Sprint(home)].(dict)["1"], interface{}(60))
	b.store.holds["2026-03-06"][0].CharID = 1
	b.h.GiveUp(b.ctx(1), []interface{}{float64(home), float64(1)})
	want(t, "given up", b.spies[1].got("onCrossContentionGiveUp")["flag"], interface{}(true))
	want(t, "neighbour with 59 again", b.attack(1, next, 1, false), false)
}

func TestTwentyFightsADayWithTenMinutesOfRest(t *testing.T) {
	b := newBench(t, 0, 1)
	for fort := 1; fort <= 20; fort++ {
		b.win(1, home, fort, false)
		want(t, "no rest", b.attack(1, home, fort+1, false), false)
		b.now = b.now.Add(10*time.Minute - time.Second)
		want(t, "rest cut short", b.attack(1, home, fort+1, false), false)
		b.now = b.now.Add(time.Second)
	}
	want(t, "fight 21", b.attack(1, home, 21, false), false)
	want(t, "told", b.spies[1].saw("đã hết lượt"), true)
	b.h.Overview(b.ctx(1), nil)
	pve := b.spies[1].got("onGetCrossContentionTotalState")["flag"].(dict)["PVE"].(dict)
	want(t, "used", pve["fightnum"], interface{}(20))
	want(t, "today", pve["timenow"], pve["timestr"])
	b.now = opening.Add(12 * time.Hour)
	want(t, "Saturday", b.attack(1, home, 21, false), true)
}

func TestEveryFighterMustBeFit(t *testing.T) {
	b := newBench(t, 3, 4)
	for name, spoil := range map[string]func(on bool){
		"level 49": func(on bool) {
			b.set(3, func(c *domainchar.Character) { c.Level = map[bool]int{true: 49, false: 100}[on] })
		},
		"no health": func(on bool) {
			b.set(3, func(c *domainchar.Character) { c.CurrentHP = map[bool]int{true: 0, false: 100}[on] })
		},
		"dungeon":    func(on bool) { b.conns[1].SetSceneInfo(map[bool]int{true: 47, false: 9}[on], 1) },
		"arena":      func(on bool) { b.conns[1].SetSceneInfo(map[bool]int{true: 110, false: 9}[on], 1) },
		"other call": func(on bool) { b.groups[1].LeaderID = map[bool]int64{true: 2, false: 1}[on] },
	} {
		spoil(true)
		want(t, name, b.attack(1, home, 1, false), false)
		spoil(false)
	}
	for _, target := range [][2]int{{0, 1}, {40, 1}, {home, 101}, {home, -1}, {home, 0}} {
		want(t, fmt.Sprint("target ", target), b.attack(1, target[0], target[1], false), false)
	}
	want(t, "alone", b.attack(4, home, 1, false), true)
	want(t, "in battle", b.attack(4, home, 2, false), false)
	b.end(0, true)
	b.groups[4] = &domaingroup.Group{LeaderID: 1}
	b.groups[1].Members = append(b.groups[1].Members, domaingroup.Member{CharID: 4})
	want(t, "tired fourth member", b.attack(1, home, 2, false), false)
	want(t, "told who", b.spies[1].saw("P4 còn phải chỉnh đốn 10 phút"), true)
	b.now = b.now.Add(10 * time.Minute)
	want(t, "after the rest", b.attack(1, home, 2, false), true)
	for id := int64(1); id <= 3; id++ {
		a, err := b.h.War.AttemptsOf(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		want(t, "refused attacks cost nothing", a.Used, 1)
	}
}

func TestABattleThatDoesNotStartCostsNothing(t *testing.T) {
	b := newBench(t, 2)
	b.broken = errDown
	want(t, "battle", b.attack(1, home, 1, false), false)
	b.broken = nil
	want(t, "at once again", b.attack(1, home, 1, false), true)
	a, _ := b.h.War.AttemptsOf(context.Background(), 2)
	want(t, "attempts of the second", a.Used, 1)
}

func TestTheFirstTeamKeepsTheFortAndTheBossPrize(t *testing.T) {
	b := newBench(t, 0, 1, 2)
	want(t, "both attack", b.attack(1, home, 5, false) && b.attack(2, home, 5, false), true)
	b.end(0, true)
	b.end(1, true)
	want(t, "holders", len(b.store.holds["2026-03-06"]), 1)
	want(t, "guards still pay", b.chars.Get(2).PvePoint, 10)
	want(t, "told", b.spies[2].saw("nhóm khác chiếm được"), true)
	b.hold(9, home, 6, 70)
	b.now = b.now.Add(time.Hour)
	want(t, "both attack the boss", b.attack(1, home, 0, true) && b.attack(2, home, 0, true), true)
	b.end(2, true)
	b.end(3, true)
	want(t, "boss pays the first", b.chars.Get(1).PvePoint, 160)
	want(t, "boss pays nobody else", b.chars.Get(2).PvePoint, 10)
}

func TestABattleOfLastWeekDoesNotCountThisWeek(t *testing.T) {
	b := newBench(t, 0, 1)
	b.attack(1, home, 1, false)
	b.now = opening.AddDate(0, 0, 7).Add(time.Minute)
	b.end(0, true)
	want(t, "held", len(b.store.holds["2026-03-13"]), 0)
	want(t, "paid", b.chars.Get(1).PvePoint, 0)
}

func TestGuardsGrowWithTheColourOfTheFort(t *testing.T) {
	b := newBench(t, 0, 1, 2)
	b.set(1, func(c *domainchar.Character) { c.Level = 130 })
	b.set(2, func(c *domainchar.Character) { c.Level = 130 })
	b.attack(1, home, 1, false)
	b.attack(2, home, 100, false)
	white, orange := b.log[0].enemies[0], b.log[1].enemies[0]
	want(t, "same level", white.Level, orange.Level)
	want(t, "orange has 40% more life", (orange.Life*10+white.Life/2)/white.Life, 14)
}

func TestALossOnlyBringsABattlePoint(t *testing.T) {
	b := newBench(t, 0, 1)
	b.attack(1, home, 1, false)
	b.end(0, false)
	want(t, "held", len(b.store.holds["2026-03-06"]), 0)
	want(t, "paid", b.chars.Get(1).PvePoint, 0)
	b.h.show("onShowScoreAward", scoreAward)(b.ctx(1), nil)
	row := b.spies[1].got("onShowScoreAward")["data"].(dict)[fmt.Sprint(home)].(dict)
	want(t, "wins", row["win"], interface{}(0))
	want(t, "losses", row["loss"], interface{}(1))
}

func TestNewsWaitsForTheBattleScreen(t *testing.T) {
	b := newBench(t, 0, 1)
	b.attack(1, home, 1, false)
	b.h.OnStageBattleEnd(context.Background(), stageEnd(b, 0))
	want(t, "shown during the battle", b.spies[1].saw("Điểm Anh Linh"), false)
	b.h.AfterBattle(context.Background(), 1)
	want(t, "battle still on", b.spies[1].saw("Điểm Anh Linh"), false)
	b.conns[1].ClearBattle()
	b.h.AfterBattle(context.Background(), 1)
	want(t, "shown after", b.spies[1].saw("Nhận 10 Điểm Anh Linh"), true)
	b.h.AfterBattle(context.Background(), 1)
	n := 0
	for _, m := range b.spies[1].msgs {
		if m == "onAddMoney[1 pvePoint 10 10]" {
			n++
		}
	}
	want(t, "shown once", n, 1)
}

func TestAFailingDatabaseChangesNothing(t *testing.T) {
	b := newBench(t, 0, 1)
	b.store.fail = errDown
	want(t, "attack", b.attack(1, home, 1, false), false)
	b.h.Overview(b.ctx(1), nil)
	want(t, "panel", b.spies[1].got("onGetCrossContentionTotalState") == nil, true)
	b.store.fail = nil
	b.attack(1, home, 1, false)
	b.store.fail = errDown
	b.end(0, true)
	want(t, "win without a fort is not paid", b.chars.Get(1).PvePoint, 0)
	b.h.GiveUp(b.ctx(1), []interface{}{float64(home), float64(1)})
	want(t, "give up", b.spies[1].got("onCrossContentionGiveUp")["data"], interface{}(138))
}

func TestOnlyAHolderGivesAFortUp(t *testing.T) {
	b := newBench(t, 2, 3)
	b.win(1, home, 1, false)
	give := func(id int64) interface{} {
		b.h.GiveUp(b.ctx(id), []interface{}{float64(home), float64(1)})
		return b.spies[id].got("onCrossContentionGiveUp")["flag"]
	}
	want(t, "a stranger", give(3), interface{}(false))
	want(t, "why", b.spies[3].got("onCrossContentionGiveUp")["data"], interface{}(142))
	want(t, "one holder", give(1), interface{}(true))
	want(t, "still held", b.attack(3, home, 1, false), false)
	want(t, "the other", give(2), interface{}(true))
	b.win(3, home, 1, false)
	b.now = opening.Add(37 * time.Hour)
	want(t, "after the event", give(3), interface{}(false))
	var first []bool
	for _, h := range b.store.holds["2026-03-06"] {
		first = append(first, h.First)
	}
	want(t, "only the first team was first", fmt.Sprint(first), "[true true false]")
	want(t, "log", len(battles(must(b.h.War.War(context.Background())))), 2)
}

func must(w *appexpedition.War, err error) *appexpedition.War {
	if err != nil {
		panic(err)
	}
	return w
}
