// Regression tests for FIX_24 New Server Event rewards preserving Lv150 cumulative EXP on onUPP and blocking duplicate claims.
package phase6events

import (
	"context"
	"sync"
	"testing"

	appp6 "mcgame-server/internal/application/phase6events"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type p6Fix24CharRepo struct {
	mu   sync.Mutex
	char *domainchar.Character
}

func (r *p6Fix24CharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.char == nil || r.char.ID != id {
		return nil, nil
	}
	return r.char, nil
}

func (r *p6Fix24CharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.char = c
	return nil
}

type p6CapCmd struct {
	method string
	args   []interface{}
}

type p6CapTransport struct {
	mu   sync.Mutex
	cmds []p6CapCmd
}

func (t *p6CapTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, p6CapCmd{method: method, args: args})
	return nil
}
func (t *p6CapTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *p6CapTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *p6CapTransport) WriteError(context.Context, int64, error) error       { return nil }
func (t *p6CapTransport) Kind() string                                         { return "ws" }
func (t *p6CapTransport) Close() error                                         { return nil }

func TestNewServerAwards_PreservesLv150CumulativeExpAndBlocksDuplicate(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "NewServerHero", 1, 0)
	char.ID = 150
	char.Level = 150
	char.Pop = 500
	char.Experience = 0
	floorExp := char.CumulativeExpCapped()

	svc := appp6.NewService(nil, &p6Fix24CharRepo{char: char}, nil, nil, nil, zap.NewNop())
	h := NewHandler(svc)
	d := rtmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(d)

	tr := &p6CapTransport{}
	conn := rtmp.NewConnection(15, nil, d, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("ws")
	conn.SetSceneInfo(9, 150)

	if _, err := d.Dispatch(conn, "takeActRankAward", []interface{}{float64(9)}); err != nil {
		t.Fatalf("takeActRankAward err: %v", err)
	}
	if char.Level != 150 {
		t.Fatalf("expected Level=150 after takeActRankAward, got %d", char.Level)
	}

	var gotExp int64
	for _, cmd := range tr.cmds {
		if cmd.method == "onUPP" && len(cmd.args) > 0 {
			if m, ok := cmd.args[0].(map[string]interface{}); ok {
				if e, ok := m["exp"].(int64); ok {
					gotExp = e
				}
			}
		}
	}
	if gotExp < floorExp {
		t.Fatalf("onUPP exp dropped below Lv150 floor: got %d < %d", gotExp, floorExp)
	}

	moneyAfterFirst := char.MoneyBind
	if _, err := d.Dispatch(conn, "takeActRankAward", []interface{}{float64(9)}); err != nil {
		t.Fatalf("duplicate takeActRankAward err: %v", err)
	}
	if char.MoneyBind != moneyAfterFirst {
		t.Fatalf("duplicate takeActRankAward re-granted rewards: money %d -> %d", moneyAfterFirst, char.MoneyBind)
	}

	tr.cmds = nil
	if _, err := d.Dispatch(conn, "takeSectionAward", []interface{}{float64(9), float64(1)}); err != nil {
		t.Fatalf("takeSectionAward err: %v", err)
	}
	gotSectionExp := int64(0)
	for _, cmd := range tr.cmds {
		if cmd.method == "onUPP" && len(cmd.args) > 0 {
			if m, ok := cmd.args[0].(map[string]interface{}); ok {
				if e, ok := m["exp"].(int64); ok {
					gotSectionExp = e
				}
			}
		}
	}
	if gotSectionExp < floorExp {
		t.Fatalf("takeSectionAward onUPP exp dropped below Lv150 floor: got %d < %d", gotSectionExp, floorExp)
	}
}
