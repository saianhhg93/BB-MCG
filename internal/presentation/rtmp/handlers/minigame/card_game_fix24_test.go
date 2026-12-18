// Handler and WS protocol parity tests for CardGamePoker (FIX_24).
package minigame

import (
	"context"
	"sync"
	"testing"

	appminigame "mcgame-server/internal/application/minigame"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type cgTestCharRepo struct {
	mu   sync.Mutex
	char *domainchar.Character
}

func (r *cgTestCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.char == nil || r.char.ID != id {
		return nil, nil
	}
	return r.char, nil
}

func (r *cgTestCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.char = c
	return nil
}

func (r *cgTestCharRepo) UpdatePosition(_ context.Context, _ int64, _ domainchar.Position) error {
	return nil
}

type cgCapCmd struct {
	method string
	args   []interface{}
}

type cgCapTransport struct {
	mu   sync.Mutex
	cmds []cgCapCmd
}

func (t *cgCapTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, cgCapCmd{method: method, args: args})
	return nil
}

func (t *cgCapTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *cgCapTransport) WriteResult(_ context.Context, _ int64, _ interface{}) error { return nil }
func (t *cgCapTransport) WriteError(_ context.Context, _ int64, _ error) error       { return nil }
func (t *cgCapTransport) Kind() string                                               { return "ws" }
func (t *cgCapTransport) Close() error                                               { return nil }

func TestCardGameHandlers_FlashAndWSFlow(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "PokerHero", 1, 1)
	char.ID = 77
	char.Level = 101
	char.Gold = 500
	char.SoulPoints = 630

	svc := appminigame.NewService(nil, &cgTestCharRepo{char: char}, nil, nil, nil, zap.NewNop())
	h := NewHandler(svc, nil)
	d := rtmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(d)

	tr := &cgCapTransport{}
	conn := rtmp.NewConnection(7, nil, d, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("ws")
	conn.SetSceneInfo(3, 77)
	conn.SetCharacter("77")

	initRes, err := d.Dispatch(conn, "initCardPlayPanel", nil)
	if err != nil {
		t.Fatalf("initCardPlayPanel err: %v", err)
	}
	initMap := initRes.(map[string]interface{})
	if initMap["flag"] != true || initMap["max"] != 5 {
		t.Fatalf("unexpected initCardPlayPanel response: %+v", initMap)
	}

	dealRes, err := d.Dispatch(conn, "startGame", nil)
	if err != nil || dealRes == nil {
		t.Fatalf("startGame failed: res=%v err=%v", dealRes, err)
	}

	swapRes, err := d.Dispatch(conn, "changeCard", []interface{}{true, false, true, false, false})
	if err != nil || swapRes == nil {
		t.Fatalf("changeCard failed: res=%v err=%v", swapRes, err)
	}

	claimRes, err := d.Dispatch(conn, "getCardAward", nil)
	if err != nil || claimRes != true {
		t.Fatalf("expected getCardAward=true, got res=%v err=%v", claimRes, err)
	}
	if char.SoulPoints <= 630 {
		t.Fatalf("expected SoulPoints to increase, got %d", char.SoulPoints)
	}

	foundSoulCallback := false
	for _, cmd := range tr.cmds {
		if cmd.method == "onAddMoney" && len(cmd.args) == 4 && cmd.args[1] == "soulPnt" {
			foundSoulCallback = true
		}
	}
	if !foundSoulCallback {
		t.Fatalf("expected onAddMoney(cid, 'soulPnt', award, total) callback, got %+v", tr.cmds)
	}

	dupClaim, _ := d.Dispatch(conn, "getCardAward", nil)
	if dupClaim != false {
		t.Fatalf("expected repeat getCardAward=false, got %v", dupClaim)
	}

	newMax, err := d.Dispatch(conn, "addPlayTime", nil)
	if err != nil || newMax != 6 {
		t.Fatalf("expected addPlayTime=6, got %v err=%v", newMax, err)
	}
}
