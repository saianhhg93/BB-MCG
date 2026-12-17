// Unit tests for trainSoul RTMP handler mysteryCrystal spending, progression updates, and callbacks.
package soultrain

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"

	appsoultrain "mcgame-server/internal/application/soultrain"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type stubNetConn struct{}

func (s *stubNetConn) Read([]byte) (int, error)         { return 0, nil }
func (s *stubNetConn) Write(b []byte) (int, error)      { return len(b), nil }
func (s *stubNetConn) Close() error                     { return nil }
func (s *stubNetConn) LocalAddr() net.Addr              { return nil }
func (s *stubNetConn) RemoteAddr() net.Addr             { return &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 1935} }
func (s *stubNetConn) SetDeadline(time.Time) error      { return nil }
func (s *stubNetConn) SetReadDeadline(time.Time) error  { return nil }
func (s *stubNetConn) SetWriteDeadline(time.Time) error { return nil }

type stubCharAccessor struct {
	char *domainchar.Character
}

func (a *stubCharAccessor) GetByID(context.Context, int64) (*domainchar.Character, error) {
	cp := *a.char
	return &cp, nil
}

func (a *stubCharAccessor) Save(_ context.Context, c *domainchar.Character) error {
	cp := *c
	a.char = &cp
	return nil
}

type stubProgAccessor struct {
	lvl int
	exp int64
}

func (p *stubProgAccessor) GetSoulProgression(context.Context, int64) (int, int64, error) {
	return p.lvl, p.exp, nil
}

func (p *stubProgAccessor) SaveSoulProgression(_ context.Context, _ int64, soulLevel int, soulExp int64) error {
	p.lvl = soulLevel
	p.exp = soulExp
	return nil
}

func TestTrainSoulHandler_DeductsMysteryCrystalAndAdvancesSoul(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	raw := []json.RawMessage{
		json.RawMessage(`{"id":1,"require_num":5000,"prop1":1,"prop_num1":100}`),
		json.RawMessage(`{"id":2,"require_num":50000,"prop1":1,"prop_num1":200}`),
	}
	if err := mgr.GetCache().LoadTable("TBL_SOUL", raw); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}

	char := domainchar.NewCharacter(uuid.New(), "soulhero", 80, 0)
	char.ID = 42
	char.MysteryCrystal = 10000

	charAcc := &stubCharAccessor{char: char}
	progAcc := &stubProgAccessor{lvl: 0, exp: 0}
	svc := appsoultrain.NewService(charAcc, progAcc, mgr)

	h := NewHandler(zap.NewNop())
	h.SetService(svc)
	h.SetCharacterService(charAcc)

	ctx := &rtmp.RPCContext{
		ConnID:      1,
		CharacterID: "42",
		Connection:  rtmp.NewConnection(1, &stubNetConn{}, nil, zap.NewNop()),
	}

	res, err := h.TrainSoul(ctx, nil)
	if err != nil {
		t.Fatalf("TrainSoul error = %v", err)
	}
	payload, ok := res.(map[string]interface{})
	if !ok {
		t.Fatalf("expected map result, got %T", res)
	}
	if payload["soulLvl"] != float64(1) {
		t.Fatalf("soulLvl = %v, want 1", payload["soulLvl"])
	}
	if charAcc.char.MysteryCrystal != 10000-appsoultrain.TrainCostMysteryCrystal {
		t.Fatalf("MysteryCrystal = %d, want %d", charAcc.char.MysteryCrystal, 10000-appsoultrain.TrainCostMysteryCrystal)
	}
	if progAcc.lvl != 1 {
		t.Fatalf("persisted soulLevel = %d, want 1", progAcc.lvl)
	}

	charAcc.char.MysteryCrystal = 100
	emptyRes, err := h.TrainSoul(ctx, nil)
	if err != nil {
		t.Fatalf("TrainSoul(insufficient) error = %v", err)
	}
	emptyMap := emptyRes.(map[string]interface{})
	if emptyMap["soulLvl"] != 0 || emptyMap["soulExp"] != 0 {
		t.Fatalf("expected empty result on insufficient crystal, got %+v", emptyMap)
	}
}
