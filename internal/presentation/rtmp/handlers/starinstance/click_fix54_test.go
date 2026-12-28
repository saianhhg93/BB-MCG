package starinstance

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
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"
	combathandler "mcgame-server/internal/presentation/rtmp/handlers/combat"

	"go.uber.org/zap"
)

type fix54CaptureTransport struct {
	mu      sync.Mutex
	methods []string
}

func (t *fix54CaptureTransport) WriteCommand(_ context.Context, method string, _ []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.methods = append(t.methods, method)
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
	for _, got := range t.methods {
		if got == m {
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

type fix54FeatureRepo struct {
	domainfeature.Repository
	mu     sync.Mutex
	states map[int64]*domainfeature.CharacterFeatureState
}

func (r *fix54FeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if st, ok := r.states[charID]; ok {
		return []*domainfeature.CharacterFeatureState{st}, nil
	}
	return nil, nil
}

func (r *fix54FeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.states == nil {
		r.states = map[int64]*domainfeature.CharacterFeatureState{}
	}
	r.states[st.CharacterID] = st
	return nil
}

type fix54PetRepo struct {
	domainpet.Repository
}

func (r *fix54PetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}

type fix54FailingBattleRepo struct {
	combatdomain.BattleRepository
}

func (r *fix54FailingBattleRepo) Store(*combatdomain.Battle) error {
	return errors.New("battle store failure")
}

func battlesFor(combatSvc *appcombat.Service, charRepo domainchar.Repository, conn *rtmp.Connection) *combathandler.Handler {
	srv := rtmp.NewServer(config.RTMPConfig{}, zap.NewNop(), nil)
	conn.SetSession("s", "a", "u")
	conn.SetCharacter("7")
	conn.SetSceneInfo(9, 7)
	srv.RegisterConnection(conn)
	h := combathandler.NewHandler(combatSvc, nil, appchar.NewService(charRepo, zap.NewNop()), nil, nil, srv.GetSceneManager(), nil, zap.NewNop())
	h.SetRTMPServer(srv)
	return h
}

func TestClickWarMap_BattleFailRefundsAttemptAndSkipsStatusCallback(t *testing.T) {
	char := &domainchar.Character{ID: 7, Name: "Hero", Level: 80, CurrentHP: 500, MaxHP: 1000}
	charRepo := &fix54CharRepo{char: char}
	featRepo := &fix54FeatureRepo{}
	svc := appstarinstance.NewService(charRepo, featRepo, nil, zap.NewNop())

	combatSvc := appcombat.NewService(&fix54FailingBattleRepo{BattleRepository: postgres.NewInMemoryBattleRepository()}, nil, nil, charRepo, nil, &fix54PetRepo{}, zap.NewNop())

	tr := &fix54CaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetCharacter("7")

	h := NewHandler(svc, nil, charRepo, zap.NewNop())
	h.SetBattles(battlesFor(combatSvc, charRepo, conn), nil)

	ctx := &rtmp.RPCContext{
		Context:     context.Background(),
		ConnID:      1,
		CharacterID: "7",
		Connection:  conn,
		Timestamp:   time.Now(),
	}

	resp, err := h.ClickWarMap(ctx, []any{float64(1), float64(1)})
	if err != nil {
		t.Fatalf("ClickWarMap returned err: %v", err)
	}
	m, ok := resp.(map[string]any)
	if !ok || m["c"] != 0 {
		t.Fatalf("ClickWarMap resp = %#v, want c=0", resp)
	}
	if tr.hasMethod("updateWarMapStatus") {
		t.Fatal("updateWarMapStatus must not be emitted when battle creation fails")
	}

	state, err := svc.GetWarMap(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetWarMap: %v", err)
	}
	if state.DailyUsed != 0 {
		t.Fatalf("DailyUsed after refund = %d, want 0", state.DailyUsed)
	}
}
