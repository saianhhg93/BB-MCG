// Calendar, floors, keys and prize bags of Ảo Cảnh Tầm Bảo.
package mirage

import (
	"fmt"
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

func at(month time.Month, day, hour, minute, second int) time.Time {
	return time.Date(2027, month, day, hour, minute, second, 0, gametime.ICT)
}

func TestEverySecondSunday(t *testing.T) {
	for _, c := range []struct {
		now time.Time
		key string
	}{{at(1, 10, 14, 59, 59), "2026-12-27"}, {at(1, 10, 15, 0, 0), "2027-01-10"}, {at(1, 17, 16, 0, 0), "2027-01-10"}, {at(1, 24, 14, 0, 0), "2027-01-10"}, {at(1, 24, 15, 0, 0), "2027-01-24"}} {
		if got := Latest(c.now).Key(); got != c.key {
			t.Fatal(c.now, got, c.key)
		}
	}
	if got := Latest(at(1, 12, 0, 0, 0)).Next(); !got.Equal(at(1, 24, 0, 0, 0)) {
		t.Fatal(got)
	}
	if first := Latest(time.Date(2015, 6, 28, 15, 0, 0, 0, gametime.ICT)).Key(); first != "2015-06-28" {
		t.Fatal(first)
	}
}

func TestHours(t *testing.T) {
	e := Latest(at(1, 10, 16, 0, 0))
	phase := func(h, m, s int) string {
		now := at(1, 10, h, m, s)
		wave, chests := e.Wave(now)
		return fmt.Sprint(e.Entering(now), e.Climbing(now), e.Open(now), e.Closed(now), wave, chests)
	}
	for _, c := range []struct {
		h, m, s int
		want    string
	}{{14, 59, 59, "false false false false 0 false"}, {15, 0, 0, "true false true false 0 false"}, {15, 29, 59, "true false true false 0 false"},
		{15, 30, 0, "false true true false 0 false"}, {15, 35, 0, "false true true false 0 true"}, {15, 45, 0, "false true true false 1 true"},
		{16, 59, 59, "false true true false 8 true"}, {17, 0, 0, "false false false true 0 false"}} {
		if got := phase(c.h, c.m, c.s); got != c.want {
			t.Fatal(c, got)
		}
	}
}

func TestPlacesKeysAndBags(t *testing.T) {
	if got := fmt.Sprint(MapOf(1), MapOf(20), FloorOf(537), FloorOf(538), FloorOf(557), FloorOf(558), IsRoom(534), IsRoom(535), IsRoom(537), IsRoom(538)); got != "538 557 0 1 20 0 false true true false" {
		t.Fatal(got)
	}
	if Sealed(534) || !Sealed(535) || !Sealed(557) || Sealed(558) {
		t.Fatal("sealed maps")
	}
	keys := ""
	for _, key := range []int{BronzeKey, SilverKey, GoldKey, JumpCharm} {
		for chest := Bronze; chest <= Mystery; chest++ {
			if Opens(key, chest) {
				keys += fmt.Sprint(chest)
			}
		}
		keys += "."
	}
	if keys != "0.01.0123.." {
		t.Fatal(keys)
	}
	if got := fmt.Sprint(PrizeBag(0), PrizeBag(1), PrizeBag(3), PrizeBag(4), PrizeBag(10), PrizeBag(11)); got != "0 4612 4614 4615 4615 4616" {
		t.Fatal(got)
	}
}
