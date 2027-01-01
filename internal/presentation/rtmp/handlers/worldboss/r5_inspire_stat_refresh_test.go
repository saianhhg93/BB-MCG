// FIX_115 Track B R5 test verifying worldboss inspire refreshes character stats on success.
package worldboss

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	appitem "mcgame-server/internal/application/item"
	appwb "mcgame-server/internal/application/worldboss"
	domainbuff "mcgame-server/internal/domain/buff"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type wbTestWire struct {
	mu    sync.Mutex
	calls []struct {
		method string
		args   []interface{}
	}
}

func (w *wbTestWire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.calls = append(w.calls, struct {
		method string
		args   []interface{}
	}{method: method, args: args})
	return nil
}
func (w *wbTestWire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}
func (w *wbTestWire) WriteResult(context.Context, int64, interface{}) error { return nil }
func (w *wbTestWire) WriteError(context.Context, int64, error) error        { return nil }
func (w *wbTestWire) Kind() string                                          { return "rtmp" }
func (w *wbTestWire) Close() error                                          { return nil }

type wbStubRepo struct {
	appwb.Repository
}

func (r *wbStubRepo) GetEventState(_ context.Context, _ string) (map[string]interface{}, error) {
	return map[string]interface{}{
		"active":   true,
		"bossHp":   float64(100000),
		"maxHp":    float64(100000),
		"strongLv": float64(0),
	}, nil
}

func (r *wbStubRepo) UpsertEventState(_ context.Context, _ string, _ map[string]interface{}) error {
	return nil
}

func (r *wbStubRepo) ListWorldBossRanks(_ context.Context, _ time.Time, _ int) ([]domaincombat.WorldBossProgress, error) {
	return nil, nil
}

func (r *wbStubRepo) UpsertWorldBossProgress(_ context.Context, _ time.Time, p domaincombat.WorldBossProgress) (*domaincombat.WorldBossProgress, error) {
	cp := p
	return &cp, nil
}

type wbStubBuffRepo struct {
	nextID int64
	items  map[int64]*domainbuff.Buff
}

func (r *wbStubBuffRepo) ListByCharacter(_ context.Context, cid int64) ([]*domainbuff.Buff, error) {
	var out []*domainbuff.Buff
	for _, b := range r.items {
		if b.CharacterID == cid {
			out = append(out, b)
		}
	}
	return out, nil
}
func (r *wbStubBuffRepo) GetByID(_ context.Context, id int64) (*domainbuff.Buff, error) {
	return r.items[id], nil
}
func (r *wbStubBuffRepo) Upsert(_ context.Context, b *domainbuff.Buff) (*domainbuff.Buff, error) {
	cp := *b
	if cp.ID == 0 {
		r.nextID++
		cp.ID = r.nextID
	}
	r.items[cp.ID] = &cp
	return &cp, nil
}
func (r *wbStubBuffRepo) Delete(_ context.Context, id int64) error {
	delete(r.items, id)
	return nil
}
func (r *wbStubBuffRepo) DeleteExpired(_ context.Context, cid int64, now time.Time) (int64, error) {
	var removed int64
	for id, b := range r.items {
		if b.CharacterID == cid && b.IsExpired(now) {
			delete(r.items, id)
			removed++
		}
	}
	return removed, nil
}
func (r *wbStubBuffRepo) DecrementBattleTurn(context.Context, int64) error { return nil }

func TestR5_WbStrongBattle_SuccessEmitsUPPAndInitViewProp(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	row, _ := json.Marshal(map[string]interface{}{
		"id":           2435,
		"name":         "WB Inspire",
		"buff":         0,
		"kind":         3,
		"percent_flag": 1,
		"prop1":        4,
		"prop_num1":    20,
	})
	if err := mgr.GetCache().LoadTable(models.TableBuff, []json.RawMessage{row}); err != nil {
		t.Fatal(err)
	}
	charRepo := memrepo.NewCharacters(&domainchar.Character{
		ID:       9,
		Name:     "hero",
		Level:    50,
		Strength: 100,
		Gold:     10000,
		Money:    1000000,
	})
	buffRepo := &wbStubBuffRepo{items: map[int64]*domainbuff.Buff{}}
	buffSvc := appbuff.NewService(buffRepo, mgr, zap.NewNop())
	wbSvc := appwb.NewService(&wbStubRepo{}, charRepo, buffSvc, zap.NewNop())
	wbSvc.SetStrictWindowProvider(func() bool { return false })

	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	itemSvc.AddCharacterBonusProvider(buffSvc)

	h := NewHandler(wbSvc, nil, buffSvc)
	h.SetItemService(itemSvc)

	wire := &wbTestWire{}
	conn := infrartmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(wire)
	conn.SetSceneInfo(9, 9)
	ctx := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "9", Connection: conn}

	if _, err := h.WbStrongBattle(ctx, []interface{}{float64(2)}); err != nil {
		t.Fatal(err)
	}

	var hasInitViewProp bool
	var hasStatUPP bool
	wire.mu.Lock()
	for _, c := range wire.calls {
		if c.method == "onInitViewProp" {
			hasInitViewProp = true
		}
		if c.method == "onUPP" && len(c.args) > 0 {
			if m, ok := c.args[0].(map[string]interface{}); ok {
				if _, ok := m["property"]; ok {
					hasStatUPP = true
				}
			}
		}
	}
	wire.mu.Unlock()
	if !hasStatUPP || !hasInitViewProp {
		t.Fatalf("after WbStrongBattle: hasStatUPP=%v hasInitViewProp=%v, want both true", hasStatUPP, hasInitViewProp)
	}
}
