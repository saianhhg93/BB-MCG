// Unit tests for Manager.ReloadAll atomic cache swap behavior.
package gamedata

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"go.uber.org/zap"

	"mcgame-server/internal/gamedata/models"
)

type stubReloadRepo struct {
	tables      []string
	data        map[string][]json.RawMessage
	tableErr    error
	getTableErr map[string]error
}

func (s *stubReloadRepo) GetByTableAndID(_ context.Context, _ string, _ int) (json.RawMessage, error) {
	return nil, nil
}

func (s *stubReloadRepo) GetAllByTable(_ context.Context, tableName string) ([]json.RawMessage, error) {
	if s.getTableErr != nil {
		if err, ok := s.getTableErr[tableName]; ok {
			return nil, err
		}
	}
	return s.data[tableName], nil
}

func (s *stubReloadRepo) Upsert(_ context.Context, _ string, _ int, _ json.RawMessage) error {
	return nil
}

func (s *stubReloadRepo) UpsertBatch(_ context.Context, _ string, _ []Record) error {
	return nil
}

func (s *stubReloadRepo) DeleteByTableAndID(_ context.Context, _ string, _ int) error {
	return nil
}

func (s *stubReloadRepo) DeleteAllByTable(_ context.Context, _ string) error {
	return nil
}

func (s *stubReloadRepo) CountByTable(_ context.Context, tableName string) (int, error) {
	return len(s.data[tableName]), nil
}

func (s *stubReloadRepo) GetTableNames(_ context.Context) ([]string, error) {
	if s.tableErr != nil {
		return nil, s.tableErr
	}
	return s.tables, nil
}

func TestManagerReloadAll_ReplacesRemovedAndPreventsSliceDuplication(t *testing.T) {
	repo := &stubReloadRepo{
		tables: []string{models.TableItemTemplate, models.TableCreatureLoot},
		data: map[string][]json.RawMessage{
			models.TableItemTemplate: {
				json.RawMessage(`{"id":1,"name":"Old Potion"}`),
				json.RawMessage(`{"id":2,"name":"Removed Item"}`),
			},
			models.TableCreatureLoot: {
				json.RawMessage(`{"id":10,"cid":50,"item_id":1}`),
			},
		},
	}

	mgr := NewManager(repo, zap.NewNop())
	tables, records, err := mgr.ReloadAll(context.Background())
	if err != nil {
		t.Fatalf("initial ReloadAll failed: %v", err)
	}
	if tables != 2 || records != 3 {
		t.Fatalf("got (%d, %d), want (2, 3)", tables, records)
	}
	if got := mgr.GetItem(1); got == nil || got.Name != "Old Potion" {
		t.Fatalf("item 1 = %+v, want Old Potion", got)
	}
	if got := mgr.GetItem(2); got == nil {
		t.Fatalf("expected item 2 before removal")
	}
	if loot := mgr.GetCreatureLootByCreatureID(50); len(loot) != 1 {
		t.Fatalf("creature loot len = %d, want 1", len(loot))
	}

	repo.data[models.TableItemTemplate] = []json.RawMessage{
		json.RawMessage(`{"id":1,"name":"New Potion"}`),
	}
	tables, records, err = mgr.ReloadAll(context.Background())
	if err != nil {
		t.Fatalf("second ReloadAll failed: %v", err)
	}
	if tables != 2 || records != 2 {
		t.Fatalf("got (%d, %d), want (2, 2)", tables, records)
	}
	if got := mgr.GetItem(1); got == nil || got.Name != "New Potion" {
		t.Fatalf("item 1 = %+v, want New Potion", got)
	}
	if got := mgr.GetItem(2); got != nil {
		t.Fatalf("item 2 should have been removed after reload, got %+v", got)
	}
	if loot := mgr.GetCreatureLootByCreatureID(50); len(loot) != 1 {
		t.Fatalf("creature loot len = %d after reload, want 1 (no slice duplication)", len(loot))
	}
}

func TestManagerReloadAll_PreservesCacheOnTableNamesError(t *testing.T) {
	repo := &stubReloadRepo{
		tables: []string{models.TableItemTemplate},
		data: map[string][]json.RawMessage{
			models.TableItemTemplate: {
				json.RawMessage(`{"id":100,"name":"Safe Item"}`),
			},
		},
	}
	mgr := NewManager(repo, zap.NewNop())
	if err := mgr.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}

	repo.tableErr = errors.New("db unavailable")
	if _, _, err := mgr.ReloadAll(context.Background()); err == nil {
		t.Fatalf("expected error on ReloadAll when GetTableNames fails")
	}
	if got := mgr.GetItem(100); got == nil || got.Name != "Safe Item" {
		t.Fatalf("existing cache should be preserved on error, got %+v", got)
	}
}
