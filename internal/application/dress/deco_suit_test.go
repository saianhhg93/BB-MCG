package dress

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type decoTestRepo struct {
	tables map[string][]json.RawMessage
}

func (r *decoTestRepo) GetByTableAndID(ctx context.Context, tableName string, recordID int) (json.RawMessage, error) {
	return nil, errors.New("not found")
}

func (r *decoTestRepo) GetAllByTable(ctx context.Context, tableName string) ([]json.RawMessage, error) {
	return r.tables[tableName], nil
}

func (r *decoTestRepo) Upsert(ctx context.Context, tableName string, recordID int, data json.RawMessage) error {
	return nil
}

func (r *decoTestRepo) UpsertBatch(ctx context.Context, tableName string, records []gamedata.Record) error {
	return nil
}

func (r *decoTestRepo) DeleteByTableAndID(ctx context.Context, tableName string, recordID int) error {
	return nil
}

func (r *decoTestRepo) DeleteAllByTable(ctx context.Context, tableName string) error {
	return nil
}

func (r *decoTestRepo) CountByTable(ctx context.Context, tableName string) (int, error) {
	return len(r.tables[tableName]), nil
}

func (r *decoTestRepo) GetTableNames(ctx context.Context) ([]string, error) {
	names := make([]string, 0, len(r.tables))
	for k := range r.tables {
		names = append(names, k)
	}
	return names, nil
}

func TestGetDecoSuitPropReturnsArraySlices(t *testing.T) {
	logger := zap.NewNop()
	mgr := gamedata.NewManager(&decoTestRepo{
		tables: map[string][]json.RawMessage{
			"TBL_DECO_SHOW": {
				json.RawMessage(`{"id":1,"suit_id":1,"name":"Bộ 1","prop_type1":1,"prop_num1":100}`),
				json.RawMessage(`{"id":2,"suit_id":2,"name":"Bộ 2","prop_type1":2,"prop_num1":50}`),
			},
		},
	}, logger)
	if err := mgr.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	svc := NewService(nil, mgr, logger)
	res := svc.GetDecoSuitProp(1, 2, 1)
	if res == nil {
		t.Fatalf("expected non-nil DecoSuitPropResult")
	}
	if len(res.SuitProp) != 1 {
		t.Fatalf("expected SuitProp slice len=1, got %v", res.SuitProp)
	}
	linkArr, ok := res.LinkProp.([]interface{})
	if !ok || len(linkArr) != 1 {
		t.Fatalf("expected LinkProp to be []interface{} slice of len 1, got %T (%v)", res.LinkProp, res.LinkProp)
	}
}
