// Regression tests for FIX_29 FlopPass real ranking lookup and myRank calculation.
package floppass

import (
	"context"
	"testing"

	"go.uber.org/zap"
)

type stubFlopRankLister struct {
	rows []FlopPassRankEntry
}

func (s *stubFlopRankLister) ListFlopPassRanks(context.Context, string, int) ([]FlopPassRankEntry, error) {
	return s.rows, nil
}

func TestFlopPass_GetRankingsFIX29(t *testing.T) {
	svc := NewService(nil, nil, nil, nil, zap.NewNop())
	svc.SetRankLister(&stubFlopRankLister{
		rows: []FlopPassRankEntry{
			{Rank: 1, CharacterID: 100, CharName: "First", ClearCount: 9},
			{Rank: 2, CharacterID: 200, CharName: "Second", ClearCount: 6},
		},
	})
	ranks, myRank := svc.GetRankings(context.Background(), 200)
	if len(ranks) != 2 || myRank != 2 {
		t.Fatalf("expected 2 ranks with myRank=2, got len=%d myRank=%d", len(ranks), myRank)
	}
	if ranks[0]["name"] != "First" || ranks[1]["clearCount"] != 6 {
		t.Fatalf("unexpected rank entries: %#v", ranks)
	}
}
