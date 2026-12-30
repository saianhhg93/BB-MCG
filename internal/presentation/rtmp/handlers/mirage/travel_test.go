// Entering, travelling, falling, reaching the top, being sent home, and the prizes after the event.
package mirage

import (
	"context"
	"fmt"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/mirage"
)

func TestWaitingRooms(t *testing.T) {
	b := newBench(t)
	b.now = clock(14, 59, 59)
	b.do(1, "enter_waiting_room_1")
	want(t, "too early", b.spies[1].count("Chỉ có thể vào phòng chờ từ 15:00"), 1)
	b.at(clock(15, 0, 0))
	want(t, "called", b.spies[1].count("Phòng chờ Ảo Cảnh Tầm Bảo đã mở"), 1)
	b.do(1, "enter_waiting_room_3")
	want(t, "room 3", b.mapOf(1), 537)
	b.at(clock(15, 0, 5))
	b.at(clock(15, 0, 10))
	want(t, "called once", b.spies[2].count("Phòng chờ Ảo Cảnh Tầm Bảo đã mở"), 1)
	b.do(7, "enter_waiting_room_1")
	want(t, "level 49", b.spies[7].count("Cần đạt cấp 50"), 1)
	b.do(2, "enter_waiting_room_4", "enter_waiting_room_x", "enter_waiting_room_0")
	want(t, "no such room", b.mapOf(2), domain.HomeMapID)
	b.conns[2].SetChannelID(1)
	b.do(2, "enter_waiting_room_1")
	want(t, "wrong channel", b.spies[2].count("chỉ mở ở kênh BB 3"), 1)
	b.conns[2].SetChannelID(2)
	b.active[2] = true
	b.do(2, "enter_waiting_room_1")
	want(t, "busy", b.spies[2].count(noteBusy), 1)
	delete(b.active, 2)
	b.store.fail = errTest
	b.do(2, "enter_waiting_room_1")
	want(t, "storage down", b.mapOf(2), domain.HomeMapID)
	b.store.fail = nil
	b.do(1, "enter_waiting_room_1")
	want(t, "only from the city", b.mapOf(1), 537)
	b.click(1, 2068)
	want(t, "room menu", b.spies[1].count("mirage_start"), 1)
	b.do(1, startFunc)
	want(t, "not yet", b.spies[1].count(noteNotYet), 1)
	want(t, "still waiting", b.mapOf(1), 537)
	b.do(1, leaveFunc)
	want(t, "asks first", b.mapOf(1), 537)
	b.do(1, leaveYes)
	want(t, "left", fmt.Sprint(b.mapOf(1), b.in(1)), "9 false")
	b.do(1, "enter_waiting_room_1")
	want(t, "back", fmt.Sprint(b.mapOf(1), b.in(1)), "535 true")
	b.now = clock(15, 30, 0)
	b.do(2, "enter_waiting_room_1")
	want(t, "too late", b.mapOf(2), domain.HomeMapID)
	b.do(1, startFunc)
	want(t, "first floor", b.mapOf(1), 538)
	b.do(1, startFunc)
	want(t, "only from the room", b.mapOf(1), 538)
}

func TestTeamsClimbTogether(t *testing.T) {
	b := newBench(t)
	b.group(1, 2, 3, 4)
	b.now = clock(15, 10, 0)
	for _, id := range []int64{1, 2, 3} {
		b.do(id, "enter_waiting_room_1")
	}
	b.do(4, "enter_waiting_room_2")
	b.at(clock(15, 30, 0))
	b.do(2, startFunc)
	want(t, "leader goes first", b.spies[2].count(noteLeader), 1)
	b.groups[1].Members[2].AFK = true
	b.do(1, startFunc)
	want(t, "same room, not afk", fmt.Sprint(b.mapOf(1), b.mapOf(2), b.mapOf(3), b.mapOf(4)), "538 538 535 536")
	b.do(3, startFunc)
	want(t, "afk goes alone", b.mapOf(3), 538)
	b.do(4, startFunc)
	want(t, "leader elsewhere", b.mapOf(4), 538)
	b.do(1, upFunc)
	want(t, "no fight yet", b.spies[1].count(noteEarly+": P1, P2, P4."), 1)
	b.win(1, 1, domain.ImpNPC)
	want(t, "roster", fmt.Sprint(b.stages[0].roster, b.stages[0].mapID), "[1 2 4] 538")
	b.do(1, upFunc)
	want(t, "up", fmt.Sprint(b.mapOf(1), b.mapOf(2), b.mapOf(3), b.mapOf(4)), "539 539 538 539")
	b.do(1, upFunc)
	want(t, "one fight per floor", b.mapOf(1), 539)
	b.win(1, 2, domain.ImpNPC)
	b.rolls = []int{9}
	b.do(1, upFunc)
	want(t, "dropped", fmt.Sprint(b.mapOf(1), b.mapOf(2)), "538 538")
	want(t, "fell", fmt.Sprint(b.store.row(sunday, 1).Fell, b.store.row(sunday, 3).Fell), "true false")
	b.do(1, upFunc)
	want(t, "must win again", b.mapOf(1), 538)
	b.win(1, 1, domain.ImpNPC)
	b.rolls = []int{0}
	b.do(1, upFunc)
	want(t, "never below the first", b.mapOf(1), 539)
	b.win(1, 2, domain.ImpNPC)
	b.rolls = []int{10}
	b.do(1, upFunc)
	want(t, "ten percent", b.mapOf(1), 540)
	b.do(1, startFunc)
	want(t, "start is for the rooms", b.mapOf(1), 540)
	b.do(1, downFunc)
	want(t, "down is free", b.mapOf(1), 539)
	b.do(1, upFunc)
	want(t, "a new win after coming back", b.mapOf(1), 539)
	b.do(1, downFunc, downFunc)
	want(t, "lowest", fmt.Sprint(b.mapOf(1), b.spies[1].count("tầng thấp nhất")), "538 1")
	b.do(3, downFunc)
	want(t, "afk beside the leader", b.spies[3].count("tầng thấp nhất"), 1)
	b.store.row(sunday, 4).In = false
	b.win(1, 1, domain.ImpNPC)
	want(t, "only entrants fight", fmt.Sprint(b.stages[len(b.stages)-1].roster), "[1 2]")
	b.store.row(sunday, 4).In = true
	b.TransportPlayer(2, 541, 0, 0)
	b.TransportPlayer(4, 541, 0, 0)
	b.do(2, downFunc)
	want(t, "members do not lead", fmt.Sprint(b.mapOf(2), b.mapOf(4)), "540 541")
}

func TestReachingTheTop(t *testing.T) {
	b := newBench(t)
	b.group(2, 3)
	b.onFloor(19, 1, 2, 3, 4)
	b.store.row(sunday, 3).Fell = true
	b.win(2, 19, domain.EliteNPC)
	b.ach = nil
	b.do(2, upFunc)
	want(t, "achievements", fmt.Sprint(b.ach), "[2:6196+1 2:6195+1 2:6201+1 3:6196+1]")
	want(t, "announced", b.spies[5].count("P2 là người thứ 1 lên tới tầng 20")+b.spies[5].count("P3 là người thứ 2"), 2)
	want(t, "told", b.spies[3].count("Bạn là người thứ 2"), 1)
	b.win(2, 20, domain.EliteNPC)
	b.do(2, upFunc)
	want(t, "no higher", b.mapOf(2), 557)
	b.click(2, domain.TopEnvoy)
	b.do(2, downFunc)
	want(t, "down from the top", b.mapOf(3), 556)
	b.win(2, 19, domain.EliteNPC)
	b.ach = nil
	b.do(2, upFunc)
	want(t, "counted once", fmt.Sprint(b.ach, len(b.store.done[sunday])), "[] 2")
	b.win(1, 19, domain.EliteNPC)
	b.store.fail = errTest
	b.do(1, upFunc)
	want(t, "storage down", b.mapOf(1), 556)
	b.store.fail = nil
	b.do(1, upFunc)
	want(t, "third", fmt.Sprint(b.h.Ranking(context.Background())[2]), fmt.Sprint(map[string]interface{}{"rank": 3, "id": int64(1), "name": "P1", "time": float64(b.now.UnixMilli())}))
	b.do(2, prizeFunc)
	want(t, "prize only in the city", b.spies[2].count("Hãy đến gặp Sứ Giả Ảo Cảnh"), 1)
	b.do(2, leaveYes)
	b.do(2, prizeFunc)
	want(t, "prize after the end", b.spies[2].count("chỉ nhận được sau khi sự kiện kết thúc"), 1)
	b.at(clock(17, 0, 0))
	want(t, "sent home", fmt.Sprint(b.mapOf(1), b.mapOf(3), b.mapOf(4)), "9 9 9")
	b.do(4, prizeFunc)
	want(t, "no prize", b.spies[4].count("chưa lên tới tầng 20"), 1)
	b.items.FillBag(3, 9999, 400)
	b.do(3, prizeFunc)
	want(t, "full bag", b.spies[3].count("Túi đồ đã đầy"), 1)
	b.store.noClaim = errTest
	b.do(2, prizeFunc)
	want(t, "not saved", b.items.Total(4612), 0)
	b.store.noClaim = nil
	b.do(2, prizeFunc, prizeFunc)
	b.do(1, prizeFunc)
	want(t, "bags", fmt.Sprint(b.items.Total(4612), b.items.Total(4613), b.items.Total(4614)), "1 0 1")
	want(t, "once", b.spies[2].count("đã nhận phần thưởng này rồi"), 1)
	b.now = clock(15, 0, 0).AddDate(0, 0, 14)
	b.do(3, prizeFunc)
	want(t, "until the next event", b.items.Total(4613), 0)
}

func TestSweep(t *testing.T) {
	b := newBench(t)
	b.onFloor(3, 1, 2, 3, 4)
	b.TransportPlayer(6, 540, 0, 0)
	b.edit(1, func(c *domainchar.Character) { c.CurrentHP = 0 })
	b.at(clock(15, 41, 0))
	want(t, "stranger", b.mapOf(6), domain.HomeMapID)
	want(t, "revived", b.chars.Get(1).CurrentHP, 100)
	b.TransportPlayer(2, 5, 0, 0)
	b.drop(3)
	b.at(clock(15, 42, 0))
	want(t, "walked out", b.in(2), false)
	want(t, "offline stays", b.in(3), true)
	b.connect(3, 540, 2)
	b.at(clock(16, 30, 0))
	want(t, "came back", fmt.Sprint(b.mapOf(3), b.in(3)), "540 true")
	b.srv.GetSceneManager().RemoveFromScene(2, 540, 3)
	b.connect(3, 540, 1)
	b.at(clock(16, 31, 0))
	want(t, "changed channel", fmt.Sprint(b.mapOf(3), b.in(3), b.spies[3].count("đổi kênh")), "9 false 1")
	b.active[4] = true
	b.at(clock(17, 0, 0))
	want(t, "fight goes on", fmt.Sprint(b.mapOf(1), b.mapOf(4)), "9 540")
	delete(b.active, 4)
	b.at(clock(17, 0, 5))
	want(t, "then home", b.mapOf(4), domain.HomeMapID)
	b.at(clock(17, 0, 10))
	want(t, "at rest", len(b.h.shown), 0)
	b.do(1, "enter_waiting_room_1")
	want(t, "next time", b.spies[1].count("24/01/2027"), 1)
}

func TestMenusAndUnknownCalls(t *testing.T) {
	b := newBench(t)
	b.click(1, domain.CityEnvoy)
	want(t, "city", b.spies[1].count("receive_room_ranking_reward"), 1)
	b.do(1, guideFunc, closeFunc, upFunc, startFunc, downFunc)
	want(t, "guide", b.spies[1].count("a[1. 15:00-15:30"), 1)
	want(t, "outsider", b.spies[1].count(noteOutside), 3)
	for _, id := range []int{2067, 5, 930000000, 940300000} {
		if b.h.Click(b.ctx(1), 1, id) {
			t.Fatal("clicked ", id)
		}
	}
	if b.h.Script(b.ctx(1), 1, "something") {
		t.Fatal("unknown function")
	}
	b.onFloor(2, 1)
	b.click(1, 940202000)
	b.click(1, 940202001)
	want(t, "envoys", b.spies[1].count(upFunc)+10*b.spies[1].count(downFunc), 11)
}
