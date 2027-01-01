// FIX_111-4 play-through tests: entering, the rule of each stage, chests and tickets, leaving, and the end of a season.
package npc_test

import (
	"context"
	"slices"
	"testing"
	"time"

	app "mcgame-server/internal/application/skypark"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/skypark"
)

func (p *parkTrip) expectStage(stage int, cleared bool) {
	p.t.Helper()
	if park := p.park(); park.Stage != stage || park.Cleared != cleared {
		p.t.Fatalf("stage %d cleared=%v, want %d %v", park.Stage, park.Cleared, stage, cleared)
	}
}

func (p *parkTrip) openChests(id int64) {
	p.t.Helper()
	for _, sp := range p.spawns(app.ChestNPC + p.park().Stage - 1) {
		p.click(id, sp.ID)
	}
}

func TestSkyParkDoorAndStartStage(t *testing.T) {
	p := newParkTrip(t, 1, 2)
	p.charRepo.chars[2].Level = 49
	p.script(1, "sky_enter")
	if !p.heard(1, "chưa đủ cấp 50") || p.mapOf(1) != app.TownMapID {
		t.Fatal("a member below level 50 must stop the whole team")
	}
	p.charRepo.chars[2].Level = 60
	p.script(2, "sky_enter")
	if !p.heard(2, "đội trưởng") || p.mapOf(2) != app.TownMapID {
		t.Fatal("only the leader opens the park")
	}
	domain.Apply(nil)
	p.script(1, "sky_enter")
	if p.mapOf(1) != app.TownMapID {
		t.Fatal("a closed park lets nobody in")
	}
	if text, options := p.h.GateMenu(); len(options) != 1 || options[0]["func"] != "sky_rules" || text == "" {
		t.Fatalf("closed menu is %q %v", text, options)
	}
	domain.Apply([]byte(openPark))
	p.passed(3, 2)
	p.script(1, "sky_enter")
	p.expectStage(4, false)
	p.at(150004, 1, 2)
	if len(p.all(2, "onOpenTKYYHInfoPanel")) != 1 {
		t.Fatal("every member sees the poster")
	}
}

func TestSkyParkAllPassedTeamWaitsForNextWeek(t *testing.T) {
	p := newParkTrip(t, 1)
	p.passed(6, 1)
	p.script(1, "sky_enter")
	if p.mapOf(1) != app.TownMapID {
		t.Fatal("a finished week must not open a run")
	}
	p.now = time.Date(2027, 1, 14, 5, 59, 0, 0, p.now.Location())
	p.script(1, "sky_enter")
	if p.mapOf(1) != app.TownMapID {
		t.Fatal("the week changes at 6:00 on Thursday, not before")
	}
	p.now = p.now.Add(time.Minute)
	p.script(1, "sky_enter")
	p.expectStage(1, false)
}

func TestSkyParkSpeedStageAndChests(t *testing.T) {
	p := newParkTrip(t, 1, 2)
	p.enterAt(1)
	p.script(1, "sky_fight_2603")
	battle, _ := p.combatSvc.GetPlayerBattle(2)
	if battle == nil || battle.Rules().RoundLimit() != app.SpeedRounds || len(battle.GetParticipantsBySide(combatdomain.SideEnemy)) != 10 {
		t.Fatalf("stage 1 needs 10 monsters and 3 rounds, got %+v", battle)
	}
	p.ended(1, combatdomain.SideEnemy, 3)
	p.expectStage(1, false)
	p.script(1, "sky_fight_2603")
	p.ended(1, combatdomain.SidePlayer, 3)
	p.expectStage(1, true)
	p.script(1, "sky_fight_2603")
	if p.conns[1].IsInBattle() {
		t.Fatal("a passed stage cannot be fought again")
	}
	if got := len(p.spawns(2607)); got != 2 {
		t.Fatalf("%d chests, want one per member", got)
	}
	p.script(1, "sky_next")
	p.expectStage(1, true)
	p.click(2, p.spawns(2607)[0].ID)
	if p.charRepo.chars[1].SkyParkTickets != 0 || p.charRepo.chars[2].SkyParkTickets != 0 {
		t.Fatal("a member cannot open the chest of somebody else")
	}
	p.click(1, p.spawns(2607)[0].ID)
	p.openChests(1)
	for _, id := range p.ids {
		if got := p.charRepo.chars[id].SkyParkTickets; got != 200 {
			t.Fatalf("player %d has %d tickets, want 200 once", id, got)
		}
	}
	p.script(1, "sky_next")
	p.expectStage(2, false)
	p.at(150002, 1, 2)
}

func TestSkyParkChestSurvivesFailedSave(t *testing.T) {
	p := newParkTrip(t, 1)
	p.enterAt(5)
	p.script(1, "sky_fight_2602")
	p.ended(1, combatdomain.SidePlayer, 2)
	p.store.down = true
	p.openChests(1)
	if p.charRepo.chars[1].SkyParkTickets != 0 || len(p.spawns(2611)) != 1 {
		t.Fatal("a failed save must leave the chest closed")
	}
	p.store.down = false
	p.openChests(1)
	if p.charRepo.chars[1].SkyParkTickets != 400 || len(p.spawns(2611)) != 0 {
		t.Fatal("the chest must open on the next try")
	}
}

func (p *parkTrip) answerAll(id int64, wrong int) {
	p.t.Helper()
	for i := range app.QuizQuestions {
		quiz := p.park().Quiz
		right := p.gd.GetAnswer(int(quiz.Questions[quiz.Done[id]])).R
		letter := right
		if i < wrong {
			letter = map[bool]string{true: "B", false: "A"}[right == "A" || right == "a"]
		}
		if _, err := p.h.AnswerMQDT(p.ctx(id), []interface{}{float64(1), float64(id), letter}); err != nil {
			p.t.Fatal(err)
		}
	}
}

func TestSkyParkQuiz(t *testing.T) {
	p := newParkTrip(t, 1, 2)
	p.enterAt(2)
	if res, _ := p.h.AnswerMQDT(p.ctx(1), []interface{}{1.0, 1.0, "A"}); res != nil {
		t.Fatal("no answers before the quiz is open")
	}
	p.script(1, "sky_fight_2604")
	if len(p.all(2, "onOpenMQDT")) != 1 {
		t.Fatal("every member gets the questions")
	}
	p.answerAll(1, 2)
	p.answerAll(2, 2)
	if res, _ := p.h.AnswerMQDT(p.ctx(2), []interface{}{1.0, 2.0, "A"}); res != nil {
		t.Fatal("ten answers are all a member has")
	}
	_, _ = p.h.CompleteMQDT(p.ctx(2), []interface{}{1.0})
	if p.conns[1].IsInBattle() {
		t.Fatal("only the leader hands in")
	}
	_, _ = p.h.CompleteMQDT(p.ctx(1), []interface{}{1.0})
	if !p.conns[2].IsInBattle() || p.park().Cleared {
		t.Fatal("four mistakes must start the penalty fight")
	}
	p.ended(1, combatdomain.SideEnemy, 5)
	if p.park().Quiz != nil {
		t.Fatal("a lost penalty brings new questions")
	}
	p.script(1, "sky_fight_2604")
	p.answerAll(1, 1)
	p.answerAll(2, 2)
	_, _ = p.h.CompleteMQDT(p.ctx(1), []interface{}{1.0})
	p.expectStage(2, true)
}

func TestSkyParkBalance(t *testing.T) {
	p := newParkTrip(t, 1)
	p.enterAt(3)
	fight := func(host string, npc, rounds int) {
		p.script(1, "sky_fight_"+host)
		p.ended(1, combatdomain.SidePlayer, rounds)
	}
	fight("2598", 2598, 2)
	fight("2599", 2599, 6)
	p.expectStage(3, false)
	if len(p.park().Rounds) != 0 {
		t.Fatal("a gap of 4 rounds means both fights again")
	}
	fight("2599", 2599, 5)
	fight("2598", 2598, 2)
	p.expectStage(3, true)
}

func TestSkyParkBoxes(t *testing.T) {
	p := newParkTrip(t, 1, 2)
	p.enterAt(4)
	if len(p.spawns(app.BoxNPC)) != 0 {
		t.Fatal("boxes appear after the leader starts")
	}
	p.svc.SetRoll(func(int) int { return 7 })
	p.script(1, "sky_fight_2606")
	boxes := p.spawns(app.BoxNPC)
	if len(boxes) != app.BoxCount {
		t.Fatalf("%d boxes, want %d", len(boxes), app.BoxCount)
	}
	if p.park().CanEase() {
		t.Fatal("boxes cannot be made easier after the start")
	}
	p.separateGroups()
	p.click(2, boxes[0].ID)
	if !p.conns[2].IsInBattle() || p.conns[1].IsInBattle() {
		t.Fatal("a wrong box fights only the group of whoever opened it")
	}
	p.click(1, boxes[7].ID)
	if p.park().Hunt.Finder != 1 || len(p.store.earned[1]) != 0 {
		t.Fatal("the real box is found, and it was not the first try")
	}
	p.script(1, "sky_pass_2606")
	p.expectStage(4, false)
	p.ended(2, combatdomain.SideEnemy, 1)
	p.script(1, "sky_pass_2606")
	p.expectStage(4, false)
	if !p.heard(1, "chưa vào lại nhóm") {
		t.Fatal("the leader passes only with the whole group")
	}
}

func TestSkyParkFirstBoxEarnsAchievement(t *testing.T) {
	p := newParkTrip(t, 1)
	p.enterAt(4)
	p.svc.SetRoll(func(int) int { return 3 })
	p.script(1, "sky_fight_2606")
	p.click(1, p.spawns(app.BoxNPC)[3].ID)
	p.script(1, "sky_pass_2606")
	p.expectStage(4, true)
	if !slices.Equal(p.store.earned[1], []int64{app.AchievementFirstBox}) {
		t.Fatalf("earned %v", p.store.earned[1])
	}
}

func TestSkyParkSniper(t *testing.T) {
	for _, c := range []struct {
		victim int64
		want   combatdomain.Side
	}{{2321, combatdomain.SidePlayer}, {2322, combatdomain.SideEnemy}} {
		p := newParkTrip(t, 1)
		p.enterAt(5)
		p.script(1, "sky_fight_2602")
		battle, _ := p.combatSvc.GetPlayerBattle(1)
		for _, foe := range battle.GetParticipantsBySide(combatdomain.SideEnemy) {
			if foe.EntityID == c.victim {
				foe.TakeDamage(foe.CurrentHP)
				break
			}
		}
		if ended, winner := battle.CheckVictory(); !ended || winner != c.want {
			t.Fatalf("killing %d: ended=%v winner=%v", c.victim, ended, winner)
		}
	}
}

func TestSkyParkEasierStage(t *testing.T) {
	p := newParkTrip(t, 1)
	p.enterAt(1)
	life := func() int {
		out, err := p.svc.Enemies(p.park(), app.Fight{Host: 2603, Slot: -1}, 100, 1)
		if err != nil {
			t.Fatal(err)
		}
		return out[0].Life
	}
	before := life()
	p.script(1, "sky_easy_2603")
	if p.park().Easy || !p.heard(1, "Cần 1 Ghi Chép Vượt Ải") {
		t.Fatal("easing needs the item")
	}
	p.give(1, app.EasyItemID, 2)
	p.script(1, "sky_easy_2603")
	p.script(1, "sky_easy_2603")
	left, _ := p.itemSvc.CountCarriedItemsByTemplateID(context.Background(), 1, app.EasyItemID)
	if !p.park().Easy || left != 1 {
		t.Fatalf("easy=%v, %d items left, want exactly one used", p.park().Easy, left)
	}
	if after := life(); after < before*69/100 || after > before*71/100 {
		t.Fatalf("life %d after %d, want 30%% less", after, before)
	}
}

func TestSkyParkLeavingAndFinish(t *testing.T) {
	p := newParkTrip(t, 1, 2)
	p.enterAt(6)
	p.script(1, "sky_fight_2605")
	p.ended(1, combatdomain.SidePlayer, 9)
	p.expectStage(6, true)
	p.script(1, "sky_exit")
	p.expectStage(6, true)
	p.openChests(1)
	p.script(1, "sky_exit")
	p.at(app.TownMapID, 1, 2)
	if _, _, ok := p.svc.RunOf(2); ok {
		t.Fatal("the run ends with its leader")
	}
	if p.charRepo.chars[2].SkyParkTickets != 500 {
		t.Fatalf("player 2 has %d tickets", p.charRepo.chars[2].SkyParkTickets)
	}
}

func TestSkyParkSeasonEnd(t *testing.T) {
	p := newParkTrip(t, 1)
	p.charRepo.chars[1].SkyParkTickets = 777
	p.enterAt(1)
	domain.Apply([]byte(`{"enabled":false}`))
	p.h.Tick(context.Background())
	p.at(app.TownMapID, 1)
	if p.charRepo.chars[1].SkyParkTickets != 777 {
		t.Fatal("switching the event off must not take tickets")
	}
	domain.Apply([]byte(openPark))
	p.now = time.Date(2027, 1, 31, 0, 0, 0, 0, p.now.Location())
	p.h.Tick(context.Background())
	if p.charRepo.chars[1].SkyParkTickets != 0 {
		t.Fatal("tickets expire with the season")
	}
}
