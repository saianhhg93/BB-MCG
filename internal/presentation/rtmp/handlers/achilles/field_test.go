// Who gets into the arena, what it costs, what is closed inside, and the board on the screen.
package achilles

import (
	"context"
	"fmt"
	"testing"

	domain "mcgame-server/internal/domain/achilles"
	domainchar "mcgame-server/internal/domain/character"
	domaingroup "mcgame-server/internal/domain/group"
	"mcgame-server/internal/infrastructure/rtmp"
)

func TestEntranceAndFee(t *testing.T) {
	b := newBench(t)
	refused := func(id int64, text string) {
		t.Helper()
		before := b.spies[id].count(text)
		b.do(id, enterFunc)
		want(t, text, b.spies[id].count(text), before+1)
		want(t, "stays home", b.mapOf(id), domain.HomeMapID)
		want(t, "not charged", b.chars.Get(id).Money >= 1_000_000 || b.chars.Get(id).Money == 9_999, true)
	}
	b.now = clock(18, 59, 59)
	refused(1, "19:00 đến 22:00")
	b.now = clock(22, 0, 0)
	refused(1, "19:00 đến 22:00")
	b.now = clock(19, 0, 0)
	refused(6, "cấp 50 trở lên")
	b.conns[1].SetChannelID(5)
	refused(1, "chỉ mở ở kênh BB 1")
	b.conns[1].SetChannelID(4)
	b.groups[1] = &domaingroup.Group{LeaderID: 1}
	refused(1, "hãy rời nhóm trước")
	delete(b.groups, 1)
	b.active[1] = true
	refused(1, noteBusy)
	delete(b.active, 1)
	b.stuck = true
	refused(1, noteFailed)
	b.stuck = false
	b.edit(3, func(c *domainchar.Character) { c.Money = 9_999 })
	refused(3, "không đủ 10.000 Bạc")
	b.edit(6, func(c *domainchar.Character) { c.Level = 50 })
	b.join(1, 6)
	want(t, "fee", b.chars.Get(1).Money, int64(990_000))
	want(t, "fee shown", b.spies[1].count("onAddMoney[1 money -10000 990000]"), 1)
	b.do(1, leaveFunc)
	want(t, "home", b.mapOf(1), domain.HomeMapID)
	want(t, "board hidden", b.spies[1].count("visible:false"), 1)
	b.join(1)
	want(t, "fee every time", b.chars.Get(1).Money, int64(980_000))
	b.TransportPlayer(1, 9, 0, 0)
	b.do(1, enterFunc)
	want(t, "only from the city", b.mapOf(1), 9)
	b.h.Lines = func() []Line { return nil }
	want(t, "no channel", b.h.admit(b.ctx(2), 2), noteFailed)
}

func TestMenus(t *testing.T) {
	b := newBench(t)
	want(t, "master", b.h.Click(b.ctx(1), 1, 1522) && b.spies[1].count(enterFunc) == 1, true)
	want(t, "gate", b.h.Click(b.ctx(1), 1, 1523) && b.spies[1].count(leaveFunc) == 1, true)
	want(t, "others", b.h.Click(b.ctx(1), 1, 47) || b.h.Script(b.ctx(1), 1, "x"), false)
	b.do(1, guideFunc)
	want(t, "guide", b.spies[1].count("Truy sát"), 1)
	b.do(1, leaveFunc)
	want(t, "leaving from outside", b.spies[1].count("visible:false"), 0)
	b.edit(1, func(c *domainchar.Character) { c.CurrentHP = 3 })
	b.do(1, healFunc)
	want(t, "no healing outside", b.chars.Get(1).CurrentHP, 3)
	b.join(1)
	b.do(1, healFunc)
	want(t, "healed", b.chars.Get(1).CurrentHP, 100)
	b.active[1] = true
	b.do(1, leaveFunc)
	want(t, "fighting stays", b.mapOf(1), domain.MapID)
	want(t, "gate speaks", b.spies[1].count("onNpcMsg[1523 "+noteBusy), 1)
}

func TestClosedInside(t *testing.T) {
	b := newBench(t).join(1)
	asks := func(id int64, method string) bool {
		ctx := b.ctx(id)
		ctx.Method = method
		return b.h.Forbids(ctx)
	}
	for _, m := range []string{"buyItemClient", "openShopDirect", "newTrade", "groupInvite", "groupJoin", "reqAddGroup", "pkInvite"} {
		want(t, m, asks(1, m), true)
		want(t, m+" outside", asks(2, m), false)
	}
	want(t, "told", b.spies[1].count("không thể dùng Shop"), 7)
	want(t, "leaving a group", asks(1, "groupLeave"), false)
	want(t, "no connection", b.h.Forbids(&rtmp.RPCContext{Method: "newTrade"}), false)
}

func TestClosingAndOtherChannels(t *testing.T) {
	b := newBench(t).join(1, 2, 3)
	b.at(clock(19, 0, 5))
	want(t, "announced to all", b.spies[5].count("Chiến Trường Achilles đã mở"), 1)
	b.at(clock(19, 0, 10))
	want(t, "announced once", b.spies[5].count("Chiến Trường Achilles đã mở"), 1)
	b.drop(3)
	b.connect(3, domain.MapID, 5)
	b.edit(2, func(c *domainchar.Character) { c.CurrentHP = 0 })
	b.edit(1, func(c *domainchar.Character) { c.CurrentHP = 40 })
	b.at(clock(19, 0, 15))
	want(t, "wounded stay wounded", b.chars.Get(1).CurrentHP, 40)
	want(t, "wrong channel", b.mapOf(3), domain.HomeMapID)
	want(t, "fallen revived", b.chars.Get(2).CurrentHP, 100)
	b.noFight = errTest
	b.at(clock(21, 59, 59))
	want(t, "until the end", b.mapOf(1), domain.MapID)
	b.active[1] = true
	b.h.tired[2] = clock(23, 0, 0)
	b.at(clock(22, 0, 0))
	want(t, "fight goes on", b.mapOf(1), domain.MapID)
	want(t, "sent home", b.mapOf(2), domain.HomeMapID)
	want(t, "still counted", len(b.h.tired), 1)
	delete(b.active, 1)
	b.at(clock(22, 0, 5))
	want(t, "sent home afterwards", b.mapOf(1), domain.HomeMapID)
	want(t, "forgotten", len(b.h.tired)+len(b.h.boarded), 0)
}

func TestLateRestartDoesNotAnnounce(t *testing.T) {
	b := newBench(t)
	b.at(clock(19, 2, 0))
	want(t, "quiet", b.spies[1].count("đã mở"), 0)
}

func TestBoardOnScreen(t *testing.T) {
	b := newBench(t)
	b.rows[2], b.rows[3] = &row{match: 4, spike: 60}, &row{match: 1}
	b.join(3)
	b.at(clock(19, 0, 5))
	want(t, "not while loading", b.spies[3].count("DFUpdate"), 0)
	b.conns[3].SetBattleID("b")
	b.at(clock(19, 0, 7))
	want(t, "not while fighting", b.spies[3].count("DFUpdate"), 0)
	b.conns[3].ClearBattle()
	b.at(clock(19, 0, 10))
	want(t, "board", b.spies[3].count("DFUpdate[map[nextRound:110000 rankReset:true score:1 style:1 visible:true]]"), 1)
	want(t, "records", b.spies[3].count("onUpdateCrossDFRank"), 2)
	want(t, "record", b.spies[3].count("onUpdateCrossDFRank[map[assasi:60 cid:2 level:150 name:P2 serverId:1 total:54]]"), 1)
	b.at(clock(19, 0, 15))
	want(t, "once", b.spies[3].count("DFUpdate"), 1)
	b.at(clock(19, 2, 0))
	want(t, "next round", b.spies[3].count("DFUpdate[map[nextRound:120000]]"), 1)
	b.at(clock(21, 58, 0))
	want(t, "no round after the last", b.spies[3].count("DFUpdate"), 2)
	b.failDB = errTest
	want(t, "board not read", len(b.h.HeroBoard(context.Background())), 0)
	b.failDB = nil
	for id := int64(7); id <= 40; id++ {
		_ = b.chars.Update(context.Background(), &domainchar.Character{ID: id, Name: "Q"})
		b.rows[id] = &row{match: 1}
	}
	board := b.h.HeroBoard(context.Background())
	want(t, "thirty heroes", len(board), 30)
	want(t, "first hero", fmt.Sprint(board["1"]), "map[assasi:60 cid:2 level:150 name:P2 serverId:1 total:54]")
}
