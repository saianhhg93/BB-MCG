// Entering, paying, leaving, being sent home, losing the connection, refunds and the guardians of the first quarter of an hour.
package treasurehunt

import (
	"fmt"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/treasurehunt"
)

const (
	redBeast  = 930000000
	blueBeast = 930000015
)

func TestEnteringPaysOnceAndSplitsSides(t *testing.T) {
	b := newBench(t)
	b.now = clock(18, 59, 59)
	b.do(1, enterFunc, enterYes)
	want(t, "too early", b.spies[1].count("Chỉ có thể vào Đấu Trường Đoạt Bảo từ 19:00"), 2)
	b.at(clock(19, 0, 0))
	want(t, "called", b.spies[1].count("Đấu Trường Đoạt Bảo đã mở"), 1)
	b.at(clock(19, 0, 5))
	want(t, "called once", b.spies[1].count("Đấu Trường Đoạt Bảo đã mở"), 1)
	b.do(11, enterYes)
	want(t, "level 39", b.spies[11].count("Cần đạt cấp 40"), 1)
	b.do(1, enterFunc)
	want(t, "offer", b.spies[1].count("cấp 40-59 là 100000 Bạc"), 1)
	want(t, "offer is free", b.chars.Get(1).Money, 1_000_000)
	b.do(9, enterFunc)
	b.conns[9].SetChannelID(0)
	b.do(9, enterYes)
	want(t, "wrong channel", b.spies[9].count("Nhóm cấp 60-79 thi đấu ở kênh BB 2"), 1)
	b.conns[9].SetChannelID(1)
	b.join(1, 2, 3, 4, 9)
	want(t, "sides", fmt.Sprint(b.entry(1).Side, b.entry(2).Side, b.entry(3).Side, b.entry(4).Side, b.entry(9).Side), "0 1 0 1 0")
	want(t, "fee", b.chars.Get(1).Money, 900_000)
	want(t, "fee 60-79", b.chars.Get(9).Money, 800_000)
	want(t, "shown", b.spies[1].count("onAddMoney[1 money -100000 900000]"), 1)
	b.do(1, enterYes)
	want(t, "only from the city", b.spies[1].count("Hãy đến gặp Sứ Giả"), 1)
	b.do(1, leaveYes)
	want(t, "out", b.mapOf(1), domain.HomeMapID)
	want(t, "left", b.entry(1).In, false)
	b.join(1)
	want(t, "back for free", b.chars.Get(1).Money, 900_000)
	want(t, "same side", b.entry(1).Side, domain.Red)
	b.active[5] = true
	b.do(5, enterYes)
	want(t, "busy", b.spies[5].count(noteBusy), 1)
	delete(b.active, 5)
	b.edit(5, func(c *domainchar.Character) { c.Money = 99_999 })
	b.do(5, enterYes)
	want(t, "poor", b.spies[5].count("không đủ Bạc"), 1)
	want(t, "no entry", b.store.entries["2026-03-28"][5] == nil, true)
	want(t, "stays", b.mapOf(5), domain.HomeMapID)
	b.now = clock(19, 15, 0)
	b.do(6, enterYes)
	want(t, "too late", b.mapOf(6), domain.HomeMapID)
}

func TestSweepAndDisconnects(t *testing.T) {
	b := newBench(t)
	b.join(1, 2, 3, 4)
	b.TransportPlayer(8, domain.MapID, 0, 0)
	b.edit(1, func(c *domainchar.Character) { c.CurrentHP = 0 })
	b.at(clock(19, 1, 0))
	want(t, "stranger", b.mapOf(8), domain.HomeMapID)
	want(t, "revived", b.chars.Get(1).CurrentHP, 100)
	want(t, "gate stands", len(b.list(0)), 1)
	want(t, "no gate", len(b.list(9)), 0)
	b.TransportPlayer(4, 5, 0, 0)
	b.at(clock(19, 2, 0))
	want(t, "walked out", b.entry(4).In, false)
	b.TransportPlayer(4, domain.MapID, 0, 0)
	b.at(clock(19, 2, 5))
	want(t, "not by the side door", b.mapOf(4), domain.HomeMapID)
	other := map[string]interface{}{}
	b.h.AddTo(other, domain.HomeMapID, 0)
	want(t, "other maps", len(other), 0)
	b.at(clock(19, 16, 0))
	b.drop(1)
	b.drop(2)
	b.at(clock(19, 17, 0))
	b.at(clock(19, 19, 55))
	want(t, "still in", b.entry(1).In, true)
	b.connect(1, domain.MapID, 1)
	b.at(clock(19, 19, 58))
	b.srv.GetSceneManager().RemoveFromScene(1, domain.MapID, 1)
	b.connect(1, domain.MapID, 0)
	b.at(clock(19, 19, 59))
	want(t, "guardians shown again", b.spies[1].count("onNpcOn"), 31)
	b.at(clock(19, 20, 0))
	want(t, "in time", b.entry(1).In, true)
	want(t, "too long", b.entry(2).In, false)
	b.drop(1)
	b.at(clock(19, 21, 0))
	b.at(clock(19, 23, 55))
	want(t, "counts anew", b.entry(1).In, true)
}

func TestLonelyBracketIsRefundedOnce(t *testing.T) {
	b := newBench(t)
	b.join(1, 2, 9)
	b.at(clock(19, 14, 59))
	want(t, "not yet", b.bracket(1).State, "open")
	b.noMail = errTest
	b.at(clock(19, 15, 0))
	want(t, "cancelled", b.bracket(1).State, "cancelled")
	want(t, "others play", b.bracket(0).State, "open")
	want(t, "home", b.mapOf(9), domain.HomeMapID)
	want(t, "told", b.spies[9].count("trận đấu bị hủy"), 1)
	want(t, "not marked", b.entry(9).Refunded, false)
	b.noMail = nil
	b.at(clock(19, 15, 5))
	b.at(clock(19, 15, 10))
	want(t, "refund", fmt.Sprint(b.mail), "[9:200000]")
}

func TestServerDownAtTheEndRefunds(t *testing.T) {
	b := newBench(t)
	b.join(1, 2)
	b.noMail = errTest
	b.at(clock(20, 10, 0))
	b.noMail = nil
	b.at(clock(20, 10, 5))
	want(t, "refunds", len(b.mail), 2)
	stale := b.entry(1)
	stale.Refunded = false
	_ = b.h.Hunt.Refund(b.ctx(1).Context, b.h.Hunt.Hunt(), stale)
	want(t, "a stale row pays nothing", len(b.mail), 2)
	want(t, "home", b.mapOf(1), domain.HomeMapID)
	want(t, "closed", b.spies[1].count("đã đóng cửa"), 1)
	want(t, "empty", len(b.list(0)), 0)
	b.TransportPlayer(1, domain.MapID, 0, 0)
	b.at(clock(23, 0, 0))
	want(t, "nobody stays", b.mapOf(1), domain.HomeMapID)
	b.at(saturday.AddDate(0, 0, 6))
	want(t, "once", len(b.mail), 2)
}

func TestGuardians(t *testing.T) {
	b := newBench(t)
	b.join(1, 2, 3, 4)
	b.at(clock(19, 14, 59))
	b.click(1, blueBeast)
	want(t, "too early", len(b.stages), 0)
	b.at(clock(19, 15, 0))
	want(t, "all stand", len(b.list(0)), 31)
	want(t, "names", fmt.Sprint(b.list(0)["930000000"].(map[string]interface{})["name"], b.list(0)["930000015"].(map[string]interface{})["name"]), "Do (cấp 40-59)Xanh (cấp 40-59)")
	b.click(1, redBeast)
	want(t, "own", b.spies[1].count("Thủ Hộ Thú của đội mình"), 1)
	b.click(1, 930000115)
	want(t, "bracket", b.spies[1].count("nhóm cấp khác"), 1)
	b.click(8, blueBeast)
	want(t, "outsider", b.spies[8].count("không còn ở đây"), 1)
	b.group(1, 3, 2)
	b.click(3, blueBeast)
	want(t, "leader only", b.spies[3].count("Chỉ nhóm trưởng"), 1)
	b.noFight = errTest
	b.click(1, blueBeast)
	b.noFight = nil
	b.click(1, blueBeast)
	want(t, "same side fights", fmt.Sprint(b.stages[0].roster, b.stages[0].enemies[0].Level, len(b.stages[0].enemies)), "[1 3] 50 1")
	b.join2(5)
	b.click(5, blueBeast)
	want(t, "one team", b.spies[5].count("Nhóm khác đang giao chiến"), 1)
	b.endStage(false, 1, 3)
	want(t, "no point", b.bracket(0).Score, [2]int{0, 0})
	want(t, "alive again", b.chars.Get(1).CurrentHP, 100)
	b.click(1, blueBeast)
	b.stages[1].boss.StageFloor -= 7
	b.endStage(true)
	want(t, "last week's guardian", b.bracket(0).Score, [2]int{0, 0})
	b.click(1, blueBeast)
	b.endStage(true)
	want(t, "point", b.bracket(0).Score, [2]int{1, 0})
	want(t, "tired", b.spies[1].count("upLongBuff"), 3)
	b.at(clock(19, 15, 5))
	want(t, "gone", len(b.list(0)), 30)
	b.click(1, blueBeast)
	want(t, "falls once", len(b.stages), 3)
	b.click(2, redBeast)
	b.now = clock(19, 29, 59)
	b.endStage(true)
	want(t, "blue point", b.bracket(0).Score, [2]int{1, 1})
	b.click(1, blueBeast+1)
	b.at(clock(19, 30, 0))
	want(t, "vanish", len(b.list(0)), 1)
	b.endStage(true)
	want(t, "late", b.bracket(0).Score, [2]int{1, 1})
	want(t, "late told", b.spies[1].count("Đã hết giờ săn"), 2)
	b.click(1, blueBeast+2)
	want(t, "over", len(b.stages), 5)
}

func (b *bench) join2(id int64) {
	keep := b.now
	b.now = clock(19, 14, 0)
	b.join(id)
	b.store.entries["2026-03-28"][id].Side = domain.Red
	b.now = keep
}

func TestStuckGuardianIsFreed(t *testing.T) {
	b := newBench(t)
	b.join(1, 2, 3)
	b.at(clock(19, 15, 0))
	b.click(1, blueBeast)
	b.at(clock(19, 16, 0))
	b.click(3, blueBeast)
	want(t, "still fought", len(b.stages), 1)
	delete(b.active, 1)
	b.conns[1].ClearBattle()
	b.at(b.now.Add(5 * time.Second))
	b.click(3, blueBeast)
	want(t, "free", len(b.stages), 2)
}
