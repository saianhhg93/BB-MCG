// FIX_27 handler tests verifying AddPetFightNum(Activity) and ClearArenaCD(Activity) deduct gold and emit Flash/H5 payloads.
package petarena

import (
	"context"
	"sync"
	"testing"

	apppetarena "mcgame-server/internal/application/petarena"
	domainchar "mcgame-server/internal/domain/character"
	domainarena "mcgame-server/internal/domain/petarena"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type paFix27Cmd struct {
	method string
	args   []interface{}
}

type paFix27Transport struct {
	mu   sync.Mutex
	cmds []paFix27Cmd
}

func (t *paFix27Transport) WriteCommand(_ context.Context, m string, a []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, paFix27Cmd{method: m, args: a})
	return nil
}
func (t *paFix27Transport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *paFix27Transport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *paFix27Transport) WriteError(context.Context, int64, error) error       { return nil }
func (t *paFix27Transport) Kind() string                                        { return "mock" }
func (t *paFix27Transport) Close() error                                        { return nil }
func (t *paFix27Transport) find(m string) (paFix27Cmd, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.cmds {
		if c.method == m {
			return c, true
		}
	}
	return paFix27Cmd{}, false
}

type paFix27Repo struct {
	dualEmitArenaRepo
	entry   *domainarena.Entry
	ranking *domainarena.ArenaRanking
}

func (r *paFix27Repo) GetOrCreateRanking(_ context.Context, charID int64, season int) (*domainarena.ArenaRanking, error) {
	if r.ranking == nil {
		r.ranking = domainarena.NewArenaRanking(charID, season)
	}
	return r.ranking, nil
}
func (r *paFix27Repo) SaveRanking(_ context.Context, ranking *domainarena.ArenaRanking) error {
	r.ranking = ranking
	return nil
}
func (r *paFix27Repo) GetEntry(_ context.Context, _ int64, _ int) (*domainarena.Entry, error) {
	if r.entry == nil {
		return nil, pkgerrors.ErrNotFound
	}
	return r.entry, nil
}
func (r *paFix27Repo) SaveEntry(_ context.Context, e *domainarena.Entry) error {
	r.entry = e
	return nil
}

func TestPetArenaHandlerEconomyFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		c := domainchar.NewCharacter(uuid.New(), "ArenaBuyer", 1, 0)
		c.ID = 55
		c.Gold = 500
		svc := apppetarena.NewService(&paFix27Repo{}, nil, zap.NewNop())
		svc.SetCharacterRepository(&dualEmitCharRepo{char: c})
		h := NewHandler(svc, zap.NewNop())
		tr := &paFix27Transport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetTransport(tr)
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "55", Connection: conn}

		res, err := h.AddPetFightNum(ctx, []interface{}{float64(999)})
		if err != nil {
			t.Fatalf("ws=%v AddPetFightNum err=%v", ws, err)
		}
		if res.(map[string]interface{})["max"] != 21 || c.Gold != 495 {
			t.Fatalf("ws=%v AddPetFightNum must ignore args[0] and charge 5g: res=%#v gold=%d", ws, res, c.Gold)
		}
		if _, ok := tr.find("addArenaNum"); !ok {
			t.Fatalf("ws=%v expected addArenaNum push", ws)
		}

		resAct, err := h.AddPetFightNumActivity(ctx, []interface{}{float64(999)})
		if err != nil || resAct.(map[string]interface{})["max"] != 22 || c.Gold != 485 {
			t.Fatalf("ws=%v AddPetFightNumActivity mismatch: res=%#v gold=%d", ws, resAct, c.Gold)
		}
		if _, ok := tr.find("addArenaNumActivity"); !ok {
			t.Fatalf("ws=%v expected addArenaNumActivity push", ws)
		}

		okCD, err := h.ClearArenaCD(ctx, nil)
		if err != nil || okCD != true || c.Gold != 385 {
			t.Fatalf("ws=%v ClearArenaCD mismatch: ok=%v gold=%d err=%v", ws, okCD, c.Gold, err)
		}
	}
}
