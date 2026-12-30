// Which enemy attacks first, squads on the march, uneven wounds, and two matches at the same time.
package asura

import (
	"testing"
	"time"

	appasura "mcgame-server/internal/application/asura"
	domain "mcgame-server/internal/domain/asura"
	combatdomain "mcgame-server/internal/domain/combat"
)

func TestTheAlarmChoosesWell(t *testing.T) {
	b := started(t)
	b.put(1, 4840, 400)
	b.put(2, 4840, 400)
	b.at(clock(16, 0, 2))
	want(t, "one soldier each", len(b.bouts), 2)
	want(t, "not the same", b.bouts[0].battle.BossCtx.SpawnSlot != b.bouts[1].battle.BossCtx.SpawnSlot, true)
	b = started(t)
	b.put(1, 3100, 400)
	for i := 0; i < 22 && len(b.bouts) == 0; i++ {
		b.at(b.now.Add(2 * time.Second))
	}
	want(t, "attacked among the own soldiers", len(b.bouts), 1)
	b = started(t)
	for i := 0; i < 4; i++ {
		b.besiege(1, demonTower)
		b.hit(1, demonTower)
		b.win(i)
	}
	b.now = b.now.Add(20 * time.Second)
	b.besiege(1, demonTower)
	for i := 0; i < 30 && len(b.bouts) == 4; i++ {
		b.at(b.now.Add(2 * time.Second))
	}
	want(t, "attacked beside a ruin", len(b.bouts), 5)
}

func TestSquadsKeepMarching(t *testing.T) {
	b := started(t)
	for i := 0; i < 5; i++ {
		b.at(b.now.Add(2 * time.Second))
	}
	want(t, "ten seconds on the way", b.unit(1000).X(), 1708)
}

func TestTheSecondLineLooksDifferent(t *testing.T) {
	b := started(t)
	b.besiege(1, demonSoldier)
	b.besiege(2, demonSoldier+3)
	b.hit(1, demonSoldier)
	b.hit(2, demonSoldier+3)
	want(t, "creatures", [2]int{b.bouts[0].enemies[0].ID, b.bouts[1].enemies[0].ID}, [2]int{1348, 1466})
}

func TestUnevenWoundsAreFinished(t *testing.T) {
	b := started(t)
	for i := 0; i < 4; i++ {
		b.besiege(1, demonSoldier)
		b.hit(1, demonSoldier)
		b.finish(i, false, b.bouts[i].battle.BossCtx.Rules.LeadHP*(6+i)/11)
	}
	b.besiege(1, demonSoldier)
	b.hit(1, demonSoldier)
	b.win(4)
	want(t, "point", b.fighter(1).Score, 1)
}

func TestTwoMatchesDoNotMix(t *testing.T) {
	b := newBench(t)
	b.conns[3].SetChannelID(5)
	b.conns[4].SetChannelID(5)
	b.join(1, 2, 3, 4)
	b.at(clock(16, 0, 0))
	want(t, "arenas", [2]int{b.fighter(1).Arena, b.fighter(3).Arena}, [2]int{0, 1})
	b.fighter(1).Score, b.fighter(2).Score, b.fighter(3).Score, b.fighter(4).Score = 1, 2, 30, 40
	_, _ = b.h.GetPanelData(b.ctx(1), nil)
	scores := b.spies[1].obj("onDataGetPanelData")["battle"].(object)
	want(t, "points of one match", scores["scoreA"].(int)+scores["scoreB"].(int), 3)
	b.put(1, 3000, 1500)
	b.put(3, 3000, 1500)
	b.put(4, 3000, 1500)
	want(t, "no duel across channels", b.h.Attack(b.ctx(1), 1, 3) || b.h.Attack(b.ctx(1), 1, 4), false)
	want(t, "duel of the second match", b.h.Attack(b.ctx(3), 3, 4), true)
	b.endDuel(0, combatdomain.SidePlayer)
	_, _ = b.h.GetPanelData(b.ctx(3), nil)
	scores = b.spies[3].obj("onDataGetPanelData")["battle"].(object)
	want(t, "kills count for the camp", scores["scoreA"].(int)+scores["scoreB"].(int), 71)
	b.put(1, 300, 1000)
	b.at(clock(16, 0, 30))
	b.active[1] = true
	b.conns[1].SetBattleID("x")
	delete(b.h.shown, b.conns[1].ID)
	before := b.spies[1].count("onGetDotaData")
	b.at(clock(16, 0, 40))
	want(t, "no field during a battle", b.spies[1].count("onGetDotaData"), before)
	delete(b.active, 1)
	b.conns[1].ClearBattle()
	b.at(clock(16, 0, 42))
	for i := 0; i < 22; i++ {
		b.besiege(2, demonCity)
		b.hit(2, demonCity)
		b.win(len(b.bouts) - 1)
	}
	news := b.spies[3].count("onDotaSynchroData")
	b.h.publish(appasura.Report{Arena: 0, Changed: []*domain.Unit{b.unit(demonTower)}}, b.now, b.h.present())
	want(t, "news of one match", b.spies[3].count("onDotaSynchroData"), news)
	b.at(clock(16, 0, 44))
	want(t, "first match over", b.spies[1].count("onDotaGameEnd"), 1)
	want(t, "second goes on", b.spies[3].count("onDotaGameEnd"), 0)
	b.conns[1].SetChannelID(5)
	b.at(clock(16, 0, 46))
	want(t, "not a guest elsewhere", b.mapOf(1), domain.HomeMapID)
}
