// Pairing, attacks with a Gai Achilles, what winners and losers get, and the wins on the board.
package achilles

import (
	"context"
	"fmt"
	"testing"

	domain "mcgame-server/internal/domain/achilles"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
)

func TestRoundsPairTheClosestLevels(t *testing.T) {
	b := newBench(t).join(1, 2, 3, 4)
	b.at(clock(19, 1, 59))
	want(t, "not before two minutes", len(b.duels), 0)
	b.at(clock(19, 2, 3))
	want(t, "duels", len(b.duels), 2)
	want(t, "low", b.who(0), "1 v 3")
	want(t, "high", b.who(1), "4 v 2")
	want(t, "arena", fmt.Sprint(b.duels[0].MapID, b.duels[0].ChannelID), "60 4")
	b.join(5)
	b.end(0, combatdomain.SidePlayer, 3)
	want(t, "winner", b.purse(1), "6/1")
	want(t, "loser", b.purse(3), "2/0")
	want(t, "winner told", b.spies[1].count("Chiến thắng! Nhận 6 Điểm Đấu Trường và 1 Huy chương Achilles."), 1)
	want(t, "loser told", b.spies[3].count("Bạn đã thua. Nhận 2 Điểm Đấu Trường."), 1)
	want(t, "points shown", b.spies[1].count("onAddMoney[1 btPnt 6 6]")+b.spies[1].count("onAddMoney[1 cbM 1 1]"), 2)
	want(t, "score shown", b.spies[1].count("DFUpdate[map[nextRound:117000 score:1 style:1 visible:true]]"), 1)
	want(t, "record to all", b.spies[5].count("onUpdateCrossDFRank[map[assasi:0 cid:1 level:60 name:P1 serverId:1 total:1]]"), 1)
	want(t, "revived", b.chars.Get(3).CurrentHP, 100)
	want(t, "both buffs", b.spies[3].count("upLongBuff"), 2)
	want(t, "achievements", fmt.Sprint(b.done), "map[1/4012:1 1/4013:1 3/4014:1 3/4015:1]")
	b.at(clock(19, 2, 10))
	want(t, "one pairing a round", len(b.duels), 2)
	b.end(1, combatdomain.SideEnemy, 4)
	want(t, "points by level", b.purse(2)+" "+b.purse(4), "14/1 2/0")
	b.now = clock(19, 3, 10)
	b.h.tired[2] = clock(19, 4, 1)
	b.at(clock(19, 4, 0))
	want(t, "tired one waits", len(b.duels), 4)
	want(t, "rested", b.who(2)+" "+b.who(3), "1 v 3 5 v 4")
}

func TestOddPlayerWaits(t *testing.T) {
	b := newBench(t).join(1, 2, 3)
	b.at(clock(19, 2, 0))
	want(t, "one duel", len(b.duels), 1)
	told := 0
	for id := int64(1); id <= 3; id++ {
		n := b.spies[id].count("chờ lượt sau")
		want(t, "the one told is the one waiting", n == 1, !b.active[id])
		told += n
	}
	want(t, "one told", told, 1)
}

func TestTiredUntilTheLastSecond(t *testing.T) {
	b := newBench(t).join(1, 3)
	b.h.tired[3] = clock(19, 2, 1)
	b.at(clock(19, 2, 0))
	want(t, "tired", len(b.duels), 0)
	b.h.tired[3] = clock(19, 4, 0)
	b.at(clock(19, 4, 0))
	want(t, "rested", len(b.duels), 1)
}

func TestWhoIsNotPaired(t *testing.T) {
	b := newBench(t).join(1, 2, 3, 4)
	b.now = clock(19, 3, 0)
	b.h.parcels[1] = []parcel{{tired: true}}
	b.conns[1].SetBattleID("other")
	b.h.tired[3] = clock(19, 4, 0)
	b.drop(4)
	b.at(clock(19, 4, 0))
	want(t, "nobody but two", b.who(0), "3 v 2")
	b.conns[1].ClearBattle()
	b.noFight = errTest
	b.end(0, combatdomain.SideEnemy, 3)
	b.at(clock(19, 6, 0))
	want(t, "not started", len(b.duels), 1)
	want(t, "result read, tired", b.h.held(1, b.h.tired), true)
}

func TestAttackWithSpike(t *testing.T) {
	b := newBench(t).join(1, 2, 3)
	b.spikes(1, 9)
	want(t, "attack", b.stab(1, 2), true)
	want(t, "spike used", b.left(1), 8)
	want(t, "duel", b.who(0), "1 v 2")
	want(t, "target warned", b.spies[2].count("P1 dùng Gai Achilles truy sát bạn!"), 1)
	want(t, "first spike", b.done["1/4011"], 1)
	want(t, "busy target", b.stab(3, 2), false)
	want(t, "told busy", b.spies[3].count("đang giao chiến"), 1)
	want(t, "busy attacker", b.stab(1, 3), false)
	want(t, "attacker keeps spikes", b.left(1), 8)
	b.end(0, combatdomain.SideEnemy, 1)
	want(t, "defender wins", b.purse(2), "6/1")
	want(t, "attacker gets nothing", b.purse(1), "0/0")
	want(t, "attack counted", *b.rows[2], row{spike: 1})
	want(t, "guard only", b.spies[2].count("upLongBuff"), 1)
	want(t, "not tired", b.h.held(1, b.h.tired), false)
	want(t, "guarded", b.stab(1, 2), false)
	want(t, "told guarded", b.spies[1].count("Bảo Hộ Tấn Công"), 1)
	b.now = clock(19, 0, 20)
	want(t, "guard over", b.stab(1, 2), true)
	b.end(1, combatdomain.SidePlayer, 2)
	want(t, "attacker wins", b.purse(1), "15/1")
	want(t, "loser keeps", b.purse(2), "6/1")
}

func TestFiveAttacksOnTheSamePerson(t *testing.T) {
	b := newBench(t).join(1, 2, 3)
	b.spikes(1, 9)
	for i := 0; i < 5; i++ {
		want(t, "attack", b.stab(1, 2), true)
		b.end(i, combatdomain.SidePlayer, 2)
		b.now = b.now.Add(domain.Guard)
	}
	want(t, "sixth", b.stab(1, 2), false)
	want(t, "told", b.spies[1].count("tối đa 5 lần"), 1)
	want(t, "spikes", b.left(1), 4)
	want(t, "someone else", b.stab(1, 3), true)
}

func TestAttacksThatAreRefused(t *testing.T) {
	b := newBench(t).join(1, 2)
	refused := func(a, c int64, text string) {
		t.Helper()
		before := b.spies[a].count(text)
		want(t, "refused: "+text, b.stab(a, c), false)
		want(t, text, b.spies[a].count(text), before+1)
		want(t, "no fight", len(b.duels), 0)
	}
	_ = b.items.Create(context.Background(), &domainitem.Item{CharacterID: 1, TemplateID: 5, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 2, StackCount: 0})
	refused(1, 2, "Cần có Gai Achilles")
	b.spikes(1, 1)
	b.spikes(3, 1)
	refused(3, 1, "Chỉ có thể truy sát trong")
	refused(1, 1, "chính mình")
	refused(1, 3, "không còn ở Chiến Trường")
	refused(1, 77, "không còn ở Chiến Trường")
	b.edit(2, func(c *domainchar.Character) { c.CurrentHP = 0 })
	refused(1, 2, "Đối thủ chưa thể giao chiến")
	b.edit(2, func(c *domainchar.Character) { c.CurrentHP = 9 })
	b.edit(1, func(c *domainchar.Character) { c.CurrentHP = 0 })
	refused(1, 2, "hãy hồi phục trước")
	b.edit(1, func(c *domainchar.Character) { c.CurrentHP = 9 })
	b.h.parcels[2] = []parcel{{}}
	refused(1, 2, "Bảo Hộ Tấn Công")
	b.h.parcels = map[int64][]parcel{}
	b.failDB = errTest
	refused(1, 2, noteFailed)
	b.failDB, b.noFight = nil, errTest
	refused(1, 2, noteFailed)
	want(t, "spike given back", b.left(1), 1)
	want(t, "attack given back", b.attacks["1>2"], 0)
	want(t, "no achievement", len(b.done), 0)
	b.noFight = nil
	b.now = clock(22, 0, 0)
	refused(1, 2, "Chỉ có thể truy sát trong")
	b.now = clock(21, 59, 59)
	want(t, "last second", b.stab(1, 2), true)
	b.now = clock(22, 1, 0)
	b.end(0, combatdomain.SidePlayer, 2)
	want(t, "late fight counts", *b.rows[1], row{spike: 1})
	want(t, "for its Saturday", b.contests["2026-03-28"], true)
}

func TestDrawnAndFledFights(t *testing.T) {
	b := newBench(t).join(1, 3)
	b.spikes(1, 9)
	b.at(clock(19, 2, 0))
	b.duels[0].CurrentRound = 30
	b.end(0, combatdomain.SideEnemy)
	want(t, "both like losers", b.purse(1)+" "+b.purse(3), "2/0 2/0")
	want(t, "told", b.spies[3].count("không phân thắng bại. Nhận 2 Điểm Đấu Trường."), 1)
	want(t, "no win", len(b.rows)+len(b.done), 0)
	b.now = clock(19, 3, 0)
	b.stab(1, 3)
	b.duels[1].CurrentRound = 30
	b.end(1, combatdomain.SideEnemy)
	want(t, "drawn attack", b.purse(1)+" "+b.purse(3), "2/0 2/0")
	b.now = clock(19, 4, 0)
	b.stab(1, 3)
	b.duels[2].CurrentRound = 30
	b.end(2, combatdomain.SidePlayer, 3)
	want(t, "knocked out in the last round", b.purse(1), "8/1")
	b.now = clock(19, 5, 0)
	b.stab(1, 3)
	b.duels[3].CurrentRound = 30
	b.duels[3].SetPlayerFled()
	b.end(3, combatdomain.SidePlayer)
	want(t, "fled", b.purse(1)+" "+b.purse(3), "8/1 8/1")
}

func TestOtherBattlesAndMissingPlayers(t *testing.T) {
	b := newBench(t).join(1, 3)
	b.at(clock(19, 2, 0))
	battle := b.duels[0]
	battle.ID = "elsewhere"
	b.h.OnPVPEnd(context.Background(), battle, combatdomain.SidePlayer)
	want(t, "not ours", len(b.h.parcels), 0)
	battle.ID = "b0"
	b.drop(3)
	b.failDB = errTest
	b.end(0, combatdomain.SidePlayer, 3)
	want(t, "paid although not counted", b.purse(1), "6/1")
	want(t, "no score", b.spies[1].count("score:"), 0)
	want(t, "kept for the return", len(b.h.parcels[3]), 1)
	b.h.OnPVPEnd(context.Background(), battle, combatdomain.SidePlayer)
	want(t, "once", b.purse(1), "6/1")
	b.failDB = nil
	b.connect(3, domain.MapID, 4)
	b.at(clock(19, 3, 0))
	want(t, "told on return", b.spies[3].count("Bạn đã thua"), 1)
	want(t, "tired on return", b.h.held(3, b.h.tired), true)
}

func TestReadAfterLeaving(t *testing.T) {
	b := newBench(t).join(1)
	b.h.parcels[1] = []parcel{{text: "x", wins: 3}}
	b.TransportPlayer(1, 9, 0, 0)
	b.conns[1].SetBattleID("b")
	b.h.AfterBattle(context.Background(), 1)
	want(t, "not during a battle", b.spies[1].count("MidMsgOrNote[x]"), 0)
	b.conns[1].ClearBattle()
	b.h.AfterBattle(context.Background(), 1)
	want(t, "text", b.spies[1].count("MidMsgOrNote[x]"), 1)
	want(t, "nothing else", b.spies[1].count("upLongBuff")+b.spies[1].count("DFUpdate"), 0)
}
