// FIX_80B part C: Mê Huyễn Động as a run: whole-group battles, order of the bosses, rematches for soul flowers.
package npc_test

import (
	"context"
	"testing"

	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
	domainquest "mcgame-server/internal/domain/quest"
)

const meHuyenTicket = 3018

func (d *dungeonTrip) separateGroups() {
	d.t.Helper()
	for _, id := range d.ids {
		if g, err := d.groupRepo.FindByMember(context.Background(), id); err == nil && g != nil {
			if err := d.groupRepo.Delete(context.Background(), g.ID); err != nil {
				d.t.Fatal(err)
			}
		}
	}
}

func (d *dungeonTrip) shareScene(a, b int64) bool {
	for _, conn := range d.sceneMgr.GetSceneConnections(1, d.mapOf(a), d.conns[a].ID) {
		if conn.ID == d.conns[b].ID {
			return true
		}
	}
	return false
}

func twoSeparateRuns(t *testing.T, door int, key string, ticket int) *dungeonTrip {
	t.Helper()
	d := newDungeonTrip(t, door, 1, 2)
	d.separateGroups()
	for _, id := range d.ids {
		d.give(id, ticket, 1)
		d.script(id, "inst_door_enter_"+key)
	}
	a, okA := d.runSvc.ActiveRunForChar(1)
	b, okB := d.runSvc.ActiveRunForChar(2)
	if !okA || !okB || a.ID == b.ID {
		t.Fatalf("runs: %v %v; heard %v", okA, okB, d.said(2))
	}
	if d.mapOf(1) != d.mapOf(2) || d.shareScene(1, 2) || d.shareScene(2, 1) {
		t.Fatal("two groups see each other")
	}
	return d
}

func TestMeHuyen_TwoGroupsKeepApart(t *testing.T) {
	d := twoSeparateRuns(t, 33, "me_huyen_dong", meHuyenTicket)
	d.fightAndFinish(t, 1, 1619, []int64{1})
	if !d.sees(1, 1620) || d.sees(2, 1620) || !d.sees(2, 1619) {
		t.Fatal("progress leaked between runs")
	}
	d.click(2, 1620)
	d.at(2003, 2)
	d.click(1, 1620)
	d.at(2004, 1)
}

func TestMeHuyen_WholeGroupFightsAndGetsTheKill(t *testing.T) {
	d := newDungeonTrip(t, 33, 1, 2, 3)
	d.enter("me_huyen_dong", meHuyenTicket)
	for _, id := range d.ids {
		d.seedActiveQuest(id, 5241, domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: 1005, Required: 1})
	}
	if d.startsBattle(2, 1619) {
		t.Fatal("a member started the boss battle")
	}
	d.fightAndFinish(t, 1, 1619, d.ids)
	for _, id := range d.ids {
		d.finish(id, 5241)
	}
	if d.startsBattle(1, 1619) {
		t.Fatal("beaten boss fought again")
	}
	d.click(1, 1620)
	d.at(2004, d.ids...)
}

func TestMeHuyen_ReloadKeepsBeatenGeneral(t *testing.T) {
	d := newDungeonTrip(t, 33, 1)
	d.enter("me_huyen_dong", meHuyenTicket)
	d.onFloor(2004)
	d.fightAndFinish(t, 1, 1621, d.ids)
	reloaded := dungeonrun.NewService(d.runRepo)
	if _, err := reloaded.LoadActiveRuns(context.Background()); err != nil {
		t.Fatal(err)
	}
	d.npcH.SetDungeonRunService(reloaded)
	if d.startsBattle(1, 1621) || d.startsBattle(1, 1624) {
		t.Fatal("the beaten general or the hidden boss can be fought")
	}
	if !d.startsBattle(1, 1622) {
		t.Fatalf("1622 refused: %v", d.said(1))
	}
}

func TestMeHuyen_RematchUntilBothHaveFlowers(t *testing.T) {
	d := newDungeonTrip(t, 33, 1, 2)
	d.enter("me_huyen_dong", meHuyenTicket)
	d.onFloor(2004)
	for _, id := range d.ids {
		d.seedActiveQuest(id, 5242, domainquest.Objective{Type: domainquest.ObjectiveCollectItem, Target: 3020, Required: 20})
	}
	for i := range 4 {
		npcID := 1621 + i%2
		d.fightAndFinish(t, 1, npcID, d.ids)
		d.give(int64(1+i/2), 3020, 10)
	}
	if d.countBagItem(1, 3020) < 20 || d.countBagItem(2, 3020) < 20 {
		t.Fatalf("flowers %d %d", d.countBagItem(1, 3020), d.countBagItem(2, 3020))
	}
	if d.startsBattle(1, 1621) || d.startsBattle(1, 1622) {
		t.Fatal("rematch allowed although nobody needs flowers")
	}
}

func TestMeHuyen_FullTrip(t *testing.T) {
	d := newDungeonTrip(t, 33, 1, 2)
	d.enter("me_huyen_dong", meHuyenTicket)
	d.at(2003, d.ids...)
	d.click(1, 1620)
	d.at(2003, d.ids...)
	d.fightAndFinish(t, 1, 1619, d.ids)
	d.click(1, 1620)
	d.at(2004, d.ids...)
	d.fightAndFinish(t, 1, 1621, d.ids)
	if d.sees(1, 1624) || d.startsBattle(1, 1624) {
		t.Fatal("the last boss came after one general")
	}
	d.fightAndFinish(t, 1, 1622, d.ids)
	if !d.sees(2, 1624) || d.sees(1, 1626) {
		t.Fatal("wrong NPCs after both generals")
	}
	d.click(1, 1626)
	if len(d.all(1, "onList")) != 0 {
		t.Fatal("the hidden exit answered")
	}
	d.fightAndFinish(t, 1, 1624, d.ids)
	for _, id := range d.ids {
		if d.countBagItem(id, 4673) != 1 || d.countBagItem(id, 5121) != 1 {
			t.Fatalf("player %d: 4673=%d 5121=%d", id, d.countBagItem(id, 4673), d.countBagItem(id, 5121))
		}
		d.click(id, 1626)
		d.pick(id, "Quay về")
	}
	d.at(33, d.ids...)
	if len(d.runSvc.ListCachedActiveRuns()) != 0 {
		t.Fatal("the run outlived its members")
	}
}

func TestMeHuyen_BossChangesReachEveryMemberOnBothClients(t *testing.T) {
	for _, protocol := range []string{"rtmp", "ws"} {
		t.Run(protocol, func(t *testing.T) {
			d := newDungeonTrip(t, 33, 1, 2)
			d.enter("me_huyen_dong", meHuyenTicket)
			for _, id := range d.ids {
				d.conns[id].SetProtocol(protocol)
			}
			before := len(d.all(2, "onCreateNpcs"))
			d.fightAndFinish(t, 1, 1619, d.ids)
			lists := d.all(2, "onCreateNpcs")
			if len(lists) != before+1 {
				t.Fatalf("%d NPC lists after the win, want 1", len(lists)-before)
			}
			list := lists[len(lists)-1][0].(map[string]interface{})
			_, portal := list["1620"]
			_, keeper := list["1617"]
			if !portal || keeper != (protocol == "ws") {
				t.Fatalf("list on %s: portal %v, keeper %v", protocol, portal, keeper)
			}
		})
	}
}

func TestMeHuyen_MemberStillInBattleGetsTheNPCListAtPlayEnd(t *testing.T) {
	d := newDungeonTrip(t, 33, 1, 2)
	d.enter("me_huyen_dong", meHuyenTicket)
	before := len(d.all(2, "onCreateNpcs"))
	res, _ := d.click(1, 1619).(map[string]interface{})
	battleID, _ := res["battleId"].(string)
	battle, err := d.bRepo.GetByID(battleID)
	if err != nil || battle == nil {
		t.Fatalf("no battle: %v", err)
	}
	d.conns[2].SetBattleID(battleID)
	_ = d.combatSvc.EndBattle(context.Background(), battle, combatdomain.SidePlayer)
	if got := len(d.all(2, "onCreateNpcs")); got != before {
		t.Fatal("the NPC list arrived during the battle")
	}
	if _, err := d.combatH.EndBattle(d.ctx(2), []interface{}{battleID}); err != nil {
		t.Fatal(err)
	}
	if got := len(d.all(2, "onCreateNpcs")); got != before+1 {
		t.Fatalf("%d NPC lists after the battle, want 1", got-before)
	}
}
