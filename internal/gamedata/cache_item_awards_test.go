package gamedata

import (
	"encoding/json"
	"fmt"
	"testing"

	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func loadAwardRows(t *testing.T, c *Cache, rows ...string) {
	t.Helper()
	raw := make([]json.RawMessage, len(rows))
	for i, row := range rows {
		raw[i] = json.RawMessage(row)
	}
	if err := c.LoadTable(models.TableItemAward, raw); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
}

func awardIDs(rows []*models.ItemAwardTemplate) string {
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return fmt.Sprint(ids)
}

func TestGetItemAwardsByItemID_IsOrderedAndFollowsUpdates(t *testing.T) {
	cache := NewManager(nil, zap.NewNop()).GetCache()
	loadAwardRows(t, cache,
		`{"id":9,"item_id":1,"award_id":90}`, `{"id":3,"item_id":1,"award_id":30}`,
		`{"id":5,"item_id":2,"award_id":50}`, `{"id":7,"item_id":1,"award_id":70}`)
	if got := awardIDs(cache.GetItemAwardsByItemID(1)); got != "[3 7 9]" {
		t.Fatalf("box 1 rows = %s, want [3 7 9]", got)
	}

	loadAwardRows(t, cache, `{"id":7,"item_id":2,"award_id":71}`)
	if got := awardIDs(cache.GetItemAwardsByItemID(1)); got != "[3 9]" {
		t.Fatalf("box 1 rows after move = %s, want [3 9]", got)
	}
	if got := awardIDs(cache.GetItemAwardsByItemID(2)); got != "[5 7]" {
		t.Fatalf("box 2 rows after move = %s, want [5 7]", got)
	}
	if got := len(cache.GetItemAwardsByItemID(404)); got != 0 {
		t.Fatalf("unknown box returned %d rows", got)
	}
}
