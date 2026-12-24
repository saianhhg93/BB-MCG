// Unit tests for FIX_54 EndBattle WS/RTMP dual-mode response, ms time, and StarInstance win fallback.
package combat

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appstarinstance "mcgame-server/internal/application/starinstance"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type fix54RecordedCall struct {
	method string
	args   []interface{}
}

type fix54CaptureTransport struct {
	mu    sync.Mutex
	calls []fix54RecordedCall
}

func (t *fix54CaptureTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.calls = append(t.calls, fix54RecordedCall{method: method, args: args})
	return nil
}

func (t *fix54CaptureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}

func (t *fix54CaptureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *fix54CaptureTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *fix54CaptureTransport) Kind() string                                          { return "mock" }
func (t *fix54CaptureTransport) Close() error                                          { return nil }

func (t *fix54CaptureTransport) hasMethod(m string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.calls {
		if c.method == m {
			return true
		}
	}
	return false
}

type fix54CharRepo struct {
	domainchar.Repository
	char *domainchar.Character
}

func (r *fix54CharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}
func (r *fix54CharRepo) Update(context.Context, *domainchar.Character) error { return nil }

type fix54FeatureRepo struct {
	domainfeature.Repository
	err error
}

func (r *fix54FeatureRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	if r.err != nil {
		return nil, r.err
	}
	return nil, nil
}
func (r *fix54FeatureRepo) UpsertCharacterFeatureState(context.Context, *domainfeature.CharacterFeatureState) error {
	return r.err
}

func newFix54BattleHandler(t *testing.T, protocol string, battle *combatdomain.Battle, siErr error) (*Handler, *rtmp.RPCContext, *fix54CaptureTransport) {
	t.Helper()
	char := &domainchar.Character{ID: 7, Name: "Hero", Level: 80, MaxHP: 1000, CurrentHP: 500, MaxMP: 500, CurrentMP: 200}
	charRepo := &fix54CharRepo{char: char}
	featRepo := &fix54FeatureRepo{err: siErr}
	battleRepo := postgres.NewInMemoryBattleRepository()
	if err := battleRepo.Store(battle); err != nil {
		t.Fatalf("store battle: %v", err)
	}
	combatSvc := appcombat.NewService(battleRepo, nil, nil, charRepo, nil, &handlerTestPetRepo{}, zap.NewNop())
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	tr := &fix54CaptureTransport{}
	conn.SetTransport(tr)
	conn.SetProtocol(protocol)
	conn.SetCharacter("7")
	conn.SetBattleID(battle.ID)
	h := &Handler{
		combatService:       combatSvc,
		charService:         appchar.NewService(charRepo, zap.NewNop()),
		starInstanceService: appstarinstance.NewService(charRepo, featRepo, nil, zap.NewNop()),
		gameData:            gamedata.NewManager(nil, zap.NewNop()),
		logger:              zap.NewNop(),
	}
	ctx := &rtmp.RPCContext{
		Context:     context.Background(),
		ConnID:      1,
		CharacterID: "7",
		Connection:  conn,
		Timestamp:   time.Now(),
	}
	return h, ctx, tr
}

func TestEndBattle_FIX54DualModeAndTimeUnit(t *testing.T) {
	makeEndedBattle := func(id string, bt combatdomain.BattleType, winner combatdomain.Side, elapsed time.Duration) *combatdomain.Battle {
		started := time.Now().Add(-elapsed)
		b := combatdomain.NewBattle(bt, 1)
		b.ID = id
		b.WarMapSid = 4
		b.WarMapLevel = 1
		b.StartedAt = &started
		p := combatdomain.NewParticipant("7", "Hero", combatdomain.SidePlayer, false)
		p.EntityID = 7
		p.CurrentHP = 500
		p.MaxHP = 1000
		b.AddParticipant(p)
		b.End(&combatdomain.BattleResult{
			WinnerSide:  winner,
			ExpReward:   123,
			MoneyReward: 45,
			CharacterRewards: map[int64]*combatdomain.CharacterReward{
				7: {ExpReward: 123, MoneyReward: 45},
			},
			ItemRewards: []combatdomain.ItemDrop{},
			PetRewards:  []combatdomain.PetReward{},
		})
		return b
	}

	t.Run("WS normal returns nil and still sends callbacks", func(t *testing.T) {
		b := makeEndedBattle("b-ws-norm", combatdomain.BattleTypePVE, combatdomain.SidePlayer, 10*time.Second)
		h, ctx, tr := newFix54BattleHandler(t, "ws", b, nil)
		res, err := h.EndBattle(ctx, []interface{}{b.ID})
		if err != nil || res != nil {
			t.Fatalf("got (%#v, %v), want (nil, nil)", res, err)
		}
		if !tr.hasMethod("onSetCharState") || !tr.hasMethod("onUPP") {
			t.Fatalf("expected reward/state callbacks on WS normal battle, calls=%+v", tr.calls)
		}
	})

	t.Run("RTMP normal returns success and rewards", func(t *testing.T) {
		b := makeEndedBattle("b-rtmp-norm", combatdomain.BattleTypePVE, combatdomain.SidePlayer, 10*time.Second)
		h, ctx, _ := newFix54BattleHandler(t, "rtmp", b, nil)
		res, err := h.EndBattle(ctx, []interface{}{b.ID})
		m, ok := res.(map[string]interface{})
		if err != nil || !ok || m["success"] != true {
			t.Fatalf("got (%#v, %v), want success=true map", res, err)
		}
	})

	t.Run("WS star loss returns nil", func(t *testing.T) {
		b := makeEndedBattle("b-ws-star-loss", combatdomain.BattleTypeStarInstance, combatdomain.SideEnemy, 20*time.Second)
		h, ctx, _ := newFix54BattleHandler(t, "ws", b, nil)
		res, err := h.EndBattle(ctx, []interface{}{b.ID})
		if err != nil || res != nil {
			t.Fatalf("got (%#v, %v), want (nil, nil)", res, err)
		}
	})

	t.Run("WS star win returns r=1 and time in ms with sec scoring", func(t *testing.T) {
		b := makeEndedBattle("b-ws-star-win", combatdomain.BattleTypeStarInstance, combatdomain.SidePlayer, 65*time.Second)
		h, ctx, _ := newFix54BattleHandler(t, "ws", b, nil)
		res, err := h.EndBattle(ctx, []interface{}{b.ID})
		m, ok := res.(map[string]interface{})
		if err != nil || !ok || m["r"] != 1 {
			t.Fatalf("got (%#v, %v), want r=1 map", res, err)
		}
		s := m["s"].(map[string]interface{})
		ms := s["time"].(int)
		if ms < 64000 || ms > 67000 {
			t.Fatalf("s.time = %d ms, want ~65000", ms)
		}
		wantScore := appstarinstance.ComputeScore(0, 65)
		if s["score"] != wantScore {
			t.Fatalf("s.score = %v, want %d (65s scoring)", s["score"], wantScore)
		}
	})

	t.Run("WS star win with OnBattleEnd error still returns non-nil", func(t *testing.T) {
		b := makeEndedBattle("b-ws-star-err", combatdomain.BattleTypeStarInstance, combatdomain.SidePlayer, 15*time.Second)
		h, ctx, _ := newFix54BattleHandler(t, "ws", b, errors.New("db down"))
		res, err := h.EndBattle(ctx, []interface{}{b.ID})
		m, ok := res.(map[string]interface{})
		if err != nil || !ok || m["r"] != 1 {
			t.Fatalf("got (%#v, %v), want fallback r=1 map", res, err)
		}
	})
}
