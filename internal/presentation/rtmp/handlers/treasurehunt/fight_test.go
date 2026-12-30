// Matching, points, fatigue, the winners of 20:00 and what they dig.
package treasurehunt

import (
	"context"
	"fmt"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	domain "mcgame-server/internal/domain/treasurehunt"
)

const treasure = 930100000

func fighting(t *testing.T, ids ...int64) *bench {
	b := newBench(t)
	b.join(ids...)
	b.now = clock(19, 29, 0)
	return b
}

func TestMatchingAndPoints(t *testing.T) {
	b := fighting(t, 1, 2, 3, 4, 5, 6)
	b.group(1, 3)
	b.group(4, 2, 1)
	b.group(1, 3)
	b.at(clock(19, 29, 59))
	want(t, "not yet", len(b.duels), 0)
	b.at(clock(19, 30, 0))
	want(t, "duels", len(b.duels), 2)
	want(t, "groups meet", b.sides(0), "[[1 3] [4 2]]")
	want(t, "solo meet", b.sides(1), "[[5] [6]]")
	b.endDuel(0, combatdomain.SideEnemy, 1, 3)
	want(t, "three each", b.bracket(0).Score, [2]int{0, 6})
	want(t, "revived", b.chars.Get(1).CurrentHP, 100)
	want(t, "loser told", b.spies[1].count("Bạn đã thua, đội đối phương được 6 điểm"), 1)
	want(t, "winner told", b.spies[4].count("Chiến thắng! Đội của bạn được 6 điểm"), 1)
	want(t, "fatigue shown", b.spies[4].count("upLongBuff"), 1)
	b.endDuel(1, combatdomain.SidePlayer, 6)
	want(t, "red point", b.bracket(0).Score, [2]int{3, 6})
	b.at(clock(19, 30, 49))
	want(t, "tired", len(b.duels), 2)
	b.h.parcels[6] = []string{"x"}
	want(t, "result not read yet", b.h.resting(6, day{now: clock(19, 50, 0)}), true)
	delete(b.h.parcels, 6)
	b.at(clock(19, 30, 50))
	want(t, "rested", len(b.duels), 4)
	want(t, "loser stays", b.mapOf(1), domain.MapID)
}

func TestLeaderDecidesFatigue(t *testing.T) {
	b := fighting(t, 1, 2, 3)
	b.h.tired[1] = clock(19, 31, 0)
	b.group(1, 3)
	b.at(clock(19, 30, 0))
	want(t, "leader tired", len(b.duels), 0)
	b.group(3, 1)
	b.at(clock(19, 30, 5))
	want(t, "leader rested", b.sides(0), "[[3 1] [2]]")
}

func TestClosestOpponent(t *testing.T) {
	b := fighting(t, 1, 2, 3, 4)
	for id, level := range map[int64]int{1: 58, 2: 41, 3: 42, 4: 57} {
		b.edit(id, func(c *domainchar.Character) { c.Level = level })
	}
	b.at(clock(19, 30, 0))
	want(t, "strong", b.sides(0), "[[1] [4]]")
	want(t, "weak", b.sides(1), "[[3] [2]]")
}

func TestNumbersBeforeLevels(t *testing.T) {
	b := fighting(t, 1, 2, 3, 4, 6)
	b.store.entries["2026-03-28"][6].Side = domain.Blue
	b.group(1, 3)
	b.group(2, 4)
	for id, level := range map[int64]int{2: 45, 4: 45} {
		b.edit(id, func(c *domainchar.Character) { c.Level = level })
	}
	b.at(clock(19, 30, 0))
	want(t, "two meet two", b.sides(0), "[[1 3] [2 4]]")
}

func TestOtherBracketsAndMapsStayOut(t *testing.T) {
	b := newBench(t)
	b.edit(9, func(c *domainchar.Character) { c.Level = 105 })
	b.conns[9].SetChannelID(0)
	b.join(1, 2, 3, 4, 9)
	b.group(1, 9)
	b.now = clock(19, 29, 0)
	b.TransportPlayer(3, 5, 0, 0)
	d, _ := b.h.today(b.ctx(1).Context)
	alone, _ := b.h.teamOf(b.ctx(1).Context, d, 1)
	outside, _ := b.h.teamOf(b.ctx(1).Context, d, 3)
	want(t, "teams", fmt.Sprint(alone.ids, outside.ids), "[1] []")
}

func TestWhoIsNotMatched(t *testing.T) {
	b := fighting(t, 1, 2, 3, 4, 9)
	b.at(clock(19, 29, 30))
	b.drop(2)
	b.conns[4].SetChannelID(2)
	b.at(clock(19, 30, 0))
	want(t, "nobody left", len(b.duels), 0)
	b.conns[4].SetChannelID(0)
	b.noFight = errTest
	b.at(clock(19, 30, 5))
	b.noFight = nil
	b.group(1, 3)
	b.groups[1].Members[1].AFK = true
	d, _ := b.h.today(context.Background())
	alone, leads := b.h.teamOf(context.Background(), d, 3)
	want(t, "afk fights alone", fmt.Sprint(alone.ids, leads), "[3] true")
	b.active[3] = true
	b.at(clock(19, 30, 10))
	want(t, "not with the leader", b.sides(0), "[[1] [4]]")
	b.now = clock(20, 0, 0)
	b.endDuel(0, combatdomain.SidePlayer, 4)
	want(t, "late duel", b.bracket(0).Score, [2]int{0, 0})
	want(t, "late told", b.spies[1].count("không được tính điểm"), 1)
}

func TestDrawnAndFledDuels(t *testing.T) {
	b := fighting(t, 1, 2)
	b.at(clock(19, 30, 0))
	b.duels[0].CurrentRound = 30
	b.endDuel(0, combatdomain.SidePlayer)
	want(t, "time up", b.bracket(0).Score, [2]int{0, 0})
	b.at(clock(19, 31, 0))
	b.duels[1].CurrentRound = 30
	b.endDuel(1, combatdomain.SidePlayer, 2)
	want(t, "last round knockout", b.bracket(0).Score, [2]int{3, 0})
	b.at(clock(19, 32, 0))
	b.duels[2].SetPlayerFled()
	b.endDuel(2, combatdomain.SidePlayer)
	want(t, "fled", b.bracket(0).Score, [2]int{3, 3})
	b.duels[0].ID = "elsewhere"
	before := b.spies[1].count("không được tính điểm")
	b.endDuel(0, combatdomain.SidePlayer)
	want(t, "other battles are left alone", b.spies[1].count("không được tính điểm"), before)
	want(t, "other battles", b.bracket(0).Score, [2]int{3, 3})
}

func TestWinnersStayAndDig(t *testing.T) {
	b := fighting(t, 1, 2, 3, 4)
	b.bracket(0).Score = [2]int{3, 4}
	b.noFight = errTest
	b.at(clock(19, 59, 59))
	want(t, "open", b.bracket(0).State, "open")
	b.click(2, treasure)
	want(t, "too early", b.entry(2).Digs, 0)
	b.active[1] = true
	b.now = clock(20, 0, 0)
	b.h.Tick(b.ctx(1).Context)
	want(t, "winner", fmt.Sprint(b.bracket(0).State, b.bracket(0).Winner), "won1")
	want(t, "told", b.spies[2].count("Đội Đỏ 3 điểm, Đội Xanh 4 điểm. Đội Xanh thắng!"), 1)
	want(t, "fighting loser stays", b.mapOf(1), domain.MapID)
	want(t, "loser home", b.mapOf(3), domain.HomeMapID)
	want(t, "winner stays", b.mapOf(2), domain.MapID)
	want(t, "treasure", len(b.list(0)), 46)
	delete(b.active, 1)
	b.click(1, treasure)
	want(t, "loser cannot dig", b.spies[1].count("Chỉ người của đội thắng"), 1)
	b.click(2, treasure)
	want(t, "found", b.spies[2].count("Đào được 1 Kim."), 1)
	want(t, "gone at once", len(b.list(0)), 45)
	b.h.Tick(b.ctx(1).Context)
	want(t, "stays gone", len(b.list(0)), 45)
	b.click(4, treasure)
	want(t, "dug once", b.spies[4].count("không còn nữa"), 1)
	b.click(4, treasure+1000+1)
	b.click(4, treasure+100+1)
	want(t, "other channel or wave", b.entry(4).Digs, 0)
	for i := 1; i <= 12; i++ {
		b.click(2, treasure+i)
	}
	want(t, "ten each", b.entry(2).Digs, 10)
	b.at(clock(20, 5, 0))
	want(t, "second batch", len(b.list(0)), 46)
	want(t, "new ids", b.list(0)["930100100"] != nil, true)
	b.now = clock(20, 10, 0)
	b.click(4, treasure+200)
	want(t, "too late", b.entry(4).Digs, 0)
	b.at(clock(20, 10, 0))
	want(t, "closed", b.mapOf(2), domain.HomeMapID)
	want(t, "no refund", len(b.mail), 0)
}

func TestFinds(t *testing.T) {
	b := fighting(t, 1, 2)
	b.bracket(0).Score = [2]int{1, 0}
	b.at(clock(20, 0, 0))
	at := treasure
	dig := func(roll int) {
		b.roll = func(n int) int {
			want(t, "total weight", n, 5388)
			return roll
		}
		at++
		b.click(1, at)
	}
	find := func(tid int) *domainitem.Item {
		items, _ := b.items.FindByCharacterAndSlotType(b.ctx(1).Context, 1, domainitem.SlotTypeBag)
		for _, it := range items {
			if it.TemplateID == tid {
				return it
			}
		}
		return &domainitem.Item{}
	}
	dig(4999)
	want(t, "metal", fmt.Sprint(find(24).StackCount, find(24).ColorCode, find(24).IsBound), "1 3 false")
	want(t, "common", b.spies[2].count("may mắn"), 0)
	dig(5000)
	want(t, "stones", fmt.Sprint(find(5).StackCount, find(5).IsBound), "20 true")
	dig(5300)
	ring := find(521)
	want(t, "ring", fmt.Sprint(ring.StackCount, ring.ColorCode, ring.IsBound, ring.ItemType == domainitem.ItemTypeEquipment), "1 5 true true")
	want(t, "ring shown", b.spies[1].count("onAddCharactorSlot"), 3)
	want(t, "ring announced", b.spies[2].count("P1 đào kho báu trong Đấu Trường Đoạt Bảo và may mắn nhận được 1 Nhan"), 1)
	b.noPet = errTest
	dig(5303)
	want(t, "dig given back", b.entry(1).Digs, 3)
	b.noPet = nil
	at--
	dig(5303)
	want(t, "pet", fmt.Sprint(b.pets), "[1 [1088] 16]")
	want(t, "pet shown", b.spies[1].count("onAddPet"), 1)
	dig(5387)
	want(t, "spirit announced", b.spies[2].count("may mắn nhận được 1 Linh"), 1)
	b.noRoom = true
	dig(0)
	want(t, "no pet slot", b.spies[1].count("túi pet"), 1)
	b.noRoom = false
	for i := 0; i < 400; i++ {
		_ = b.items.Create(b.ctx(1).Context, &domainitem.Item{CharacterID: 1, TemplateID: 9999, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: i, StackCount: 1})
	}
	dig(0)
	want(t, "full bag", b.spies[1].count("Túi đồ đã đầy"), 1)
	want(t, "digs", b.entry(1).Digs, 5)
}

func TestVerdicts(t *testing.T) {
	b := fighting(t, 1, 2)
	rolls := []int{29, 29, 1}
	b.roll = func(int) int { r := rolls[0]; rolls = rolls[1:]; return r }
	b.at(clock(20, 0, 0))
	want(t, "dice", b.spies[2].count("Đội Đỏ 30, Đội Xanh 31. Đội Xanh thắng"), 1)
	b = fighting(t, 1, 2)
	b.bracket(0).Score = [2]int{5, 0}
	b.do(1, leaveFunc, leaveYes)
	b.at(clock(19, 40, 5))
	want(t, "waits", b.bracket(0).State, "open")
	b.at(clock(20, 0, 0))
	want(t, "those who stay win", b.bracket(0).Winner, domain.Blue)
}

func TestTalk(t *testing.T) {
	b := newBench(t)
	b.do(1, scoreFunc)
	want(t, "nobody", b.spies[1].count("Chưa có ai tham gia"), 1)
	b.click(1, 47)
	b.join(1, 2)
	b.click(1, 930200000)
	b.bracket(0).Score = [2]int{4, 2}
	b.do(1, scoreFunc, guideFunc, closeFunc)
	want(t, "score", b.spies[1].count("28/03:\nNhóm cấp 40-59: Đội Đỏ 4 điểm, Đội Xanh 2 điểm."), 1)
	b.edit(1, func(c *domainchar.Character) { c.CurrentHP = 1 })
	b.do(1, healFunc)
	want(t, "healed", b.chars.Get(1).CurrentHP, 100)
	b.active[1] = true
	b.do(1, leaveYes, healFunc)
	want(t, "busy", b.spies[1].count(noteBusy), 2)
	if b.h.Click(b.ctx(1), 1, 48) || b.h.Script(b.ctx(1), 1, "other") {
		t.Fatal("not ours")
	}
	seven := make([]Line, 8)
	for i := range seven {
		seven[i].ID = i
	}
	b.h.Lines = func() []Line { return seven }
	first, _ := b.h.line(0)
	last, _ := b.h.line(4)
	want(t, "channels 3-7", fmt.Sprint(first.ID, last.ID), "2 6")
	b.h.Lines = func() []Line { return nil }
	b.active = map[int64]bool{}
	b.at(b.now.Add(time.Second))
}
