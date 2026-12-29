// Rules of Chu Ma Điện: who may enter, when monsters stand, what a win and a chest pay, and what is refused or given back.
package demonhall

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	domain "mcgame-server/internal/domain/demonhall"
	"mcgame-server/internal/gamedata/predef"
)

func TestEntryIsRefused(t *testing.T) {
	cases := map[string]func(b *bench){
		"before":        func(b *bench) { b.now = opening.Add(-time.Second) },
		"after 13:05":   func(b *bench) { b.now = opening.Add(5 * time.Minute) },
		"channel":       func(b *bench) { b.conns[1].SetChannelID(1) },
		"other channel": func(b *bench) { b.conns[2].SetChannelID(1) },
		"far member":    func(b *bench) { b.conns[2].SetSceneInfo(9, 2) },
		"offline":       func(b *bench) { b.srv.RemoveConnection(3) },
		"in battle":     func(b *bench) { b.battles.active[3] = true },
		"afk member":    func(b *bench) { b.groups[1].Members[2].AFK = true },
		"not leader":    func(b *bench) { b.groups[1].LeaderID = 2 },
		"no group":      func(b *bench) { delete(b.groups, 1) },
		"db down":       func(b *bench) { b.store.fail = errDown },
		"level": func(b *bench) {
			c := b.chars.Get(2)
			c.Level = 119
			_ = b.chars.Update(context.Background(), c)
		},
	}
	for name, spoil := range cases {
		b := newBench(t, 1)
		spoil(b)
		b.enter(1)
		if b.mapOf(1) != domain.HomeMapID || len(b.store.rows["2026-03-04"]) != 0 {
			t.Fatalf("%s: entered", name)
		}
	}
}

func TestFiveTeamsOnceADay(t *testing.T) {
	b := newBench(t, 6)
	var wg sync.WaitGroup
	for team := 0; team < 6; team++ {
		wg.Add(1)
		go func(id int64) { defer wg.Done(); b.enter(id) }(int64(team*10 + 1))
	}
	wg.Wait()
	inside := 0
	for id := range b.conns {
		if b.mapOf(id) == domain.MapID {
			inside++
		}
	}
	want(t, "inside", inside, 15)
	b = newBench(t, 1)
	b.enter(1)
	b.h.Script(b.ctx(2), 2, leaveYes)
	want(t, "left", b.mapOf(2), domain.HomeMapID)
	want(t, "leaving saved", b.store.get(2).Left, true)
	b.h.Script(b.ctx(1), 1, leaveYes)
	b.h.Script(b.ctx(3), 3, leaveYes)
	b.enter(1)
	want(t, "second entry", b.mapOf(1), domain.HomeMapID)
}

func TestTimetable(t *testing.T) {
	b := newBench(t, 1)
	b.roll = func(n int) int { return n - 1 }
	b.enter(1)
	for _, step := range []struct {
		at                          time.Duration
		mobs, leaders, king, chests int
	}{
		{6*time.Minute + 59*time.Second, 0, 0, 0, 0}, {7 * time.Minute, 3, 0, 0, 0}, {15 * time.Minute, 3, 3, 0, 0},
		{34*time.Minute + 59*time.Second, 3, 3, 0, 0}, {35 * time.Minute, 3, 3, 1, 0}, {time.Hour, 0, 0, 0, 0},
	} {
		b.at(step.at)
		want(t, fmt.Sprint("mobs ", step.at), b.count(domain.EliteNPC), step.mobs)
		want(t, fmt.Sprint("leaders ", step.at), b.count(domain.LeaderNPC), step.leaders)
		want(t, fmt.Sprint("king ", step.at), b.count(domain.KingNPC), step.king)
		want(t, fmt.Sprint("chests ", step.at), b.count(domain.ChestNPC), step.chests)
	}
	want(t, "sent home at 14:00", b.mapOf(1), domain.HomeMapID)
	list := map[string]interface{}{}
	b.at(36 * time.Minute)
	b.h.AddTo(list, domain.MapID, 1)
	b.h.AddTo(list, 61, domain.ChannelID)
	want(t, "other places", len(list), 0)
	b.h.AddTo(list, domain.MapID, domain.ChannelID)
	want(t, "hall", len(list), 13)
}

func TestWinPaysEveryoneAndRespawns(t *testing.T) {
	b := newBench(t, 1)
	b.roll = func(n int) int { return n - 1 }
	b.enter(1)
	b.at(8 * time.Minute)
	b.h.Click(b.ctx(2), 2, b.spawnOf(domain.EliteNPC))
	want(t, "member cannot start", len(b.battles.log), 0)
	exp, silver := b.chars.Get(2).CumulativeExpCapped(), b.chars.Get(2).MoneyBind
	b.kill(1, domain.EliteNPC)
	want(t, "fighters", len(b.battles.log[0].roster), 3)
	want(t, "enemies", len(b.battles.log[0].enemies), 3)
	want(t, "silver", b.chars.Get(2).MoneyBind-silver, predef.BasicGetMoney[150]*40/100)
	if b.chars.Get(2).CumulativeExpCapped() <= exp {
		t.Fatal("no experience")
	}
	want(t, "down", b.count(domain.EliteNPC), 2)
	b.at(12*time.Minute + 59*time.Second)
	want(t, "still down", b.count(domain.EliteNPC), 2)
	b.at(13 * time.Minute)
	want(t, "back", b.count(domain.EliteNPC), 3)
	want(t, "no medal from small ones", len(b.rec.medals), 0)
}

func TestOneTeamPerMonsterAndLoss(t *testing.T) {
	b := newBench(t, 2)
	b.roll = func(n int) int { return n - 1 }
	b.enter(1, 11)
	b.at(8 * time.Minute)
	target := b.spawnOf(domain.GuardNPC)
	b.h.Click(b.ctx(1), 1, target)
	b.h.Click(b.ctx(11), 11, target)
	want(t, "battles", len(b.battles.log), 1)
	silver := b.chars.Get(1).MoneyBind
	b.finish(false)
	want(t, "loss pays nothing", b.chars.Get(1).MoneyBind, silver)
	b.h.Click(b.ctx(11), 11, target)
	want(t, "free again", len(b.battles.log), 2)
	b.battles.active = map[int64]bool{}
	for _, id := range []int64{11, 12, 13} {
		b.conns[id].ClearBattle()
	}
	b.at(9 * time.Minute)
	b.h.Click(b.ctx(1), 1, target)
	want(t, "stale battle released", len(b.battles.log), 3)
	b.finish(false)
	b.battles.fail = errDown
	b.h.Click(b.ctx(1), 1, target)
	b.battles.fail = nil
	b.h.Click(b.ctx(1), 1, target)
	want(t, "failed start released", len(b.battles.log), 4)
}

func TestLateWinsPayNothing(t *testing.T) {
	b := newBench(t, 1)
	b.roll = func(n int) int { return n - 1 }
	b.enter(1)
	b.at(34 * time.Minute)
	b.h.Click(b.ctx(1), 1, b.spawnOf(domain.LeaderNPC))
	silver := b.chars.Get(1).MoneyBind
	b.at(35 * time.Minute)
	b.finish(true)
	want(t, "first wave after 13:35", b.chars.Get(1).MoneyBind, silver)
	want(t, "second wave untouched", b.count(domain.LeaderNPC), 3)
	b.at(59 * time.Minute)
	b.h.Click(b.ctx(1), 1, b.spawnOf(domain.KingNPC))
	b.at(time.Hour)
	want(t, "fighters are not pulled out", b.mapOf(1), domain.MapID)
	b.finish(true)
	want(t, "king after 14:00", b.chars.Get(1).MoneyBind, silver)
	b.at(time.Hour + 5*time.Second)
	want(t, "home", b.mapOf(1), domain.HomeMapID)
	want(t, "no chest", b.count(domain.ChestNPC), 0)
}

func TestKingChestsAndRestart(t *testing.T) {
	b := newBench(t, 2)
	b.roll = func(n int) int { return 0 }
	b.enter(1, 11)
	b.at(36 * time.Minute)
	b.kill(1, domain.KingNPC)
	want(t, "achievements", len(b.rec.achs), 3)
	want(t, "medals above 144", len(b.rec.medals), 3)
	want(t, "loot", b.items.Total(1661), 6)
	want(t, "monsters flee", b.count(domain.EliteNPC)+b.count(domain.LeaderNPC)+b.count(domain.KingNPC), 0)
	want(t, "chests", b.count(domain.ChestNPC), 25)
	if !b.spies[12].saw("đã tiêu diệt Chu Ma Vương") {
		t.Fatal("king not announced")
	}
	b.boot(b.h.Data)
	b.at(37 * time.Minute)
	want(t, "chests after a restart", b.count(domain.ChestNPC), 25)
	want(t, "king stays dead", b.count(domain.KingNPC), 0)
	chest := b.spawnOf(domain.ChestNPC)
	var wg sync.WaitGroup
	for _, id := range []int64{1, 2, 11} {
		wg.Add(1)
		go func(id int64) { defer wg.Done(); _, _ = b.h.Hall.OpenChest(context.Background(), id, chest) }(id)
	}
	wg.Wait()
	want(t, "one opener", b.items.Total(1662), 1)
	want(t, "chest gone", b.count(domain.ChestNPC), 24)
	b.h.Click(b.ctx(12), 12, b.spawnOf(domain.ChestNPC))
	want(t, "opened", b.items.Total(1662), 2)
	want(t, "sent out", b.mapOf(12), domain.HomeMapID)
	if _, err := b.h.Hall.OpenChest(context.Background(), 12, b.spawnOf(domain.ChestNPC)); err == nil {
		t.Fatal("second chest")
	}
	if _, err := b.h.Hall.OpenChest(context.Background(), 999, b.spawnOf(domain.ChestNPC)); err == nil {
		t.Fatal("stranger opened a chest")
	}
	b.at(41 * time.Minute)
	want(t, "chests last five minutes", b.count(domain.ChestNPC), 0)
	want(t, "everyone home", b.mapOf(13), domain.HomeMapID)
}

func TestChestFailuresGiveTheClaimBack(t *testing.T) {
	b, ctx := newBench(t, 1), context.Background()
	b.enter(1)
	b.at(36 * time.Minute)
	b.kill(1, domain.KingNPC)
	b.items.FillBag(1, 9999, 400)
	if _, err := b.h.Hall.OpenChest(ctx, 1, b.spawnOf(domain.ChestNPC)); err == nil || b.store.get(1).ChestOpened {
		t.Fatalf("full bag: %v", err)
	}
	want(t, "chest kept", b.count(domain.ChestNPC), 25)
	b.chars.FailNext(1)
	if _, err := b.h.Hall.OpenChest(ctx, 2, b.spawnOf(domain.ChestNPC)); err == nil || b.store.get(2).ChestOpened || b.items.Total(1662) != 0 {
		t.Fatalf("not saved: %v", err)
	}
	if _, err := b.h.Hall.OpenChest(ctx, 2, b.spawnOf(domain.ChestNPC)); err != nil {
		t.Fatal(err)
	}
}

func TestFullBagLootGoesByMail(t *testing.T) {
	b := newBench(t, 1)
	b.enter(1)
	b.items.FillBag(1, 9999, 400)
	b.at(16 * time.Minute)
	b.kill(1, domain.LeaderNPC)
	want(t, "mails", fmt.Sprint(b.rec.mails), "[1661]")
	want(t, "others got it", b.items.Total(1661), 2)
}

func TestKingSurvivesAFailedSave(t *testing.T) {
	b := newBench(t, 1)
	b.enter(1)
	b.at(36 * time.Minute)
	b.h.Click(b.ctx(1), 1, b.spawnOf(domain.KingNPC))
	b.store.fail = errDown
	b.finish(true)
	want(t, "chests", b.count(domain.ChestNPC), 25)
	b.store.fail = nil
	b.at(36*time.Minute + 5*time.Second)
	want(t, "saved later", b.store.king["2026-03-04"].IsZero(), false)
}

func TestSweepAndReconnect(t *testing.T) {
	b := newBench(t, 2)
	b.roll = func(n int) int { return n - 1 }
	b.enter(1)
	b.TransportPlayer(11, domain.MapID, 1, 1)
	b.at(8 * time.Minute)
	want(t, "stranger", b.mapOf(11), domain.HomeMapID)
	b.srv.RemoveConnection(2)
	b.srv.GetSceneManager().RemoveFromScene(domain.ChannelID, domain.MapID, 2)
	b.at(9 * time.Minute)
	want(t, "offline is not leaving", b.store.get(2).Left, false)
	b.connect(2, domain.MapID, 1)
	b.at(9*time.Minute + 5*time.Second)
	want(t, "may switch back", b.mapOf(2), domain.MapID)
	sm := b.srv.GetSceneManager()
	sm.RemoveFromScene(1, domain.MapID, 2)
	b.conns[2].SetChannelID(domain.ChannelID)
	sm.AddToScene(domain.ChannelID, domain.MapID, b.conns[2])
	b.at(10 * time.Minute)
	if !b.spies[2].saw("onNpcOn") {
		t.Fatal("monsters not shown after switching back")
	}
	b.srv.RemoveConnection(3)
	sm.RemoveFromScene(domain.ChannelID, domain.MapID, 3)
	b.connect(3, domain.MapID, 1)
	b.at(11 * time.Minute)
	b.at(12 * time.Minute)
	want(t, "still within the grace", b.mapOf(3), domain.MapID)
	b.at(12*time.Minute + 30*time.Second)
	want(t, "stayed on the wrong channel", b.mapOf(3), domain.HomeMapID)
	b.TransportPlayer(1, 9, 1, 1)
	b.at(13 * time.Minute)
	want(t, "walked out", b.store.get(1).Left, true)
	b.TransportPlayer(1, domain.MapID, 1, 1)
	b.at(13*time.Minute + 5*time.Second)
	want(t, "came back", b.mapOf(1), domain.HomeMapID)
}

func TestAmbushOnlyBeforeTheLeaders(t *testing.T) {
	b := newBench(t, 1)
	b.enter(1)
	b.at(6 * time.Minute)
	want(t, "too early", len(b.battles.log), 0)
	b.at(8 * time.Minute)
	want(t, "ambushed", len(b.battles.log), 1)
	want(t, "whole team", len(b.battles.log[0].roster), 3)
	b.finish(true)
	b.at(8*time.Minute + 5*time.Second)
	want(t, "breather", len(b.battles.log), 1)
	b.at(16 * time.Minute)
	want(t, "no ambush later", len(b.battles.log), 1)
}

func TestClickRouting(t *testing.T) {
	b := newBench(t, 1)
	for _, npc := range []int{1776, 1778, 910000000, 910000100} {
		if !b.h.Click(b.ctx(1), 1, npc) {
			t.Fatalf("npc %d not handled", npc)
		}
	}
	if b.h.Click(b.ctx(1), 1, 283) || b.h.Click(b.ctx(1), 1, 900000000) || b.h.Script(b.ctx(1), 1, "fishing_enter") {
		t.Fatal("took something foreign")
	}
	if !b.h.Script(b.ctx(1), 1, "chu_ma_dien_guide_1776") {
		t.Fatal("guide not handled")
	}
}
