// A whole evening of the war: sign-up, draw, the way in, who may stay, how it is decided, and what each side takes home.
package guildwar

import (
	"fmt"
	"testing"
	"time"

	appguildwar "mcgame-server/internal/application/guildwar"
	domain "mcgame-server/internal/domain/guildwar"
)

func TestFix96_SignUpAndDraw(t *testing.T) {
	b := newBench(t)
	if !b.h.Click(b.ctx(11), 11, domain.RegistrarNPC) || b.h.Click(b.ctx(11), 11, 212) || b.h.Script(b.ctx(11), 11, "other") {
		t.Fatal("clicks")
	}
	for answer, text := range map[string]string{"not_leader": "Chỉ bang chủ", "already": "đã báo danh", "level": "cấp 2", "funds": "20.000.000", "closed": "hết hạn"} {
		b.store.answer = answer
		b.do(12, registerYes)
		want(t, answer, b.spies[12].count(text), 1)
	}
	b.store.answer = "ok"
	b.do(12, pairsFunc)
	want(t, "nobody yet", b.spies[12].count("chưa có bang nào"), 1)
	b.do(11, registerYes)
	want(t, "limits", b.store.regMax, [3]int64{2, 20_000_000, 3_000_000})
	want(t, "members told", b.spies[13].count("Bang chủ đã báo danh"), 1)
	b.do(21, registerYes)
	b.do(31, registerYes)
	b.do(12, pairsFunc)
	want(t, "signed up", b.spies[12].count("Bang đã báo danh"), 1)
	b.now = clock(-49, 0)
	b.do(11, registerYes)
	want(t, "too early", b.spies[11].count("Chỉ có thể báo danh"), 1)
	b.at(clock(0, 0).Add(-time.Second))
	want(t, "not drawn", b.store.drawMax, -1)
	b.at(clock(0, 0))
	want(t, "draw limit", b.store.drawMax, 16)
	want(t, "told once", b.spies[13].count("đối thủ tuần này"), 1)
	b.at(clock(0, 2))
	b.do(12, pairsFunc)
	want(t, "pair shown", b.spies[12].count("G đấu với G (kênh BB 1)"), 1)
	b.do(11, registerYes)
	want(t, "too late", b.spies[11].count("Chỉ có thể báo danh"), 2)
}

func TestFix96_ADrawMissedUntilTheFightRefundsEverybody(t *testing.T) {
	b := newBench(t)
	b.do(11, registerYes)
	b.do(21, registerYes)
	b.at(clock(20, 0))
	want(t, "limit", b.store.drawMax, 0)
	want(t, "matches", len(b.store.matches[warKey]), 0)
	b.do(12, pairsFunc)
	want(t, "refund told", b.spies[12].count("hoàn lại"), 1)
}

func TestFix96_TheWayIn(t *testing.T) {
	b := newBench(t)
	b.paired()
	b.at(clock(19, 44))
	b.do(11, enterFunc)
	want(t, "early", b.mapOf(11), domain.HomeMapID)
	b.at(clock(19, 45))
	b.at(clock(19, 46))
	b.do(31, enterFunc)
	want(t, "no match", b.spies[31].count("không có trận"), 1)
	b.store.guildOf[32] = 0
	b.do(32, enterFunc)
	want(t, "no guild", b.spies[32].count("chưa gia nhập"), 1)
	b.conns[12].SetChannelID(1)
	b.do(12, enterFunc)
	want(t, "wrong channel", b.spies[12].count("kênh BB 1"), 2)
	b.conns[13].SetSceneInfo(61, 13)
	b.do(13, enterFunc)
	want(t, "wrong map", b.mapOf(13), 61)
	b.do(11, enterFunc)
	b.do(21, enterFunc)
	b.do(22, enterFunc)
	want(t, "base A", b.place[11], appguildwar.Bases[0])
	want(t, "base B", b.place[21], appguildwar.Bases[1])
	b.do(22, leaveYes)
	want(t, "left", b.row(22).State, "left")
	b.do(22, enterFunc)
	want(t, "back before 20:00", b.row(22).State, "in")
	b.at(clock(20, 0))
	want(t, "announced once", b.spies[31].count("đã mở"), 1)
	b.do(23, enterFunc)
	want(t, "late", b.mapOf(23), domain.HomeMapID)
}

func TestFix96_WhoMayStay(t *testing.T) {
	b := newBench(t)
	b.war(11, 12, 13, 21, 22, 23)
	b.TransportPlayer(31, domain.MapID, 0, 0)
	b.do(22, leaveFunc)
	want(t, "asked first", b.mapOf(22), domain.MapID)
	b.do(22, leaveYes)
	b.TransportPlayer(23, 61, 0, 0)
	b.drop(12)
	b.drop(13)
	b.at(clock(20, 1))
	want(t, "stranger", b.mapOf(31), domain.HomeMapID)
	want(t, "walked out", b.row(22).State, "left")
	want(t, "home", b.mapOf(22), domain.HomeMapID)
	want(t, "teleported", b.row(23).State, "left")
	b.connect(12, domain.MapID, 1)
	b.at(clock(20, 2))
	b.at(clock(20, 3))
	want(t, "grace", b.row(12).State+b.row(13).State, "inin")
	b.drop(12)
	b.connect(12, domain.MapID, 0)
	b.at(clock(20, 3).Add(50 * time.Second))
	b.at(clock(20, 4))
	want(t, "back in time", b.row(12).State, "in")
	want(t, "gone", b.row(13).State, "out")
	b.connect(13, domain.MapID, 0)
	b.at(clock(20, 5))
	want(t, "too late", b.mapOf(13), domain.HomeMapID)
	b.drop(12)
	b.at(clock(20, 6))
	b.connect(12, domain.MapID, 1)
	b.at(clock(20, 7))
	want(t, "wrong channel is no return", b.row(12).State, "in")
	b.at(clock(20, 9))
	want(t, "wrong channel for three minutes", b.row(12).State, "out")
}

func TestFix96_HowAWarIsDecided(t *testing.T) {
	for name, c := range map[string]struct {
		in     []int64
		points map[int64]int
		roll   int
		out    []int64
		when   time.Time
		winner int64
		state  string
	}{
		"walkover":          {in: []int64{21}, when: clock(20, 0), winner: 2, state: "won"},
		"nobody came":       {when: clock(20, 0), state: "cancelled"},
		"last one out":      {in: []int64{11, 21, 22}, out: []int64{21, 22}, when: clock(20, 10), winner: 1, state: "won"},
		"not yet":           {in: []int64{11, 12, 21}, when: clock(20, 54), state: "open"},
		"heads":             {in: []int64{11, 21, 22}, points: map[int64]int{21: 5, 22: 5}, when: clock(20, 55), winner: 2, state: "won"},
		"heads of A":        {in: []int64{11, 12, 21}, points: map[int64]int{11: 5, 12: 5}, when: clock(20, 55), winner: 1, state: "won"},
		"points":            {in: []int64{11, 21}, points: map[int64]int{11: 95}, when: clock(20, 55), winner: 2, state: "won"},
		"luck":              {in: []int64{11, 21}, roll: 1, when: clock(20, 55), winner: 2, state: "won"},
		"luck of A":         {in: []int64{11, 21}, when: clock(20, 55), winner: 1, state: "won"},
		"server was asleep": {in: []int64{11, 21, 22}, when: clock(33, 0), winner: 2, state: "won"},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			b.war()
			if len(c.in) > 0 {
				b = newBench(t)
				b.paired()
				b.at(clock(19, 50))
				for _, id := range c.in {
					b.do(id, enterFunc)
				}
			}
			b.roll = func(int) int { return c.roll }
			for id, p := range c.points {
				b.store.fighters[warKey][id].Points = p
			}
			for _, id := range c.out {
				b.do(id, leaveYes)
			}
			b.at(c.when)
			m := b.store.matches[warKey][0]
			want(t, "state", m.State, c.state)
			want(t, "winner", m.Winner, c.winner)
			b.at(c.when.Add(time.Second))
			want(t, "settled once", len(b.store.settled), map[bool]int{true: 0, false: 1}[c.state == "open"])
			if name == "server was asleep" {
				want(t, "length", b.store.secs, 3600)
			}
		})
	}
}

func TestFix96_ChestsAndConsolation(t *testing.T) {
	b := newBench(t)
	b.war(11, 12, 13, 21, 22)
	chest := appguildwar.Chests()[0].ID
	list := map[string]interface{}{}
	b.h.AddTo(list, domain.MapID, 0)
	b.h.Click(b.ctx(11), 11, chest)
	want(t, "no chest while fighting", len(list)+b.row(11).Chests, 0)
	b.do(12, claimFunc)
	want(t, "nothing to claim yet", b.spies[12].count("không có phần thưởng"), 1)
	b.store.fighters[warKey][13].State = "out"
	b.do(21, leaveYes)
	b.do(22, leaveYes)
	b.store.fighters[warKey][22].State = "in"
	b.TransportPlayer(22, domain.MapID, 0, 0)
	b.store.fighters[warKey][11].Points = 40
	b.at(clock(20, 54))
	want(t, "open", b.store.matches[warKey][0].State, "open")
	b.at(clock(20, 55))
	want(t, "winner", b.store.matches[warKey][0].Winner, 1)
	b.h.AddTo(list, domain.MapID, 1)
	b.h.AddTo(list, 9, 0)
	want(t, "other places", len(list), 0)
	b.h.AddTo(list, domain.MapID, 0)
	want(t, "chests", len(list), 10)
	want(t, "chests shown", b.spies[11].count("onNpcOn"), 10)
	b.h.Click(b.ctx(22), 22, chest)
	want(t, "loser's chest", b.row(22).Chests, 0)
	b.at(clock(20, 56))
	want(t, "loser out", b.mapOf(22), domain.HomeMapID)
	want(t, "winner stays", b.mapOf(11), domain.MapID)

	b.roll = func(n int) int { return n - 1 }
	for i := 0; i < 3; i++ {
		b.h.Click(b.ctx(11), 11, chest+i)
	}
	want(t, "two chests", b.row(11).Chests, 2)
	want(t, "stones", b.items.Total(5), 50)
	want(t, "rare", b.items.Total(4658), 2)
	want(t, "rare told", b.spies[31].count("may mắn nhận được 1 V4658"), 2)
	want(t, "contribution", b.chars.Get(11).GuildContrib, 400)
	b.store.fail = errDown
	b.h.Click(b.ctx(12), 12, chest)
	b.store.fail = nil
	b.chars.FailNext(1)
	b.h.Click(b.ctx(12), 12, chest)
	want(t, "failed chest comes back", b.row(12).Chests, 0)
	want(t, "nothing kept", b.items.Total(5)-50, 0)

	b.TransportPlayer(12, domain.HomeMapID, 0, 0)
	b.h.Click(b.ctx(12), 12, chest)
	want(t, "chest from afar", b.row(12).Chests, 0)
	b.TransportPlayer(12, domain.MapID, 0, 0)
	b.now = clock(21, 0)
	b.h.Click(b.ctx(12), 12, chest)
	want(t, "chest after 21:00", b.row(12).Chests, 0)
	b.now = clock(20, 57)
	b.do(11, claimFunc)
	want(t, "winner has no consolation", b.row(11).Claimed, false)
	b.do(21, claimFunc)
	want(t, "walked out", b.row(21).Claimed, false)
	b.chars.FailNext(1)
	b.do(22, claimFunc)
	want(t, "claim comes back", b.row(22).Claimed, false)
	b.do(22, claimFunc, claimFunc)
	b.do(13, claimFunc)
	want(t, "loser paid once", b.chars.Get(22).GuildContrib, 100)
	want(t, "fallen winner paid", b.chars.Get(13).GuildContrib, 100)
	b.at(clock(21, 0))
	want(t, "closed", b.mapOf(11), domain.HomeMapID)
	list = map[string]interface{}{}
	b.h.AddTo(list, domain.MapID, 0)
	want(t, "chests gone", len(list), 0)
	b.TransportPlayer(12, domain.MapID, 0, 0)
	b.at(clock(21, 1))
	want(t, "stays closed", b.mapOf(12), domain.HomeMapID)
}

func TestFix96_ConsolationWaitsThreeDays(t *testing.T) {
	b := newBench(t)
	b.war(11, 21, 22)
	b.at(clock(20, 55))
	b.now = clock(93, 0).Add(-time.Second)
	b.do(11, claimFunc)
	want(t, "in time", b.row(11).Claimed, true)
	b = newBench(t)
	b.war(11, 21, 22)
	b.at(clock(20, 55))
	b.now = clock(93, 0)
	b.do(11, claimFunc)
	want(t, "late", b.row(11).Claimed, false)
}

func TestFix96_TitlesOfTheMonth(t *testing.T) {
	b := newBench(t)
	b.now = clock(20, 59)
	b.store.champion = 1
	b.do(11, titleFunc)
	want(t, "before the close", len(b.store.titles), 0)
	b.now = clock(21, 0)
	b.noTitle = errDown
	b.do(11, titleFunc)
	want(t, "claim comes back", len(b.store.titles), 0)
	b.noTitle = nil
	b.do(11, titleFunc, titleFunc)
	b.do(12, titleFunc)
	b.do(21, titleFunc)
	want(t, "titles", fmt.Sprint(b.store.timed), "map[11:203 12:202]")
	want(t, "length", b.store.until, clock(21, 0).AddDate(0, 0, 30))
	want(t, "members since", b.store.before, clock(20, 0))
	want(t, "stranger", b.spies[21].count("Chỉ thành viên"), 1)
	b.store.champion = 0
	b.do(13, titleFunc)
	want(t, "no champion", b.spies[13].count("Chỉ thành viên"), 1)
}

func TestFix96_AFullBagKeepsTheChest(t *testing.T) {
	b := newBench(t)
	b.war(11)
	b.items.FillBag(11, 9999, 400)
	b.h.Click(b.ctx(11), 11, appguildwar.Chests()[3].ID)
	want(t, "told", b.spies[11].count("Túi đồ đã đầy"), 1)
	want(t, "chest", b.row(11).Chests, 0)
	want(t, "unpaid", b.chars.Get(11).GuildContrib, 0)
}
