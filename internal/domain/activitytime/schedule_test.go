// The schedule: defaults, moved starts, refused values, texts, and the same list in the dashboard.
package activitytime

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

func at(hour, minute int) time.Time {
	return time.Date(2026, 12, 31, hour, minute, 0, 0, gametime.ICT)
}

func apply(t *testing.T, raw string) {
	t.Helper()
	Apply([]byte(raw))
	t.Cleanup(func() { Apply(nil) })
}

func TestMovedStartOpensAtTheNewHour(t *testing.T) {
	if !Open(WorldBoss, at(20, 0)) || Open(WorldBoss, at(20, 30)) {
		t.Fatal("original hours are wrong")
	}
	apply(t, `{"world_boss":{"start":"09:15"},"double_exp":{"enabled":false}}`)
	if Open(WorldBoss, at(20, 0)) || !Open(WorldBoss, at(9, 15)) || !Open(WorldBoss, at(9, 44)) || Open(WorldBoss, at(9, 45)) {
		t.Fatal("moved hours are wrong")
	}
	if Open(DoubleExp, at(19, 0)) || Enabled(DoubleExp) || !Enabled(WorldBoss) {
		t.Fatal("switch is wrong")
	}
}

func TestUnusableValuesKeepTheOriginalTime(t *testing.T) {
	apply(t, `{"achilles":{"start":"23:00","day":9},"dxd":{"start":"00:05"},"fishing":{"day":2},"asura":5,"nothing":{"start":"10:00"}}`)
	for _, key := range []string{Achilles, DXD, Fishing, Asura} {
		if Shift(key) != 0 || planFor(key).day != table[key].Day || !Enabled(key) {
			t.Errorf("%s: %+v", key, planFor(key))
		}
	}
	Apply([]byte("not json"))
	if Shift(Achilles) != 0 {
		t.Error("broken setting moved an activity")
	}
}

func TestText(t *testing.T) {
	const war = "Từ 0:00 thứ tư đến 23:59 thứ năm. 19:45-20:00 thứ sáu vào sân."
	const arena = "Mở 19:00-22:00 thứ bảy, phí 10.000."
	if Text(GuildWar, war) != war {
		t.Fatal("original text changed")
	}
	apply(t, `{"guild_war":{"start":"08:30"},"achilles":{"start":"10:05","day":7}}`)
	if got := Text(GuildWar, war); got != "Từ 0:00 thứ tư đến 23:59 thứ năm. 08:30-08:45 thứ sáu vào sân." {
		t.Error(got)
	}
	if got := Text(Achilles, arena); got != "Mở 10:05-13:05 chủ nhật, phí 10.000." {
		t.Error(got)
	}
}

func TestDashboardHasTheSameList(t *testing.T) {
	raw, err := os.ReadFile("../../../dashboard/src/lib/activity-schedule.ts")
	if err != nil {
		t.Skip(err)
	}
	rows := regexp.MustCompile(`key: "(\w+)", name: "[^"]+", start: "(\d+):(\d+)", minutes: (\d+), day: (\d), canMoveDay: (\w+)`).FindAllStringSubmatch(string(raw), -1)
	if len(rows) != len(table) {
		t.Fatalf("dashboard lists %d activities, the server %d", len(rows), len(table))
	}
	for _, row := range rows {
		n := make([]int, 4)
		for i := range n {
			n[i], _ = strconv.Atoi(strings.TrimSpace(row[i+2]))
		}
		want := Spec{Start: time.Duration(n[0]*60+n[1]) * time.Minute, Span: time.Duration(n[2]) * time.Minute, Day: n[3], MovesDay: row[6] == "true"}
		if table[row[1]] != want {
			t.Errorf("%s: dashboard %+v, server %+v", row[1], want, table[row[1]])
		}
	}
}
