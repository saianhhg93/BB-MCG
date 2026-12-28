// FIX_82 end to end: a team enters Sunken City, clears five stages, loses air, runs out of time, steps out and comes back.
package npc_test

import (
	"context"
	"slices"
	"testing"
	"time"

	appsunken "mcgame-server/internal/application/sunken"
	combatdomain "mcgame-server/internal/domain/combat"
)

func TestFix82_WholeRunThreePlayers(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("2,9,14,23")
	if ok, _ := c.enterCity(2); ok {
		t.Fatal("a member who is not the leader opened the run")
	}
	if ok, key := c.enterCity(1); !ok {
		t.Fatalf("entry refused: %s", key)
	}
	paid := 0
	for stage, floor := range []struct{ npc, fights, mapID int }{{2653, 4, 622}, {2673, 3, 630}, {2680, 3, 635}, {2692, 3, 644}, {2694, 1, 628}} {
		c.at(floor.mapID, 1, 2, 3)
		hud := c.last(3, "onSunkenState").(map[string]interface{})
		if hud["stage"] != stage+1 {
			t.Fatalf("stage %v on the third member's screen, want %d", hud["stage"], stage+1)
		}
		if stage == 0 {
			c.touch(2, floor.npc)
			if !c.heard(2, "trưởng nhóm") {
				t.Fatalf("member 2 heard %v", c.said(2))
			}
		}
		for range floor.fights {
			c.win(floor.npc)
		}
		want := appsunken.StageBeans[stage]
		if stage == 4 {
			want += appsunken.PerfectBeans
		}
		kind := map[bool]string{true: "clear", false: "stage"}[stage == 4]
		for _, id := range c.ids {
			if res := c.result(id); res["type"] != kind || res["beans"] != want || res["stage"] != stage+1 {
				t.Fatalf("stage %d result for %d: %v", stage+1, id, res)
			}
		}
		c.touch(2, 2669)
		c.touch(2, 2669)
		if got := c.beans(2); got != paid+want {
			t.Fatalf("stage %d: member 2 has %d beans, want %d", stage+1, got, paid+want)
		}
		if got := c.beans(3); got != paid {
			t.Fatalf("member 3 was paid early: %d", got)
		}
		paid += want
		c.touch(1, 2670)
		if got := c.beans(3); got != paid {
			t.Fatalf("the portal did not pay member 3: %d of %d", got, paid)
		}
	}
	c.at(appsunken.PortMapID, 1, 2, 3)
	if _, ok := c.runSvc.ActiveRunForChar(1); ok {
		t.Fatal("the finished run is still open")
	}
	if len(c.store.ranks) != 1 || len(c.store.ranks[0].Members) != 3 || c.result(1)["rank"] != 1 {
		t.Fatalf("ranking %+v, result %v", c.store.ranks, c.result(1))
	}
	if !slices.Equal(c.store.title[2], []int{appsunken.TitleDiver, appsunken.TitleConqueror}) {
		t.Fatalf("titles %v", c.store.title[2])
	}
	if ok, key := c.enterCity(1); ok || key != appsunken.ErrKeyUsed {
		t.Fatalf("second run in a week: %v %q", ok, key)
	}
}

func TestFix82_BattleShowsItsRoundCard(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("6,9,14,23")
	c.enterCity(1)
	c.openBattle(1, 2660)
	for _, id := range c.ids {
		card, _ := c.last(id, "onBattleStart").(map[string]interface{})
		if card["type"] != 41 || card["floor"] != 6 || card["from"] != 3 || card["to"] != 6 {
			t.Fatalf("player %d: card %v %v %v %v", id, card["type"], card["floor"], card["from"], card["to"])
		}
	}
}

func TestFix82_ResultsWaitForTheBattleToClose(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("2,9,14,23")
	c.enterCity(1)
	for range 3 {
		c.win(2653)
	}
	battle := c.openBattle(1, 2653)
	c.combatSvc.EndBattle(context.Background(), battle, combatdomain.SidePlayer)
	if len(c.all(1, "onSunkenResult")) != 0 {
		t.Fatal("the result came before the battle was played")
	}
	if _, err := c.combatH.EndBattle(c.ctx(1), []interface{}{battle.ID}); err != nil {
		t.Fatal(err)
	}
	if len(c.all(1, "onSunkenResult")) != 1 || len(c.all(2, "onSunkenResult")) != 0 {
		t.Fatal("each member gets the result after their own battle screen")
	}
}

func TestFix82_LastAirSendsEveryoneOut(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("2,9,14,23")
	c.enterCity(1)
	for left := c.city().Lives; left > 1; left-- {
		c.lose(2653)
		if c.city().Lives != left-1 {
			t.Fatalf("%d lives after a loss from %d", c.city().Lives, left)
		}
	}
	c.at(622, 1, 2, 3)
	c.lose(2653)
	c.at(appsunken.PortMapID, 1, 2, 3)
	for _, id := range c.ids {
		if res := c.result(id); res["type"] != "fail" || res["why"] != appsunken.WhyLives {
			t.Fatalf("player %d: %v", id, res)
		}
	}
	if ok, key := c.enterCity(1); ok || key != appsunken.ErrKeyUsed {
		t.Fatalf("lost run gave the attempt back: %v %q", ok, key)
	}
}

func TestFix82_TimeOverSendsEveryoneOut(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("2,9,14,23")
	c.enterCity(1)
	c.now = c.now.Add(appsunken.RunMinutes*time.Minute - time.Second)
	c.h.Tick(context.Background())
	c.life.Tick(context.Background(), c.now)
	c.at(622, 1, 2, 3)
	c.now = c.now.Add(time.Second)
	c.life.Tick(context.Background(), c.now)
	c.at(622, 1, 2, 3)
	c.h.Tick(context.Background())
	c.at(appsunken.PortMapID, 1, 2, 3)
	if res := c.result(3); res["why"] != appsunken.WhyTime {
		t.Fatalf("result %v", res)
	}
}

func TestFix82_StepOutAndRejoin(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("2,9,14,23")
	c.enterCity(1)
	if res, _ := c.h.SunkenLeave(c.ctx(3), nil); res != true {
		t.Fatal("cannot step out")
	}
	c.at(appsunken.PortMapID, 3)
	if c.last(3, "onSunkenState") != nil {
		t.Fatal("the HUD stays after stepping out")
	}
	c.ids = []int64{1, 2}
	for range 4 {
		c.win(2653)
	}
	c.touch(1, 2670)
	c.at(630, 1, 2)
	c.at(appsunken.PortMapID, 3)
	if ok, key := c.enterCity(3); !ok {
		t.Fatalf("rejoin refused: %s", key)
	}
	c.at(630, 3)
	if run, _, ok := c.svc.RunOf(3); !ok || c.conns[3].GetInstanceRunID() != run.ID {
		t.Fatal("rejoined outside the team's run")
	}
}

func TestFix82_LoginDuringARun(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("2,9,14,23")
	c.enterCity(1)
	c.conns[2].SetInstanceRunID(0)
	same := *c.charRepo.chars[2]
	same.MapID = 622
	c.life.HandlePreLogin(c.ctx(2), &same)
	if same.MapID != 622 || c.conns[2].GetInstanceRunID() == 0 {
		t.Fatalf("login on the floor: map %d run %d", same.MapID, c.conns[2].GetInstanceRunID())
	}
	c.conns[2].SetInstanceRunID(0)
	stale := *c.charRepo.chars[2]
	stale.MapID = 630
	c.life.HandlePreLogin(c.ctx(2), &stale)
	if stale.MapID != appsunken.PortMapID {
		t.Fatalf("login on an old floor goes to map %d", stale.MapID)
	}
	if _, _, ok := c.svc.RunOf(2); !ok {
		t.Fatal("the member lost their place")
	}
}

func TestFix82_LeavingTheGroupLosesThePlace(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("2,9,14,23")
	c.enterCity(1)
	c.life.OnGroupMemberRemoved(context.Background(), 2, "Bạn đã rời nhóm.")
	c.at(appsunken.PortMapID, 2)
	if _, _, ok := c.svc.RunOf(2); ok {
		t.Fatal("member 2 still belongs to the run")
	}
	_, _ = c.h.SunkenLeave(c.ctx(3), nil)
	moves := len(c.all(3, "onSceneEnter"))
	c.life.OnGroupMemberRemoved(context.Background(), 3, "Bạn đã rời nhóm.")
	if _, _, ok := c.svc.RunOf(3); ok || len(c.all(3, "onSceneEnter")) != moves {
		t.Fatal("an absent member must be dropped without being moved")
	}
	if ok, key := c.enterCity(2); ok || key != appsunken.ErrKeyUsed && key != appsunken.ErrKeyAway {
		t.Fatalf("came back after leaving the group: %q", key)
	}
}

func TestFix82_WhoMayEnter(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("2,9,14,23")
	c.charRepo.chars[3].Level = appsunken.MinLevel - 1
	if ok, key := c.enterCity(1); ok || key != appsunken.ErrKeyLevel {
		t.Fatalf("low level: %v %q", ok, key)
	}
	c.charRepo.chars[3].Level = appsunken.MinLevel
	c.conns[3].SetSceneInfo(9, 3)
	if ok, key := c.enterCity(1); ok || key != appsunken.ErrKeyAway {
		t.Fatalf("away: %v %q", ok, key)
	}
	panel, _ := c.h.SunkenGetData(c.ctx(1), nil)
	team := panel.(map[string]interface{})["team"].([]map[string]interface{})
	if len(team) != 3 || team[2]["reason"] != appsunken.ErrKeyAway || team[0]["ok"] != true {
		t.Fatalf("team %v", team)
	}
	c.conns[3].SetSceneInfo(appsunken.PortMapID, 3)
	if ok, key := c.enterCity(1); !ok {
		t.Fatalf("refused: %s", key)
	}
	two := newCityTrip(t, 1, 2)
	two.route("2,9,14,23")
	if ok, _ := two.enterCity(1); ok {
		t.Fatal("two players entered")
	}
}

func TestFix82_RankGiftThroughTheClient(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("2,9,14,23")
	c.enterCity(1)
	for _, npc := range []struct{ id, n int }{{2653, 4}, {2673, 3}, {2680, 3}, {2692, 3}, {2694, 1}} {
		for range npc.n {
			c.store.down = npc.id == 2694
			c.win(npc.id)
			c.store.down = false
		}
		c.touch(1, 2670)
	}
	take := func() interface{} { res, _ := c.h.SunkenTopAwardTake(c.ctx(1), nil); return res }
	if take() != false || c.store.gifts[1] != 0 {
		t.Fatal("gift for the current week")
	}
	if len(c.store.ranks) != 1 {
		t.Fatalf("a ranking that failed once must be saved on the way out, got %d", len(c.store.ranks))
	}
	c.now = c.now.AddDate(0, 0, 7)
	c.store.full = true
	if take() != false {
		t.Fatal("gift claimed with a full bag")
	}
	c.store.full = false
	if take() != true || take() != false || c.store.gifts[1] != 3 {
		t.Fatalf("gift %d", c.store.gifts[1])
	}
	if !slices.Contains(c.store.title[1], appsunken.TitleChampion) {
		t.Fatal("no champion title")
	}
}

func TestFix82_CannotLeaveOrTouchDuringBattle(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("2,9,14,23")
	c.enterCity(1)
	id := c.spawnID(1, 2653)
	c.openBattle(1, 2653)
	if res, _ := c.h.SunkenLeave(c.ctx(2), nil); res != false {
		t.Fatal("left in the middle of a battle")
	}
	before := len(c.all(1, "onBattleStart"))
	c.click(1, id)
	if len(c.all(1, "onBattleStart")) != before {
		t.Fatal("two battles at once")
	}
	if !c.heard(1, "hãy chờ trận kết thúc") {
		t.Fatalf("heard %v", c.said(1))
	}
}

func TestFix82_LeavingByOtherWaysKeepsThePlace(t *testing.T) {
	c := newCityTrip(t, 1, 2, 3)
	c.route("2,9,14,23")
	c.enterCity(1)
	c.sceneH.TransportPlayer(2, 9, 100, 100)
	if _, _, ok := c.svc.RunOf(2); !ok || c.conns[2].GetInstanceRunID() != 0 || c.last(2, "onSunkenState") != nil {
		t.Fatal("a scroll out of the city must keep the place and clear the HUD")
	}
	if moved, mapID, _, _ := c.life.EvictForChannelChange(context.Background(), c.conns[3], 2); !moved || mapID != appsunken.PortMapID {
		t.Fatalf("channel change: moved %v to map %d", moved, mapID)
	}
	if _, _, ok := c.svc.RunOf(3); !ok {
		t.Fatal("changing channel lost the place")
	}
}
