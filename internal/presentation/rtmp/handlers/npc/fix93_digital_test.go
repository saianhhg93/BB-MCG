// FIX_93 end to end: Thế Giới Số from the door to the chest, its entry rules, its fixed leader, and Tiểu Q.
package npc_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/predef"
	"mcgame-server/pkg/gametime"
)

func TestFix93_WholeRunTwoPlayers(t *testing.T) {
	d := enterDigital(t, 1, 2)
	d.stands(1, dungeonrun.DigitalSteelNPCID, 0)
	d.take(1, 50333, 2412)
	if ok, info := d.tryFinish(1, 50333); ok {
		t.Fatalf("shards not collected, yet %s", info)
	}
	d.shards()
	d.finish(1, 50333)
	d.stands(1, dungeonrun.DigitalTinyQNPCID, 0)
	if !d.heard(2, "Mảnh Vỡ Thần Lực: 30/30") {
		t.Fatalf("member 2 heard %v", d.said(2))
	}
	d.stands(1, dungeonrun.DigitalForestGateNPCID, 0)
	before := d.moneyBind(2)
	d.beat(dungeonrun.DigitalSteelNPCID)
	d.take(1, 50334, 2412)
	if ok, info := d.tryFinish(1, 50334); ok {
		t.Fatalf("one guardian stands, yet %s", info)
	}
	d.beat(dungeonrun.DigitalDragonNPCID)
	d.finish(1, 50334)
	if got, want := d.moneyBind(2)-before, 2*(predef.BasicGetMoney[155]/2); got != want {
		t.Fatalf("two guardians paid %d silver, want %d", got, want)
	}
	d.gate(dungeonrun.DigitalForestGateNPCID, dungeonrun.DigitalTruthMap)
	d.click(1, 2434)
	for _, id := range d.ids {
		if d.place(id) != dungeonrun.M46Portals[2434] {
			t.Fatalf("player %d landed at %v", id, d.place(id))
		}
	}
	d.click(1, 2421)
	d.click(1, dungeonrun.DigitalLightGateNPCID)
	d.at(dungeonrun.DigitalIslandMap, 1, 2)
	d.stands(1, dungeonrun.DigitalDemonNPCID, 0)
	d.take(1, 50335, 2413)
	d.gears()
	d.finish(1, 50335)
	d.take(1, 50336, 2413)
	d.beat(dungeonrun.DigitalDemonNPCID)
	d.stands(1, dungeonrun.DigitalChestNPCID, 0)
	if ok, info := d.tryFinish(1, 50336); ok {
		t.Fatalf("the evolved demon stands, yet %s", info)
	}
	d.beat(dungeonrun.DigitalFinalNPCID)
	d.finish(1, 50336)
	for _, id := range d.ids {
		d.finalItems(id, map[int]int{4673: 4, 4913: 15, 3021: 5})
		if len(d.daily[id]) != 1 || d.daily[id][0] != "41" {
			t.Fatalf("daily task of %d: %v", id, d.daily[id])
		}
	}
	d.touch(1, dungeonrun.DigitalGuideNPCID)
	d.pick(1, "Thiên Không Thành")
	d.gone(1)
	if run, ok := d.runSvc.ActiveRunForChar(2); ok && run.Progress.Abandoned {
		t.Fatal("a finished run must not count as abandoned")
	}
}

func TestFix93_LeaderLeavingAfterTheLastBossKeepsTheChest(t *testing.T) {
	d := enterDigital(t, 1, 2)
	d.toIsland()
	d.gears()
	d.beat(dungeonrun.DigitalDemonNPCID, dungeonrun.DigitalFinalNPCID)
	d.separateGroups()
	d.touch(1, dungeonrun.DigitalGuideNPCID)
	d.pick(1, "Thiên Không Thành")
	d.gone(1)
	d.at(dungeonrun.DigitalIslandMap, 2)
	before := d.moneyBind(2)
	d.touch(2, dungeonrun.DigitalChestNPCID)
	if d.moneyBind(2) == before {
		t.Fatal("the chest paid nothing")
	}
}

func TestFix93_EntryRules(t *testing.T) {
	for name, tc := range map[string]struct {
		prepare func(d *digitalTrip)
		say     string
	}{
		"một mình": {func(d *digitalTrip) { d.tickets(); d.separateGroups() }, "tối thiểu 2 thành viên"},
		"cấp thấp": {func(d *digitalTrip) { d.tickets(); d.charRepo.chars[2].Level = 150 }, "chưa đạt cấp 151"},
		"thiếu vé": {func(d *digitalTrip) { d.give(1, dungeonrun.DigitalTicketID, 1) }, "P2: thiếu [Thời Không Đăng]"},
		"vé hết hạn": {func(d *digitalTrip) {
			d.tickets()
			d.now = d.now.Add(25 * time.Hour)
		}, "P2: [Thời Không Đăng] đã hết hạn"},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDigitalTrip(t, 1, 2)
			tc.prepare(d)
			d.open(1, "Khó")
			d.at(dungeonrun.DigitalExitMap, 1, 2)
			if !d.heard(1, tc.say) {
				t.Fatalf("heard %v", d.said(1))
			}
		})
	}
}

func TestFix93_OnceADayAndDifficulty(t *testing.T) {
	d := newDigitalTrip(t, 1, 2)
	d.tickets()
	d.open(1, "Khó")
	run, ok := d.runSvc.ActiveRunForChar(2)
	if !ok || run.Difficulty != 3 || run.EndAt.Sub(run.StartedAt) != 3*time.Hour {
		t.Fatalf("run %+v", run)
	}
	d.pickExit(1)
	d.gone(1, 2)
	d.tickets()
	d.open(1, "Khó")
	d.at(dungeonrun.DigitalExitMap, 1, 2)
	if !d.heard(1, "đã hết lượt vào hôm nay") || d.countBagItem(1, dungeonrun.DigitalTicketID)+d.questBag(1) != 1 {
		t.Fatalf("second entry of the day; heard %v", d.said(1))
	}
	d.now = gametime.StartOfDay(d.now).AddDate(0, 0, 1).Add(time.Minute)
	d.open(1, "Thường")
	d.at(dungeonrun.DigitalForestMap, 1, 2)
}

func (d *digitalTrip) pickExit(cid int64) {
	d.t.Helper()
	d.click(cid, dungeonrun.DigitalForestElderNPCID)
	d.pick(cid, "Thiên Không Thành")
}

func (d *digitalTrip) questBag(cid int64) int {
	items, _ := d.itemSvc.GetAllItems(context.Background(), cid)
	n := 0
	for _, it := range items {
		if it.TemplateID == dungeonrun.DigitalTicketID && it.SlotType == domainitem.SlotTypeQuestBag {
			n += it.StackCount
		}
	}
	return n
}

func TestFix93_NoEntryFromAfar(t *testing.T) {
	d := newDigitalTrip(t, 1, 2)
	d.tickets()
	for _, id := range d.ids {
		d.conns[id].SetSceneInfo(9, id)
	}
	for _, script := range []string{"inst_door_enter_the_gioi_so", "dungeon_level_2411_the_gioi_so@1", "dungeon_confirm_2411_the_gioi_so@1"} {
		d.script(1, script)
		d.at(9, 1, 2)
	}
	if _, ok := d.runSvc.ActiveRunForChar(1); ok {
		t.Fatal("entered without standing at the door")
	}
}

func TestFix93_SplitGroupStaysAndLeaderNeverChanges(t *testing.T) {
	d := enterDigital(t, 1, 2, 3)
	d.life.OnGroupLeaderChanged(context.Background(), 1, 2)
	if run, _ := d.runSvc.ActiveRunForChar(1); run.LeaderID != 1 {
		t.Fatalf("leader is %d", run.LeaderID)
	}
	if _, err := d.groupH.GroupLeave(d.ctx(3), nil); err != nil {
		t.Fatal(err)
	}
	if _, ok := d.runSvc.ActiveRunForChar(3); !ok {
		t.Fatal("leaving the group ended the visit")
	}
	d.at(dungeonrun.DigitalForestMap, 3)
	d.roll = rollGift
	d.touch(3, dungeonrun.DigitalTinyQNPCID)
	if d.progress(dungeonrun.DigitalTinyQNPCID) != 1 {
		t.Fatal("a member without a group could not collect")
	}
	for _, id := range []int64{2, 3} {
		res, err := d.questH.TakeQuest(d.ctx(id), []interface{}{float64(50333), float64(2412)})
		if m, _ := res.(map[string]interface{}); err != nil || m["flag"] != false || !strings.Contains(m["info"].(string), "trưởng nhóm") {
			t.Fatalf("player %d took the quest: %v %v", id, res, err)
		}
	}
	d.take(1, 50333, 2412)
	d.shards30()
	d.seedActiveQuest(2, 50333)
	if ok, info := d.tryFinish(2, 50333); ok || !strings.Contains(info, "trưởng nhóm") {
		t.Fatalf("member handed the quest in: %v %s", ok, info)
	}
	d.finish(1, 50333)
}

func (d *digitalTrip) shards30() {
	d.roll = rollGift
	for d.progress(dungeonrun.DigitalTinyQNPCID) < dungeonrun.DigitalShards {
		d.touch(1, dungeonrun.DigitalTinyQNPCID)
	}
}

func TestFix93_QuestNeedsTheRun(t *testing.T) {
	d := newDigitalTrip(t, 1, 2)
	res, _ := d.questH.TakeQuest(d.ctx(1), []interface{}{float64(50333), float64(2412)})
	if m, _ := res.(map[string]interface{}); m["flag"] != false || !strings.Contains(m["info"].(string), "Thế Giới Số") {
		t.Fatalf("took a dungeon quest outside: %v", res)
	}
}

func TestFix93_RunEndsWhenItsLeaderLeaves(t *testing.T) {
	d := enterDigital(t, 1, 2, 3)
	d.separateGroups()
	d.setAsBusy(3)
	d.pickExit(1)
	d.gone(1, 2)
	if !d.heard(2, "Trưởng nhóm mở phiên đã rời đi") {
		t.Fatalf("member 2 heard %v", d.said(2))
	}
	d.at(dungeonrun.DigitalForestMap, 3)
	d.closeBattle(3)
	d.gone(3)
}

func (d *digitalTrip) setAsBusy(cid int64) {
	d.t.Helper()
	d.roll = rollFight
	if res, _ := d.touch(cid, dungeonrun.DigitalTinyQNPCID).(map[string]interface{}); res["success"] != true {
		d.t.Fatalf("no battle: %v %v", res, d.said(cid))
	}
}

func TestFix93_AbandonedRunSurvivesARestart(t *testing.T) {
	d := enterDigital(t, 1, 2)
	d.separateGroups()
	d.setAsBusy(2)
	d.pickExit(1)
	d.restart()
	char := *d.charRepo.chars[2]
	d.life.HandlePreLogin(d.ctx(2), &char)
	if char.MapID != dungeonrun.DigitalExitMap {
		t.Fatalf("came back to map %d of an abandoned run", char.MapID)
	}
}

func TestFix93_ComeBackOnlyOnTheSameChannel(t *testing.T) {
	d := enterDigital(t, 1, 2)
	char := *d.charRepo.chars[2]
	d.life.HandlePreLogin(d.ctx(2), &char)
	if char.MapID != dungeonrun.DigitalForestMap {
		t.Fatalf("same channel: map %d", char.MapID)
	}
	d.conns[1].SetChannelID(4)
	lead := *d.charRepo.chars[1]
	d.life.HandlePreLogin(d.ctx(1), &lead)
	if lead.MapID != dungeonrun.DigitalExitMap {
		t.Fatalf("other channel: map %d", lead.MapID)
	}
	d.gone(2)
}

func TestFix93_TinyQAnswers(t *testing.T) {
	d := enterDigital(t, 1, 2)
	d.roll = rollBless
	full := d.setHP(1, 50)
	first := d.standing(1, dungeonrun.DigitalTinyQNPCID)[0]
	d.click(1, first.ID)
	if d.hp(1) != full*50/100+full*30/100 || d.progress(dungeonrun.DigitalTinyQNPCID) != 0 {
		t.Fatalf("blessed to %d, count %d", d.hp(1), d.progress(dungeonrun.DigitalTinyQNPCID))
	}
	d.stands(1, dungeonrun.DigitalTinyQNPCID, dungeonrun.M46ShardStanding)
	moved := d.standing(1, dungeonrun.DigitalTinyQNPCID)[0]
	if moved.ID == first.ID || moved.X == first.X && moved.Y == first.Y {
		t.Fatalf("the copy came back unchanged: %+v", moved)
	}
	d.click(2, first.ID)
	if !d.heard(2, "không còn ở đây") {
		t.Fatalf("heard %v", d.said(2))
	}
	d.roll = rollPrank
	d.setHP(1, 50)
	d.touch(1, dungeonrun.DigitalTinyQNPCID)
	if d.hp(1) != full*50/100-full*20/100 {
		t.Fatalf("pranked to %d", d.hp(1))
	}
	d.setHP(1, 10)
	d.touch(1, dungeonrun.DigitalTinyQNPCID)
	if d.hp(1) != 1 {
		t.Fatalf("a prank left %d", d.hp(1))
	}
}

func TestFix93_MemberFightsTinyQAlone(t *testing.T) {
	d := enterDigital(t, 1, 2, 3)
	d.roll = rollFight
	d.setAFK(2, true)
	d.touch(3, dungeonrun.DigitalTinyQNPCID)
	if !d.heard(3, "tạm rời nhóm") || d.conns[3].IsInBattle() {
		t.Fatalf("a following member fought: %v", d.said(3))
	}
	battle := d.openBattle(2, dungeonrun.DigitalTinyQNPCID)
	if players := battle.GetParticipantsBySide(combatdomain.SidePlayer); len(players) != 1 {
		t.Fatalf("%d fighters", len(players))
	}
	before, other := d.moneyBind(2), d.moneyBind(1)
	d.closeBattle(2)
	if d.progress(dungeonrun.DigitalTinyQNPCID) != 1 || d.moneyBind(2)-before != predef.BasicGetMoney[155]/100 || d.moneyBind(1) != other {
		t.Fatalf("count %d, paid %d and %d", d.progress(dungeonrun.DigitalTinyQNPCID), d.moneyBind(2)-before, d.moneyBind(1)-other)
	}
	again := d.moneyBind(2)
	d.openBattle(2, dungeonrun.DigitalTinyQNPCID)
	d.closeBattle(2)
	if d.progress(dungeonrun.DigitalTinyQNPCID) != 2 || d.moneyBind(2) == again {
		t.Fatal("the second win paid nothing")
	}
	if d.challengeGuardian(2); d.conns[2].IsInBattle() {
		t.Fatal("a member started a guardian fight")
	}
}

func (d *digitalTrip) challengeGuardian(cid int64) {
	d.shards30()
	d.separateGroups()
	d.touch(cid, dungeonrun.DigitalSteelNPCID)
}

func TestFix93_ImpsWeakenTheDemon(t *testing.T) {
	life := func(imps int) (int, int) {
		d := enterDigital(t, 1, 2)
		d.toIsland()
		for range imps {
			d.beat(dungeonrun.DigitalImpNPCID)
		}
		d.gears()
		boss := *d.openBattle(1, dungeonrun.DigitalDemonNPCID).GetParticipantsBySide(combatdomain.SideEnemy)[0]
		return boss.MaxHP, boss.Attack
	}
	hp, atk := life(0)
	for imps, pct := range map[int]int{1: 95, 5: 75} {
		if gotHP, gotAtk := life(imps); gotHP != hp*pct/100 || gotAtk != atk*pct/100 {
			t.Errorf("%d imps: %d hp %d attack, from %d and %d", imps, gotHP, gotAtk, hp, atk)
		}
	}
}

func TestFix93_PortalTakesOnlyTheGroup(t *testing.T) {
	d := enterDigital(t, 1, 2, 3)
	d.shards()
	d.beat(dungeonrun.DigitalSteelNPCID, dungeonrun.DigitalDragonNPCID)
	d.gate(dungeonrun.DigitalForestGateNPCID, dungeonrun.DigitalTruthMap)
	start := d.place(3)
	d.setAFK(3, true)
	d.click(1, 2435)
	if d.place(1) != dungeonrun.M46Portals[2435] || d.place(2) != d.place(1) || d.place(3) != start {
		t.Fatalf("places %v %v %v", d.place(1), d.place(2), d.place(3))
	}
	d.click(3, 2434)
	if d.place(3) != dungeonrun.M46Portals[2434] || d.place(1) != dungeonrun.M46Portals[2435] {
		t.Fatal("the member could not take a gate alone")
	}
}

func TestFix93_TicketQuestCostsSilverAndOpensTheDoor(t *testing.T) {
	d := newDigitalTrip(t, 1, 2)
	for _, id := range d.ids {
		d.charRepo.chars[id].Money = 500000
		d.conns[id].SetSceneInfo(31, id)
		d.take(id, dungeonrun.DigitalOpenQuestID, 200)
		d.finish(id, dungeonrun.DigitalOpenQuestID)
		if ch := d.charRepo.chars[id]; ch.Money != 0 || d.countBagItem(id, dungeonrun.DigitalTicketID)+d.questBag(id) != 5 {
			t.Fatalf("player %d: %d silver left, %d tickets", id, ch.Money, d.countBagItem(id, dungeonrun.DigitalTicketID)+d.questBag(id))
		}
		d.conns[id].SetSceneInfo(dungeonrun.DigitalExitMap, id)
	}
	d.open(1, "Đơn giản")
	d.at(dungeonrun.DigitalForestMap, 1, 2)
}
