// Unit tests for dynamic system shop configuration formatting.
package shop

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type stubShopGameDataRepo struct {
	tables map[string][]json.RawMessage
}

func (s *stubShopGameDataRepo) GetByTableAndID(ctx context.Context, tableName string, recordID int) (json.RawMessage, error) {
	return nil, errors.New("not found")
}

func (s *stubShopGameDataRepo) GetAllByTable(ctx context.Context, tableName string) ([]json.RawMessage, error) {
	return s.tables[tableName], nil
}

func (s *stubShopGameDataRepo) Upsert(ctx context.Context, tableName string, recordID int, data json.RawMessage) error {
	return nil
}

func (s *stubShopGameDataRepo) UpsertBatch(ctx context.Context, tableName string, records []gamedata.Record) error {
	return nil
}

func (s *stubShopGameDataRepo) DeleteByTableAndID(ctx context.Context, tableName string, recordID int) error {
	return nil
}

func (s *stubShopGameDataRepo) DeleteAllByTable(ctx context.Context, tableName string) error {
	return nil
}

func (s *stubShopGameDataRepo) CountByTable(ctx context.Context, tableName string) (int, error) {
	return len(s.tables[tableName]), nil
}

func (s *stubShopGameDataRepo) GetTableNames(ctx context.Context) ([]string, error) {
	return []string{"TBL_SHOP_SLOT"}, nil
}

func mustLoadShopSlotManager(t *testing.T, slots []string) *gamedata.Manager {
	t.Helper()
	raw := make([]json.RawMessage, 0, len(slots))
	for _, s := range slots {
		raw = append(raw, json.RawMessage(s))
	}
	mgr := gamedata.NewManager(&stubShopGameDataRepo{
		tables: map[string][]json.RawMessage{
			"TBL_SHOP_SLOT": raw,
		},
	}, zap.NewNop())
	if err := mgr.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	return mgr
}

func TestBuildSystemShopConfigEntries_EmptyWithoutTestSlots(t *testing.T) {
	mgr := mustLoadShopSlotManager(t, []string{
		`{"id":100,"sid":36,"item_id":1001,"type":29,"gold":10,"money":0,"point":0,"gt":0,"sale":0,"amount":-1,"quality":0,"r":1,"position":1,"st":0}`,
	})

	entries := buildSystemShopConfigEntries(mgr)
	if len(entries) != 0 {
		t.Fatalf("len(entries) = %d, want 0 when no test slots exist", len(entries))
	}
}

func TestBuildSystemShopConfigEntries_FormatsHiddenActiveAndTestSlots(t *testing.T) {
	mgr := mustLoadShopSlotManager(t, []string{
		`{"id":100,"sid":36,"item_id":1001,"type":29,"gold":10,"money":0,"point":0,"gt":0,"sale":0,"amount":-1,"quality":0,"r":1,"position":1,"st":5}`,
		`{"id":101,"sid":67,"item_id":3624,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":2,"st":0}`,
		`{"id":2000001,"sid":36,"item_id":50301,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":15,"r":1,"position":101,"st":0}`,
	})

	entries := buildSystemShopConfigEntries(mgr)
	if len(entries) != 3 {
		t.Fatalf("len(entries) = %d, want 3", len(entries))
	}

	if entries[0] != "0;obj.id=100;obj.sid=36;obj.st=5;" {
		t.Fatalf("entries[0] = %q", entries[0])
	}

	for _, want := range []string{
		"obj.id=2000001;",
		"obj.sid=36;",
		"obj.itemId=50301;",
		"obj.type=29;",
		"obj.gold=1;",
		"obj.gt=1;",
		"obj.amount=-1;",
		"obj.st=0;",
		"obj.shopType=1;",
	} {
		if !strings.Contains(entries[1], want) {
			t.Fatalf("entries[1] = %q missing %q", entries[1], want)
		}
	}

	for _, want := range []string{"obj.id=101;", "obj.sid=67;", "obj.gold=1;", "obj.gt=1;", "obj.st=0;"} {
		if !strings.Contains(entries[2], want) {
			t.Fatalf("entries[2] = %q missing %q", entries[2], want)
		}
	}
}
