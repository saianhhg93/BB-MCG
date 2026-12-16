// Open-sourced by BaoLT

package rtmp

import (
	"testing"

	"mcgame-server/internal/infrastructure/config/store"
)

type stubConnTracker struct {
	counts map[int]int
}

func (s *stubConnTracker) GetChannelConnectionCount(channelID int) int {
	return s.counts[channelID]
}

func TestBuildLineListDTOs(t *testing.T) {
	tracker := &stubConnTracker{counts: map[int]int{0: 3, 1: 5, 2: 1}}

	zeroBased := []store.GatewayLine{
		{ID: 0, Name: "Channel 1", URL: "rtmp://127.0.0.1:1935/line/0", MaxClients: 1000, Status: "online"},
		{ID: 1, Name: "Channel 2", URL: "rtmp://127.0.0.1:1935/line/1", MaxClients: 1000, Status: "online", Guild: true},
		{ID: 2, Name: "Channel 3", URL: "rtmp://127.0.0.1:1935/line/2", MaxClients: 1000, Status: "online", Auction: true},
	}
	gotZero := buildLineListDTOs(zeroBased, tracker)
	if len(gotZero) != 3 {
		t.Fatalf("expected 3 lines, got %d", len(gotZero))
	}
	for i, wantID := range []int{0, 1, 2} {
		if gotZero[i]["id"] != wantID {
			t.Fatalf("zero-based line %d id = %v, want %d", i, gotZero[i]["id"], wantID)
		}
	}

	oneBased := []store.GatewayLine{
		{ID: 1, Name: "Channel 1", Status: "online"},
		{ID: 2, Name: "Channel 2", Status: "offline"},
	}
	gotOne := buildLineListDTOs(oneBased, tracker)
	if gotOne[0]["id"] != 0 || gotOne[1]["id"] != 1 {
		t.Fatalf("one-based conversion unexpected: %#v", gotOne)
	}
	if gotOne[1]["status"] != 20 {
		t.Fatalf("offline status = %v, want 20", gotOne[1]["status"])
	}
}
