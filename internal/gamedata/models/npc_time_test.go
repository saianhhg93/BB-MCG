// Unit tests for FIX_21.4 NPC and Feast schedule date-range parsing and hour windows.
package models

import (
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

func TestNpcTime_CheckEventDateRangeAndFeast(t *testing.T) {
	npcWithHours := &NpcTemplate{ID: 1859, At: "new|2025/6/1/12/0/0-2025/6/3/23/59/0|12-20"}
	insideHour := time.Date(2025, 6, 2, 15, 0, 0, 0, gametime.ICT)
	if !npcWithHours.IsActiveAt(insideHour) {
		t.Fatalf("expected NPC 1859 active at 15:00 ICT inside 12-20 window")
	}
	outsideHour := time.Date(2025, 6, 2, 21, 0, 0, 0, gametime.ICT)
	if npcWithHours.IsActiveAt(outsideHour) {
		t.Fatalf("expected NPC 1859 inactive at 21:00 ICT outside 12-20 window")
	}

	expiredAnniversary := &NpcTemplate{ID: 2287, At: "new|2014/9/27/0/0/0-2014/10/3/23/59/0|anniversaryActive"}
	now2026 := time.Date(2026, 12, 18, 12, 0, 0, 0, gametime.ICT)
	if expiredAnniversary.IsActiveAt(now2026) {
		t.Fatalf("expected expired 2014 anniversary NPC to fail closed in 2026")
	}

	malformed := &NpcTemplate{ID: 9999, At: "new|bad-date|12-20"}
	if malformed.IsActiveAt(now2026) {
		t.Fatalf("expected malformed new| schedule to fail closed")
	}

	feastExpired := &FeastTemplate{ID: 1, At: "new|2014/9/27/0/0/0-2014/10/3/23/59/0|anniversaryActive"}
	if IsFeastActiveAt(feastExpired, now2026) {
		t.Fatalf("expected expired FeastTemplate inactive in 2026")
	}
	feastAlways := &FeastTemplate{ID: 2, At: ""}
	if !IsFeastActiveAt(feastAlways, now2026) {
		t.Fatalf("expected empty At FeastTemplate active")
	}
	if IsFeastActiveAt(nil, now2026) {
		t.Fatalf("expected nil FeastTemplate inactive")
	}
}
