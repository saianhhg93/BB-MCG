// FIX_83 end to end: entry fees, one guardian per floor, going up, the floor 252 shortcut, leaving, timing out and logging back in.
package npc_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	apptower "mcgame-server/internal/application/tower"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
)

func TestFix83_TowerClimb(t *testing.T) {
	tt := newTowerTrip(t, 1)
	tt.goIn(1)
	tt.at(apptower.MapID, 1)
	if tt.countBagItem(1, apptower.TicketID) != 0 || tt.char(1).ExpBattle != 800 {
		t.Fatalf("entry must cost one ticket and 200 merit, merit left %d", tt.char(1).ExpBattle)
	}
	tt.up(1)
	if tt.floor(1) != 1 || !tt.heard(1, "Phải đánh bại Ma Ảnh") {
		t.Fatalf("went up without a win; heard %v", tt.said(1))
	}
	tt.settle(1, combatdomain.SideEnemy)
	tt.up(1)
	if tt.floor(1) != 1 || tt.store.recs[1].Best != 0 {
		t.Fatal("a lost battle must not count as a passed floor")
	}
	var seen []string
	for want := 1; want <= 7; want++ {
		if got := tt.floor(1); got != want {
			t.Fatalf("on floor %d, want %d", got, want)
		}
		battle := tt.fight(1)
		for _, p := range battle.Participants {
			if p.IsNPC {
				seen = append(seen, strings.Split(p.Name, " Ma Ảnh")[0])
			}
		}
		if tt.heardParcel(1, want) {
			t.Fatal("the result was told before the battle was played")
		}
		tt.combatSvc.EndBattle(context.Background(), battle, combatdomain.SidePlayer)
		if tt.heardParcel(1, want) || tt.paidFloors(1) != int64(want-1)*apptower.FloorExp(100) {
			t.Fatal("the result was told while the battle was still on screen")
		}
		if _, err := tt.combatH.EndBattle(tt.ctx(1), []interface{}{battle.ID}); err != nil {
			t.Fatal(err)
		}
		if tt.store.recs[1].Cleared != want {
			t.Fatalf("floor %d not saved: %+v", want, tt.store.recs[1])
		}
		if len(tt.runSvc.SpawnsFor(1, apptower.MapID)) != 0 {
			t.Fatal("a beaten guardian must be gone")
		}
		tt.up(1)
	}
	if !slices.Equal(seen, []string{"Ám Dạ", "Quang Diêu", "Địa Sát", "Thủy Nguyệt", "Phong Hồn", "Hỏa Dực", "Ám Dạ"}) {
		t.Fatalf("guardians do not rotate: %v", seen)
	}
	if got, want := tt.paidFloors(1), 7*apptower.FloorExp(100); got != want {
		t.Fatalf("floor EXP %d, want %d", got, want)
	}
	tt.click(1, apptower.TransportNPC)
	tt.pick(1, "Lưu và thoát tháp")
	tt.at(apptower.ExitMapID, 1)
	if tt.svc.Climbing(1) {
		t.Fatal("leaving must end the visit")
	}
	tt.goIn(1)
	tt.at(apptower.ExitMapID, 1)
	if !tt.heard(1, apptower.TicketName) {
		t.Fatalf("a second visit needs a second ticket; heard %v", tt.said(1))
	}
	tt.give(1, apptower.TicketID, 1)
	tt.goIn(1)
	if tt.floor(1) != 8 {
		t.Fatalf("the climb must go on from floor 8, not %d", tt.floor(1))
	}
}

func (tt *towerTrip) heardParcel(id int64, floor int) bool {
	return slices.ContainsFunc(tt.said(id), func(s string) bool { return strings.HasPrefix(s, "Đã vượt tầng "+string(rune('0'+floor))+".") })
}

func TestFix83_TowerRefusals(t *testing.T) {
	cases := map[string]struct {
		prepare func(tt *towerTrip)
		heard   string
	}{
		"level":  {func(tt *towerTrip) { tt.charRepo.chars[1].Level = 59 }, "Cần đạt cấp 60"},
		"merit":  {func(tt *towerTrip) { tt.charRepo.chars[1].ExpBattle = 199 }, "Cần 200 Chiến tích"},
		"ticket": {func(tt *towerTrip) { tt.dropAll(1, apptower.TicketID) }, apptower.TicketName},
		"store":  {func(tt *towerTrip) { tt.store.down = true }, "vui lòng thử lại"},
		"top":    {func(tt *towerTrip) { tt.store.recs[1] = apptower.Record{Cleared: 400, Best: 400} }, "tầng cao nhất"},
		"group": {func(tt *towerTrip) {
			_, _ = tt.groupRepo.Create(context.Background(), &domaingroup.Group{LeaderID: 1, Members: []domaingroup.Member{{CharID: 1, IsLeader: true}, {CharID: 2}}})
		}, "đi một mình"},
		"expired": {func(tt *towerTrip) {
			items, _ := tt.itemRepo.FindByCharacterID(context.Background(), 1)
			for _, it := range items {
				it.Properties = map[string]interface{}{"t": "1700000000000"}
				_ = tt.itemRepo.Update(context.Background(), it)
			}
		}, "còn hạn"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			tt := newTowerTrip(t, 1)
			tc.prepare(tt)
			merit, tickets := tt.char(1).ExpBattle, tt.countBagItem(1, apptower.TicketID)
			tt.goIn(1)
			tt.at(apptower.ExitMapID, 1)
			if !tt.heard(1, tc.heard) || tt.svc.Climbing(1) {
				t.Fatalf("heard %v", tt.said(1))
			}
			if tt.char(1).ExpBattle != merit || tt.countBagItem(1, apptower.TicketID) != tickets {
				t.Fatal("a refused entry must cost nothing")
			}
		})
	}
}

func TestFix83_TowerFeeComesBack(t *testing.T) {
	tt := newTowerTrip(t, 1)
	tt.runRepo.failProgress = true
	tt.goIn(1)
	tt.at(apptower.ExitMapID, 1)
	if tt.char(1).ExpBattle != 1000 || tt.countBagItem(1, apptower.TicketID) != 1 || tt.svc.Climbing(1) {
		t.Fatalf("fee kept after a failed entry: merit %d", tt.char(1).ExpBattle)
	}
}

func TestFix83_TowerIsPrivate(t *testing.T) {
	tt := newTowerTrip(t, 1, 2)
	tt.separateGroups()
	tt.goIn(1)
	tt.goIn(2)
	tt.at(apptower.MapID, 1, 2)
	if tt.shareScene(1, 2) {
		t.Fatal("two climbers must not see each other")
	}
	tt.settle(1, combatdomain.SidePlayer)
	if len(tt.runSvc.SpawnsFor(2, apptower.MapID)) != 1 || tt.store.recs[2].Best != 0 {
		t.Fatal("a win of one climber changed the floor of the other")
	}
}

func TestFix83_TowerFloorSaveIsRetried(t *testing.T) {
	tt := newTowerTrip(t, 1)
	tt.goIn(1)
	tt.store.down = true
	tt.settle(1, combatdomain.SidePlayer)
	tt.up(1)
	if tt.floor(1) != 1 || !tt.heard(1, "Không thể lưu tiến độ") {
		t.Fatal("must not go up while the floor is not saved")
	}
	tt.click(1, apptower.TransportNPC)
	tt.pick(1, "Lưu và thoát tháp")
	tt.at(apptower.MapID, 1)
	tt.store.down = false
	tt.up(1)
	if tt.floor(1) != 2 || tt.store.recs[1].Cleared != 1 {
		t.Fatalf("the floor must be saved on the next try: %+v", tt.store.recs[1])
	}
}

func TestFix83_TowerMilestone(t *testing.T) {
	tt := newTowerTrip(t, 1)
	jump := func() {
		tt.click(1, apptower.TransportNPC)
		tt.pick(1, "tầng 252")
	}
	tt.goIn(1)
	jump()
	if tt.floor(1) != 1 || !tt.heard(1, "chưa khiêu chiến ở tầng 252") {
		t.Fatal("floor 252 must stay closed until it was passed once")
	}
	tt.store.recs[1] = apptower.Record{Best: 252}
	jump()
	if tt.floor(1) != 252 || tt.store.recs[1].Cleared != 251 {
		t.Fatalf("floor %d, record %+v", tt.floor(1), tt.store.recs[1])
	}
	tt.settle(1, combatdomain.SidePlayer)
	jump()
	if tt.floor(1) != 252 || !tt.heard(1, "đã ở tầng 252") {
		t.Fatal("the shortcut must not bring a beaten guardian back")
	}
}

func TestFix83_TowerTop(t *testing.T) {
	tt := newTowerTrip(t, 1)
	tt.store.recs[1] = apptower.Record{Cleared: 399, Best: 399}
	tt.goIn(1)
	tt.settle(1, combatdomain.SidePlayer)
	tt.up(1)
	if tt.floor(1) != 400 || !tt.heard(1, "tầng cao nhất") {
		t.Fatalf("floor %d, heard %v", tt.floor(1), tt.said(1))
	}
}

func TestFix83_TowerChallenge(t *testing.T) {
	start := func(t *testing.T) *towerTrip {
		tt := newTowerTrip(t, 1)
		tt.charRepo.chars[1].Level = 60
		tt.click(1, apptower.KeeperNPC)
		tt.pick(1, "dạng thử thách")
		tt.pick(1, "Bắt đầu thử thách")
		tt.at(apptower.MapID, 1)
		return tt
	}
	t.Run("done", func(t *testing.T) {
		tt := start(t)
		for range 10 {
			if tt.paidFloors(1) != 0 {
				t.Fatal("paid before the goal")
			}
			tt.settle(1, combatdomain.SidePlayer)
			tt.up(1)
		}
		if got, want := tt.paidFloors(1), 20*apptower.FloorExp(60); got != want {
			t.Fatalf("paid %d, want %d", got, want)
		}
	})
	t.Run("left early", func(t *testing.T) {
		tt := start(t)
		tt.settle(1, combatdomain.SidePlayer)
		tt.click(1, apptower.TransportNPC)
		tt.pick(1, "Lưu và thoát tháp")
		tt.at(apptower.MapID, 1)
		tt.pick(1, "Vẫn rời tháp")
		tt.at(apptower.ExitMapID, 1)
		if tt.paidFloors(1) != 0 || tt.store.recs[1].Best != 1 {
			t.Fatalf("paid %d, record %+v", tt.paidFloors(1), tt.store.recs[1])
		}
	})
}

func TestFix83_TowerTimeAndLogin(t *testing.T) {
	tt := newTowerTrip(t, 1)
	tt.goIn(1)
	tt.settle(1, combatdomain.SidePlayer)
	back := *tt.char(1)
	back.MapID = apptower.MapID
	tt.conns[1].SetInstanceRunID(0)
	tt.restart()
	tt.life.HandlePreLogin(tt.ctx(1), &back)
	if back.MapID != apptower.MapID || tt.floor(1) != 1 {
		t.Fatal("logging back in on the same channel must resume the floor")
	}
	tt.up(1)
	if tt.floor(1) != 2 {
		t.Fatal("the beaten guardian was forgotten over the restart")
	}
	tt.now = tt.now.Add(apptower.RunMinutes*time.Minute + time.Second)
	tt.life.Tick(context.Background(), tt.now)
	if tt.svc.Climbing(1) || tt.mapOf(1) == apptower.MapID {
		t.Fatal("the visit must end after 180 minutes")
	}
	if tt.store.recs[1].Cleared != 1 {
		t.Fatal("passed floors must stay after the time is over")
	}
}

func TestFix83_TowerScriptsNeedTheTower(t *testing.T) {
	tt := newTowerTrip(t, 1)
	for _, fn := range []string{"hmt_tele_generic_1136", "hmt_trans_252_1136", "hmt_guardian_fight_1137", "hmt_exit_1136", "hmt_exit_yes_1136"} {
		tt.script(1, fn)
	}
	tt.at(apptower.ExitMapID, 1)
	if battle, _ := tt.combatSvc.GetPlayerBattle(1); battle != nil || tt.svc.Climbing(1) {
		t.Fatal("tower scripts must do nothing outside")
	}
	tt.goIn(1)
	battle := tt.fight(1)
	for _, fn := range []string{"hmt_tele_generic_1136", "hmt_exit_yes_1136"} {
		tt.script(1, fn)
	}
	tt.at(apptower.MapID, 1)
	if again, _ := tt.combatSvc.GetPlayerBattle(1); again == nil || again.ID != battle.ID || !tt.svc.Climbing(1) {
		t.Fatal("tower scripts must wait for the battle")
	}
}

func TestFix83_TowerPaysAWinOnce(t *testing.T) {
	tt := newTowerTrip(t, 1)
	tt.goIn(1)
	run, _, _ := tt.svc.ClimbFor(1)
	for range 2 {
		tt.h.OnStageBattleEnd(context.Background(), appcombat.StageBattleResult{StageKey: apptower.StageKey, StageFloor: 1, InstanceRunID: run.ID, PlayerIDs: []int64{1}, Won: true})
	}
	if got := tt.paidFloors(1); got != apptower.FloorExp(100) {
		t.Fatalf("one win paid %d", got)
	}
}

func TestFix83_TowerRanking(t *testing.T) {
	tt := newTowerTrip(t, 1)
	tt.goIn(1)
	tt.settle(1, combatdomain.SidePlayer)
	read := func() string {
		tt.script(1, "hmt_rank_1135")
		calls := tt.all(1, "a")
		return calls[len(calls)-1][0].(string)
	}
	if text := read(); !strings.Contains(text, "Người Leo (cấp 60): tầng 1") {
		t.Fatal(text)
	}
	tt.now = tt.now.Add(7 * 24 * time.Hour)
	if text := read(); !strings.Contains(text, "Chưa có ai") {
		t.Fatal(text)
	}
}
