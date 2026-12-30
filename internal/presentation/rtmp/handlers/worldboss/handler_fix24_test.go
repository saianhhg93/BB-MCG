// Regression tests for FIX_24 WorldBoss canEnterWbMap (IDOR guard, onSceneEnter before initWbView) and wbLeaveMap.
package worldboss

import (
	"context"
	"sync"
	"testing"
	"time"

	appwb "mcgame-server/internal/application/worldboss"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type wbHCharStore struct {
	mu    sync.Mutex
	chars map[int64]*domainchar.Character
}

func (s *wbHCharStore) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.chars[id]
	if !ok {
		return nil, appwb.ErrNotFound
	}
	cp := *c
	return &cp, nil
}

func (s *wbHCharStore) Update(_ context.Context, c *domainchar.Character) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *c
	s.chars[c.ID] = &cp
	return nil
}

type wbHRepo struct{}

func (r *wbHRepo) UpsertWorldBossProgress(_ context.Context, _ time.Time, entry domaincombat.WorldBossProgress) (*domaincombat.WorldBossProgress, error) {
	cp := entry
	return &cp, nil
}

func (r *wbHRepo) ReleaseWorldBossAward(context.Context, time.Time, int64) error { return nil }

func (r *wbHRepo) ListWorldBossRanks(_ context.Context, _ time.Time, _ int) ([]domaincombat.WorldBossProgress, error) {
	return nil, nil
}

type wbCapCmd struct {
	method string
	args   []interface{}
}

type wbCapTransport struct {
	mu   sync.Mutex
	cmds []wbCapCmd
}

func (t *wbCapTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, wbCapCmd{method: method, args: args})
	return nil
}
func (t *wbCapTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *wbCapTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *wbCapTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *wbCapTransport) Kind() string                                         { return "ws" }
func (t *wbCapTransport) Close() error                                         { return nil }

func TestCanEnterWbMap_IDORAndSceneInitOrderAndLeave(t *testing.T) {
	cLow := domainchar.NewCharacter(uuid.New(), "Lowbie", 1, 1)
	cLow.ID = 1
	cLow.Level = 10
	cHigh := domainchar.NewCharacter(uuid.New(), "HighHero", 2, 0)
	cHigh.ID = 2
	cHigh.Level = 80

	charStore := &wbHCharStore{chars: map[int64]*domainchar.Character{1: cLow, 2: cHigh}}
	svc := appwb.NewService(&wbHRepo{}, charStore, nil, zap.NewNop())
	sm := rtmp.NewSceneManager()
	h := NewHandler(svc, sm, nil)
	d := rtmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(d)

	trLow := &wbCapTransport{}
	connLow := rtmp.NewConnection(1, nil, d, zap.NewNop())
	connLow.SetTransport(trLow)
	connLow.SetProtocol("ws")
	connLow.SetCharacter("1")
	connLow.SetSceneInfo(9, 1)

	if _, err := d.Dispatch(connLow, "canEnterWbMap", []interface{}{float64(2)}); err != nil {
		t.Fatalf("low-level Dispatch(canEnterWbMap) err: %v", err)
	}
	if len(trLow.cmds) != 1 || trLow.cmds[0].method != "onSystemMidMsg" {
		t.Fatalf("expected low-level IDOR attempt rejected via onSystemMidMsg only, got %+v", trLow.cmds)
	}

	trHigh := &wbCapTransport{}
	connHigh := rtmp.NewConnection(2, nil, d, zap.NewNop())
	connHigh.SetTransport(trHigh)
	connHigh.SetProtocol("ws")
	connHigh.SetCharacter("2")
	connHigh.SetSceneInfo(9, 2)

	if _, err := d.Dispatch(connHigh, "canEnterWbMap", []interface{}{float64(1)}); err != nil {
		t.Fatalf("high-level Dispatch(canEnterWbMap) err: %v", err)
	}
	if len(trHigh.cmds) < 2 {
		t.Fatalf("expected onSceneEnter and initWbView callbacks, got %+v", trHigh.cmds)
	}
	if trHigh.cmds[0].method != "onSceneEnter" || trHigh.cmds[0].args[0] != appwb.WorldBossMapID {
		t.Fatalf("expected first callback onSceneEnter(%d), got %+v", appwb.WorldBossMapID, trHigh.cmds[0])
	}
	if trHigh.cmds[1].method != "initWbView" || len(trHigh.cmds[1].args) != 10 {
		t.Fatalf("expected second callback 10-arg initWbView, got %+v", trHigh.cmds[1])
	}
	if leftSec, ok := trHigh.cmds[1].args[0].(int); !ok || leftSec <= 0 {
		t.Fatalf("expected initWbView leftSec > 0 so Flash UI stays visible, got %#v", trHigh.cmds[1].args[0])
	}

	trHigh.cmds = nil
	if _, err := d.Dispatch(connHigh, "wbLeaveMap", nil); err != nil {
		t.Fatalf("wbLeaveMap err: %v", err)
	}
	if len(trHigh.cmds) < 2 || trHigh.cmds[0].method != "onClearWbView" || trHigh.cmds[1].method != "onSceneEnter" {
		t.Fatalf("expected onClearWbView then onSceneEnter, got %+v", trHigh.cmds)
	}
}
