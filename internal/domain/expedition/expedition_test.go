// The war map and calendar of Viễn Chinh Vô Ưu against the client's own tables.
package expedition

import (
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

func clientTable(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/client/predef/GamePredef.as")
	if os.IsNotExist(err) {
		t.Skip("the decompiled client is only on the development machine")
	}
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(raw), name+":Object = {")
	if !ok {
		t.Fatalf("%s not found", name)
	}
	body, _, _ := strings.Cut(rest, "};")
	return body
}

func number(t *testing.T, s string) int {
	t.Helper()
	n, err := strconv.ParseInt(strings.TrimSpace(s), 0, 32)
	if err != nil {
		t.Fatal(err)
	}
	return int(n)
}

func TestTheMapIsTheClientsMap(t *testing.T) {
	rows := regexp.MustCompile(`"(\d+)":\[([\d, ]+)\]`).FindAllStringSubmatch(clientTable(t, "CROSS_CONTENTION_MAP_LINK"), -1)
	if len(rows) != LastArea {
		t.Fatalf("%d linked areas", len(rows))
	}
	for _, row := range rows {
		var want []int
		for _, n := range strings.Split(row[2], ",") {
			want = append(want, number(t, n))
		}
		if area := number(t, row[1]); !slices.Equal(links[area], want) {
			t.Errorf("area %d: %v, client %v", area, links[area], want)
		}
	}
	kinds := regexp.MustCompile(`"(\d+)":(\d+)`).FindAllStringSubmatch(clientTable(t, "CROSS_CONTENTION_MAP_REC_INIT"), -1)
	if len(kinds) != LastArea {
		t.Fatalf("%d kinds of area", len(kinds))
	}
	areaOf := map[int]int{}
	for _, row := range kinds {
		area, kind := number(t, row[1]), number(t, row[2])
		areaOf[kind] = area
		if Kind(area) != kind {
			t.Errorf("area %d is kind %d, client %d", area, Kind(area), kind)
		}
	}
	forts := regexp.MustCompile(`"(\d+)":\{\s*"nid":(\w+),\s*"p":(\d+)`).FindAllStringSubmatch(clientTable(t, "CROSS_CONTENTION_REC_TEMP_DATA"), -1)
	if len(forts) != Kinds*Forts {
		t.Fatalf("%d forts", len(forts))
	}
	for i, row := range forts {
		area, fort := areaOf[i/Forts+1], number(t, row[1])
		if GuardNPC(area, fort) != number(t, row[2]) || Colour(area, fort) != number(t, row[3]) {
			t.Errorf("kind %d fort %d: guard %d colour %d, client %s %s", i/Forts+1, fort, GuardNPC(area, fort), Colour(area, fort), row[2], row[3])
		}
	}
	bosses := regexp.MustCompile(`"nid":(\d+)`).FindAllStringSubmatch(clientTable(t, "CROSS_CONTENTION_BOSS_DATA"), -1)
	for i, row := range bosses {
		if GuardNPC(i+1, BossFort) != number(t, row[1]) {
			t.Errorf("area %d: boss %d, client %s", i+1, GuardNPC(i+1, BossFort), row[1])
		}
	}
	if len(bosses) != LastArea {
		t.Fatalf("%d bosses", len(bosses))
	}
}

func TestTheEventRunsFromFridayNoonToSaturdayNight(t *testing.T) {
	at := func(day, hour, minute int) time.Time {
		return time.Date(2026, 3, day, hour, minute, 0, 0, gametime.ICT)
	}
	for _, c := range []struct {
		now  time.Time
		key  string
		open bool
	}{
		{at(6, 11, 59), "2026-02-27", false},
		{at(6, 12, 0), "2026-03-06", true},
		{at(7, 23, 58), "2026-03-06", true},
		{at(7, 23, 59), "2026-03-06", false},
		{at(8, 0, 0), "2026-03-06", false},
		{at(12, 23, 0), "2026-03-06", false},
	} {
		e := EventAt(c.now)
		if e.Key() != c.key || e.Open(c.now) != c.open {
			t.Errorf("%v: event %s open %v", c.now, e.Key(), e.Open(c.now))
		}
	}
	homes := map[int]bool{}
	for week := range 60 {
		home := EventAt(at(6, 12, 0).AddDate(0, 0, 7*week)).HomeArea()
		if home < FirstOuter || home > LastArea {
			t.Fatalf("home %d is not on the outer ring", home)
		}
		homes[home] = true
	}
	if len(homes) < 12 {
		t.Fatalf("only %d different homes in 60 weeks", len(homes))
	}
}

func TestOnlyHomeAndNeighboursOfOwnedAreasAreReachable(t *testing.T) {
	none := func(int) bool { return false }
	if !Reachable(20, 20, none) || Reachable(9, 20, none) || Reachable(21, 20, none) {
		t.Fatal("at the start only the home area is open")
	}
	own20 := func(a int) bool { return a == 20 }
	for area, want := range map[int]bool{20: true, 9: true, 19: true, 21: true, 4: false, 1: false, 39: false} {
		if Reachable(area, 30, own20) != want {
			t.Errorf("area %d reachable: %v", area, !want)
		}
	}
}
