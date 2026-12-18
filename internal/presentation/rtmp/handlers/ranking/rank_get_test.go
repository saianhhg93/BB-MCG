// Unit tests for FIX_22 player ranking RPC handlers (rankGet / getRankList).
package ranking

import (
	"context"
	"testing"

	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type stubRankingStore struct {
	rows []postgres.CharacterRankRow
}

func (s *stubRankingStore) ListCharacterRankings(_ context.Context, category string, limit int) ([]postgres.CharacterRankRow, error) {
	return s.rows, nil
}

func TestRankGet_ReturnsPersistedRowsAndValidatesCategory(t *testing.T) {
	h := NewHandler(zap.NewNop())
	h.SetRankingStore(&stubRankingStore{
		rows: []postgres.CharacterRankRow{
			{Rank: 1, CharacterID: 10, Name: "Hero", GuildName: "Dragon", Score: 99999},
		},
	})

	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "10", ConnID: 1}
	res, err := h.RankGet(ctx, []interface{}{"exp"})
	if err != nil {
		t.Fatalf("RankGet failed: %v", err)
	}
	m := res.(map[string]interface{})
	rows := m["data"].([]map[string]interface{})
	if len(rows) != 1 || rows[0]["name"] != "Hero" || rows[0]["value"] != int64(99999) {
		t.Fatalf("unexpected RankGet payload: %#v", m)
	}

	if _, err := h.RankGet(ctx, []interface{}{"invalid_cat"}); err == nil {
		t.Fatalf("expected invalid category error")
	}

	listRes, err := h.GetRankList(ctx, []interface{}{"money"})
	if err != nil {
		t.Fatalf("GetRankList failed: %v", err)
	}
	list := listRes.([]map[string]interface{})
	if len(list) != 1 || list[0]["rank"] != 1 {
		t.Fatalf("unexpected GetRankList output: %#v", list)
	}
}
