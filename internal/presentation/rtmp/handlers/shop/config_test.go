// Unit tests for dynamic system shop configuration formatting.
package shop

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"

	"mcgame-server/internal/clientdata"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type captureShopTransport struct {
	mu        sync.Mutex
	kind      string
	callbacks []string
}

func (t *captureShopTransport) WriteCommand(_ context.Context, method string, _ []interface{}) error {
	t.mu.Lock()
	t.callbacks = append(t.callbacks, method)
	t.mu.Unlock()
	return nil
}

func (t *captureShopTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *captureShopTransport) WriteResult(_ context.Context, _ int64, _ interface{}) error {
	return nil
}

func (t *captureShopTransport) WriteError(_ context.Context, _ int64, _ error) error {
	return nil
}

func (t *captureShopTransport) Kind() string {
	return t.kind
}

func (t *captureShopTransport) Close() error {
	return nil
}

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
	return slices.Collect(maps.Keys(s.tables)), nil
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

func feedWith(known ...clientdata.ShopSlot) *flashFeed {
	slots := map[int64]clientdata.ShopSlot{}
	for _, slot := range known {
		slots[slot.ID] = slot
	}
	return &flashFeed{known: func() map[int64]clientdata.ShopSlot { return slots }, sent: map[int64]int64{}}
}

func TestRemovedSlotIsHidden(t *testing.T) {
	kept := clientdata.ShopSlot{ID: 100, Sid: 36, Type: 29, ItemID: 1001, Gold: 10, Amount: -1, R: 1}
	mgr := mustLoadShopSlotManager(t, []string{
		`{"id":100,"sid":36,"item_id":1001,"type":29,"gold":10,"money":0,"point":0,"gt":0,"sale":0,"amount":-1,"quality":0,"r":1,"position":1,"st":0}`,
	})
	entries := feedWith(kept, clientdata.ShopSlot{ID: 7, Sid: 36}, clientdata.ShopSlot{ID: 8, Sid: 36, St: 5}).entries(mgr, false)
	if len(entries) != 1 || entries[0] != "0;obj.id=7;obj.sid=36;obj.st=5;" {
		t.Fatalf("entries = %v", entries)
	}
}

func TestBuildSystemShopConfigEntries_EmptyWithoutTestSlots(t *testing.T) {
	mgr := mustLoadShopSlotManager(t, []string{
		`{"id":100,"sid":36,"item_id":1001,"type":29,"gold":10,"money":0,"point":0,"gt":0,"sale":0,"amount":-1,"quality":0,"r":1,"position":1,"st":0}`,
	})

	entries := feedWith(clientdata.ShopSlot{ID: 100, Sid: 36, Type: 29, ItemID: 1001, Gold: 10, Amount: -1, R: 1}).entries(mgr, false)
	if len(entries) != 0 {
		t.Fatalf("len(entries) = %d, want 0 when the client already has every slot right", len(entries))
	}
}

func TestBuildSystemShopConfigEntries_FormatsHiddenActiveAndTestSlots(t *testing.T) {
	mgr := mustLoadShopSlotManager(t, []string{
		`{"id":100,"sid":36,"item_id":1001,"type":29,"gold":10,"money":0,"point":0,"gt":0,"sale":0,"amount":-1,"quality":0,"r":1,"position":1,"st":5}`,
		`{"id":101,"sid":67,"item_id":3624,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":2,"st":0}`,
		`{"id":2000001,"sid":36,"item_id":50301,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":15,"r":1,"position":101,"st":0}`,
	})

	entries := feedWith().entries(mgr, false)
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

func TestGetShopConfig_PushesOnShopTablesForWebSocketOnly(t *testing.T) {
	mgr := mustLoadShopSlotManager(t, []string{
		`{"id":2000001,"sid":36,"item_id":50301,"type":29,"gold":1,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":15,"r":1,"position":101,"st":1}`,
	})
	h := NewHandler(zap.NewNop(), nil)
	h.SetGameDataManager(mgr)

	wsTr := &captureShopTransport{kind: "ws"}
	wsConn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	wsConn.SetTransport(wsTr)
	wsConn.SetProtocol("ws")
	if _, err := h.GetShopConfig(&rtmp.RPCContext{Connection: wsConn, Context: context.Background()}, nil); err != nil {
		t.Fatalf("GetShopConfig WS failed: %v", err)
	}
	if len(wsTr.callbacks) < 2 || wsTr.callbacks[0] != "onShopTables" || wsTr.callbacks[1] != "onGetShopConfig" {
		t.Fatalf("WS callbacks = %v, want [onShopTables onGetShopConfig...]", wsTr.callbacks)
	}

	rtmpTr := &captureShopTransport{kind: "rtmp"}
	rtmpConn := rtmp.NewConnection(2, nil, nil, zap.NewNop())
	rtmpConn.SetTransport(rtmpTr)
	rtmpConn.SetProtocol("rtmp")
	if _, err := h.GetShopConfig(&rtmp.RPCContext{Connection: rtmpConn, Context: context.Background()}, nil); err != nil {
		t.Fatalf("GetShopConfig RTMP failed: %v", err)
	}
	for _, m := range rtmpTr.callbacks {
		if m == "onShopTables" {
			t.Fatalf("Flash RTMP connection must not receive onShopTables, got %v", rtmpTr.callbacks)
		}
	}
}
