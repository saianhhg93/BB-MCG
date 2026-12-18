// Regression tests for FIX_28 getGuildWarRank H5 array format and Postgres repository integration.
package activity

import (
	"context"
	"testing"

	domainguild "mcgame-server/internal/domain/guild"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type stubGuildWarRankRepo struct {
	entries []*domainguild.WarRankEntry
	err     error
}

func (s *stubGuildWarRankRepo) ListRanks(_ context.Context, _ int) ([]*domainguild.WarRankEntry, error) {
	return s.entries, s.err
}

func (s *stubGuildWarRankRepo) RecordResult(_ context.Context, _ int64, _ string, _ int, _ string, _ int64, _ bool) error {
	return nil
}

func TestGetGuildWarRank_ReturnsArrayForH5AndEmptyWhenNoData(t *testing.T) {
	h := NewHandler(nil, zap.NewNop())
	ctx := &rtmp.RPCContext{
		ConnID:      1,
		CharacterID: "101",
		Connection:  &rtmp.Connection{},
	}

	emptyResp, err := h.GetGuildWarRank(ctx, nil)
	if err != nil {
		t.Fatalf("GetGuildWarRank() error = %v", err)
	}
	emptySlice, ok := emptyResp.([]map[string]interface{})
	if !ok || len(emptySlice) != 0 {
		t.Fatalf("expected empty []map[string]interface{}, got %T (%#v)", emptyResp, emptyResp)
	}

	h.SetGuildWarRankRepository(&stubGuildWarRankRepo{
		entries: []*domainguild.WarRankEntry{
			{GuildID: 7, GuildName: "Phoenix", Level: 5, LeaderName: "Arthur", TotalTime: 1800, WinNum: 4},
		},
	})
	resp, err := h.GetGuildWarRank(ctx, nil)
	if err != nil {
		t.Fatalf("GetGuildWarRank() with repo error = %v", err)
	}
	rows, ok := resp.([]map[string]interface{})
	if !ok || len(rows) != 1 {
		t.Fatalf("expected 1-element []map[string]interface{}, got %T (%#v)", resp, resp)
	}
	if rows[0]["gid"] != int64(7) || rows[0]["guildName"] != "Phoenix" || rows[0]["ln"] != "Arthur" || rows[0]["winNum"] != 4 {
		t.Fatalf("unexpected row payload: %#v", rows[0])
	}
}
