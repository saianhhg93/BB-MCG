// The rankings, the packs behind them and the envoy with the shop.
package magicparty

import (
	"fmt"
	"testing"
	"time"
)

func TestRankings(t *testing.T) {
	b := newBench(t)
	b.won(today, 2, 30)
	b.won(today, 3, 40)
	b.won(today, 1, 20)
	b.won(today, 1, 20)
	b.won("2026-03-30", 2, 45)
	b.won("2026-03-29", 4, 50)
	board := func(method string, kind interface{}) string {
		b.spies[1].last = map[string]interface{}{}
		b.ask(1, method, kind)
		d, _ := b.spies[1].last["onUpdateAnniRank"].(map[string]interface{})
		if d == nil {
			return ""
		}
		out := fmt.Sprint(d["type"], ":")
		for _, r := range d["rank"].([]map[string]interface{}) {
			out += fmt.Sprint(r["rank"], r["name"], "=", r["score"], " ")
		}
		return out
	}
	want(t, "today", board("updateAnniversaryRank", 1.0), "1:1P3=40 2P1=40 3P2=30 ")
	want(t, "ten rows", b.store.limit, 10)
	want(t, "week", board("updateAnniversaryRank", 2.0), "4:1P2=75 2P3=40 3P1=40 ")
	for i, method := range []string{"updateAnniPerRank", "updateAnniversaryCrossRank"} {
		want(t, method, board(method, 1.0), fmt.Sprint(2+i, ":"))
		want(t, method, board(method, 2.0), fmt.Sprint(5+i, ":"))
		want(t, method, board(method, 3.0), "")
	}
	want(t, "unknown tab", board("updateAnniversaryRank", 3.0)+board("updateAnniversaryRank", 0.0), "")
	b.store.fail["board"] = errTest
	want(t, "not read", board("updateAnniversaryRank", 1.0), "")
}

func TestPacks(t *testing.T) {
	b := newBench(t)
	for id := int64(1); id <= 12; id++ {
		points := 100 - int(id)
		if id == 9 {
			points = 59
		}
		b.won("2026-03-31", id, points)
	}
	for id, pack := range map[int64]string{1: "5739x1/true ", 2: "5740x1/true ", 3: "5741x1/true ", 4: "5742x1/true ", 5: "5742x1/true ", 6: "5743x1/true ", 11: "5743x1/true ", 9: "", 12: ""} {
		b.ask(id, "getAnniversaryAward", 1.0)
		want(t, fmt.Sprint("pack of ", id), b.bag(id), pack)
	}
	b.ask(1, "getAnniversaryAward", 1.0)
	b.said("Bạn đã nhận phần thưởng này rồi.")
	want(t, "once", b.bag(1), "5739x1/true ")
	b.ask(2, "getAnniversaryAwardFinal", 1.0)
	want(t, "week not yet", b.bag(2), "5740x1/true ")
	b.now = b.now.Add(24 * time.Hour)
	b.ask(3, "getAnniversaryAward", 1.0)
	want(t, "too late", b.bag(3), "5741x1/true ")
}

func TestWeekPack(t *testing.T) {
	b := newBench(t)
	for day := 23; day <= 28; day++ {
		b.won(fmt.Sprint("2026-03-", day), 1, 50)
		b.won(fmt.Sprint("2026-03-", day), 2, 49)
	}
	b.ask(1, "getAnniversaryAwardFinal", 2.0)
	b.said("Xếp hạng liên server chưa mở")
	want(t, "nothing for the other tabs", b.bag(1), "")
	b.ask(1, "getAnniversaryAwardFinal", 1.0)
	b.ask(2, "getAnniversaryAwardFinal", 1.0)
	want(t, "first", b.bag(1), "5754x1/true ")
	want(t, "294 points", b.bag(2), "")
	b.ask(1, "getAnniversaryAwardFinal")
	want(t, "no argument", b.bag(1), "5754x1/true ")
}

func TestPackNotLost(t *testing.T) {
	b := newBench(t)
	b.won("2026-03-31", 1, 50)
	b.won("2026-03-31", 1, 50)
	take := func() { b.ask(1, "getAnniversaryAward", 1.0) }
	for _, step := range []string{"board", "claim"} {
		b.store.fail[step] = errTest
		take()
		delete(b.store.fail, step)
		want(t, step, b.bag(1), "")
	}
	b.items.FailNext(1)
	take()
	want(t, "bag not written", b.bag(1), "")
	take()
	want(t, "taken after all", b.bag(1), "5739x1/true ")
	b.fillBag(2)
	b.won("2026-03-31", 2, 50)
	b.won("2026-03-31", 2, 40)
	b.ask(2, "getAnniversaryAward", 1.0)
	want(t, "bag full", b.spies[2].count("Túi đồ đã đầy"), 1)
	want(t, "not claimed", b.store.claims["day2026-03-31/2"], false)
}

func TestEnvoy(t *testing.T) {
	b := newBench(t)
	list := map[string]interface{}{}
	b.h.AddTo(list, 10, 1)
	want(t, "elsewhere", len(list), 0)
	b.h.AddTo(list, 9, 1)
	want(t, "envoy", fmt.Sprint(list["1944"]), "map[name:Sứ Giả Sinh Nhật nid:1944 resCode:2060090000001 type:1 x:3060 y:1200]")
	list["1944"] = "the one of the map"
	b.h.AddTo(list, 9, 1)
	want(t, "not twice", fmt.Sprint(list["1944"]), "the one of the map")
}
