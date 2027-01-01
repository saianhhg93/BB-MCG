// FIX_115 Track B R5 verification tests for buff handler stat refresh and expired buff cleanup callbacks.
package buff

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	appitem "mcgame-server/internal/application/item"
	domainbuff "mcgame-server/internal/domain/buff"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type buffWire struct {
	mu    sync.Mutex
	calls []struct {
		method string
		args   []interface{}
	}
}

func (w *buffWire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls = append(w.calls, struct {
		method string
		args   []interface{}
	}{method: method, args: args})
	return nil
}
func (w *buffWire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *buffWire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *buffWire) WriteError(context.Context, int64, error) error        { return nil }
func (w *buffWire) Kind() string                                          { return "rtmp" }
func (w *buffWire) Close() error                                          { return nil }

func setupBuffStatTest(t *testing.T) (*Handler, *appbuff.Service, *rtmp.RPCContext, *buffWire) {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	row, _ := json.Marshal(map[string]interface{}{"id": 2435, "name": "Test Buff", "buff": 1, "kind": 3, "prop1": 4, "prop_num1": 25})
	if err := mgr.GetCache().LoadTable(models.TableBuff, []json.RawMessage{row}); err != nil {
		t.Fatal(err)
	}
	repo := &p5BuffRepo{nextID: 1, items: map[int64]*domainbuff.Buff{
		1: {ID: 1, CharacterID: 5, BuffID: 2435, BuffType: domainbuff.TypePermanent},
	}}
	svc := appbuff.NewService(repo, mgr, zap.NewNop())
	charRepo := memrepo.NewCharacters(&domainchar.Character{ID: 5, Name: "hero", Level: 20, Strength: 10})
	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	itemSvc.AddCharacterBonusProvider(svc)

	h := NewHandler(svc, charRepo, itemSvc, zap.NewNop())
	wire := &buffWire{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(wire)
	conn.SetCharacter("5")
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "5", Connection: conn}
	return h, svc, ctx, wire
}

func assertBuffUPPAndInitViewMatch(t *testing.T, wire *buffWire) {
	t.Helper()
	var upp, vp map[string]interface{}
	wire.mu.Lock()
	for _, c := range wire.calls {
		if c.method == "onUPP" && len(c.args) > 0 {
			if m, ok := c.args[0].(map[string]interface{}); ok {
				if p, ok := m["property"].(map[string]interface{}); ok {
					upp = p
				}
			}
		}
		if c.method == "onInitViewProp" && len(c.args) > 0 {
			if m, ok := c.args[0].(map[string]interface{}); ok {
				vp = m
			}
		}
	}
	wire.mu.Unlock()
	if upp == nil || vp == nil {
		t.Fatalf("missing callbacks: onUPP=%v onInitViewProp=%v", upp != nil, vp != nil)
	}
	if upp["finalAttack"] != vp["finalAttack"] {
		t.Fatalf("finalAttack mismatch: onUPP=%v onInitViewProp=%v", upp["finalAttack"], vp["finalAttack"])
	}
}

func TestFIX115B_DelBuffClient_EmitsUPPAndInitViewProp(t *testing.T) {
	h, _, ctx, wire := setupBuffStatTest(t)
	if _, err := h.DelBuffClient(ctx, []interface{}{float64(1)}); err != nil {
		t.Fatal(err)
	}
	assertBuffUPPAndInitViewMatch(t, wire)
}

func TestFIX115B_CoverLongBuff_EmitsUPPAndInitViewProp(t *testing.T) {
	h, svc, ctx, wire := setupBuffStatTest(t)
	svc.OfferCover(5, appbuff.AddRequest{BuffID: 2435, BuffType: domainbuff.TypeTimed, Duration: 30 * time.Minute}, nil)
	_, err := h.CoverLongBuff(ctx, []interface{}{map[string]interface{}{"0": map[string]interface{}{"bid": float64(2435)}}})
	if err != nil {
		t.Fatal(err)
	}
	assertBuffUPPAndInitViewMatch(t, wire)
}

func TestR5_DelBuffClient_AlreadyPurgedByListActive_EmitsDelBuffAndStatRefresh(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	row, _ := json.Marshal(map[string]interface{}{"id": 2435, "name": "Expired Buff", "buff": 1, "kind": 3, "prop1": 4, "prop_num1": 50})
	if err := mgr.GetCache().LoadTable(models.TableBuff, []json.RawMessage{row}); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Minute)
	repo := &p5BuffRepo{nextID: 1, items: map[int64]*domainbuff.Buff{
		1: {ID: 1, CharacterID: 5, BuffID: 2435, BuffType: domainbuff.TypeTimed, ExpiresAt: &past},
	}}
	svc := appbuff.NewService(repo, mgr, zap.NewNop())
	charRepo := memrepo.NewCharacters(&domainchar.Character{ID: 5, Name: "hero", Level: 20, Strength: 10})
	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	itemSvc.AddCharacterBonusProvider(svc)
	h := NewHandler(svc, charRepo, itemSvc, zap.NewNop())

	if _, err := svc.ListActive(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
	if _, exists := repo.items[1]; exists {
		t.Fatal("expected ListActive to purge expired buff")
	}

	wire := &buffWire{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(wire)
	conn.SetCharacter("5")
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "5", Connection: conn}
	if _, err := h.DelBuffClient(ctx, []interface{}{float64(1)}); err != nil {
		t.Fatal(err)
	}
	hasDelBuff := false
	wire.mu.Lock()
	for _, c := range wire.calls {
		if c.method == "delBuff" {
			hasDelBuff = true
		}
	}
	wire.mu.Unlock()
	if !hasDelBuff {
		t.Fatal("expected delBuff callback")
	}
	assertBuffUPPAndInitViewMatch(t, wire)
}

func TestR5_DelBuffClient_ExpiredNonRemovableBuff_EmitsDelBuffAndStatRefresh(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	row, _ := json.Marshal(map[string]interface{}{"id": 2436, "name": "Expired Fixed Buff", "buff": 0, "kind": 3, "prop1": 4, "prop_num1": 50})
	if err := mgr.GetCache().LoadTable(models.TableBuff, []json.RawMessage{row}); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Minute)
	repo := &p5BuffRepo{nextID: 1, items: map[int64]*domainbuff.Buff{
		1: {ID: 1, CharacterID: 5, BuffID: 2436, BuffType: domainbuff.TypeTimed, ExpiresAt: &past},
	}}
	svc := appbuff.NewService(repo, mgr, zap.NewNop())
	charRepo := memrepo.NewCharacters(&domainchar.Character{ID: 5, Name: "hero", Level: 20, Strength: 10})
	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	itemSvc.AddCharacterBonusProvider(svc)
	h := NewHandler(svc, charRepo, itemSvc, zap.NewNop())

	wire := &buffWire{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(wire)
	conn.SetCharacter("5")
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "5", Connection: conn}
	if _, err := h.DelBuffClient(ctx, []interface{}{float64(1)}); err != nil {
		t.Fatal(err)
	}
	hasDelBuff := false
	wire.mu.Lock()
	for _, c := range wire.calls {
		if c.method == "delBuff" {
			hasDelBuff = true
		}
	}
	wire.mu.Unlock()
	if !hasDelBuff {
		t.Fatal("expected delBuff callback for expired buff=0")
	}
	assertBuffUPPAndInitViewMatch(t, wire)
}

func TestR5_DelBuffClient_ActiveNonRemovableBuff_StillRejected(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	row, _ := json.Marshal(map[string]interface{}{"id": 2436, "name": "Active Fixed Buff", "buff": 0, "kind": 3, "prop1": 4, "prop_num1": 50})
	if err := mgr.GetCache().LoadTable(models.TableBuff, []json.RawMessage{row}); err != nil {
		t.Fatal(err)
	}
	future := time.Now().Add(time.Hour)
	repo := &p5BuffRepo{nextID: 1, items: map[int64]*domainbuff.Buff{
		1: {ID: 1, CharacterID: 5, BuffID: 2436, BuffType: domainbuff.TypeTimed, ExpiresAt: &future},
	}}
	svc := appbuff.NewService(repo, mgr, zap.NewNop())
	charRepo := memrepo.NewCharacters(&domainchar.Character{ID: 5, Name: "hero", Level: 20, Strength: 10})
	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	itemSvc.AddCharacterBonusProvider(svc)
	h := NewHandler(svc, charRepo, itemSvc, zap.NewNop())

	wire := &buffWire{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(wire)
	conn.SetCharacter("5")
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "5", Connection: conn}
	if _, err := h.DelBuffClient(ctx, []interface{}{float64(1)}); err != nil {
		t.Fatal(err)
	}
	if _, exists := repo.items[1]; !exists {
		t.Fatal("active non-removable buff must not be deleted")
	}
	wire.mu.Lock()
	defer wire.mu.Unlock()
	if len(wire.calls) != 0 {
		t.Fatalf("expected no callbacks on rejected active buff=0, got %+v", wire.calls)
	}
}
