// FIX_27 regression tests verifying MagicKingTransport emits onSceneEnter instead of onChangeScene.
package magicking

import (
	"context"
	"sync"
	"testing"

	appmk "mcgame-server/internal/application/magicking"
	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mkFix27Transport struct {
	mu   sync.Mutex
	cmds []string
}

func (t *mkFix27Transport) WriteCommand(_ context.Context, m string, _ []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, m)
	return nil
}
func (t *mkFix27Transport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *mkFix27Transport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *mkFix27Transport) WriteError(context.Context, int64, error) error       { return nil }
func (t *mkFix27Transport) Kind() string                                        { return "mock" }
func (t *mkFix27Transport) Close() error                                        { return nil }
func (t *mkFix27Transport) has(m string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.cmds {
		if c == m {
			return true
		}
	}
	return false
}

type mkHandlerTestRepo struct {
	entry *domainpk.MagicKingEntry
}

func (r *mkHandlerTestRepo) UpsertMagicKingEntry(context.Context, domainpk.MagicKingEntry, int) error {
	return nil
}
func (r *mkHandlerTestRepo) ReleaseMagicKingAward(context.Context, string, int64) error { return nil }
func (r *mkHandlerTestRepo) ListMagicKingEntries(context.Context, string, string) ([]domainpk.MagicKingEntry, error) {
	return nil, nil
}
func (r *mkHandlerTestRepo) GetMagicKingEntry(context.Context, string, int64) (*domainpk.MagicKingEntry, error) {
	return r.entry, nil
}

type mkHandlerTestCharStore struct {
	c *domainchar.Character
}

func (s *mkHandlerTestCharStore) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return s.c, nil
}
func (s *mkHandlerTestCharStore) Update(context.Context, *domainchar.Character) error { return nil }
func (s *mkHandlerTestCharStore) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}

func TestMagicKingTransportUsesOnSceneEnterFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		c := domainchar.NewCharacter(uuid.New(), "MKChamp", 1, 0)
		c.ID, c.Level = 19, 100
		repo := &mkHandlerTestRepo{entry: &domainpk.MagicKingEntry{CharacterID: 19, Enrolled: true}}
		svc := appmk.NewService(repo, &mkHandlerTestCharStore{c: c}, nil, nil, zap.NewNop())
		h := NewHandler(svc, rtmp.NewSceneManager())
		tr := &mkFix27Transport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetSceneInfo(9, 19)
		conn.SetTransport(tr)
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "19", Connection: conn}

		res, err := h.MagicKingTransport(ctx, nil)
		if err != nil || res != true {
			t.Fatalf("ws=%v MagicKingTransport got %v err=%v", ws, res, err)
		}
		if tr.has("onChangeScene") || !tr.has("onSceneEnter") {
			t.Fatalf("ws=%v expected onSceneEnter and no onChangeScene, got %v", ws, tr.cmds)
		}
	}
}
