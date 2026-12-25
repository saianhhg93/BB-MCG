// Regression tests for FIX_24 Astrology (Natural Energy) initial free counts and character ID fallback.
package astrology

import (
	"context"
	"sync"
	"testing"

	appastrology "mcgame-server/internal/application/astrology"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type astroCapCmd struct {
	method string
	args   []interface{}
}

type astroCapTransport struct {
	mu   sync.Mutex
	cmds []astroCapCmd
}

func (t *astroCapTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, astroCapCmd{method: method, args: args})
	return nil
}
func (t *astroCapTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *astroCapTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *astroCapTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *astroCapTransport) Kind() string                                          { return "ws" }
func (t *astroCapTransport) Close() error                                          { return nil }

type astroMemFeatureRepo struct {
	states map[int64]map[string]*domainfeature.CharacterFeatureState
}

func (r *astroMemFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *astroMemFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *astroMemFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states[charID] {
		out = append(out, st)
	}
	return out, nil
}
func (r *astroMemFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.states[st.CharacterID] == nil {
		r.states[st.CharacterID] = make(map[string]*domainfeature.CharacterFeatureState)
	}
	r.states[st.CharacterID][st.FeatureKey] = st
	return nil
}
func (r *astroMemFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *astroMemFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *astroMemFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *astroMemFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}
func (r *astroMemFeatureRepo) RecordPPVEScore(context.Context, int64, int) error { return nil }
func (r *astroMemFeatureRepo) GetPPVERanking(context.Context, int64, int) (*domainfeature.PPVERankResult, error) {
	return nil, nil
}
func (r *astroMemFeatureRepo) ListPetsByCharacter(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}

type astroCharStore struct {
	char *domainchar.Character
}

func (s *astroCharStore) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return s.char, nil
}
func (s *astroCharStore) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (s *astroCharStore) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (s *astroCharStore) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (s *astroCharStore) Create(context.Context, *domainchar.Character) error { return nil }
func (s *astroCharStore) Update(_ context.Context, c *domainchar.Character) error {
	s.char = c
	return nil
}
func (s *astroCharStore) Delete(context.Context, int64) error                { return nil }
func (s *astroCharStore) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (s *astroCharStore) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (s *astroCharStore) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (s *astroCharStore) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

func TestGetAstrologicData_ReturnsRemainingFreeCountsAndConnFallback(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "AstroHero", 1, 0)
	char.ID = 70
	char.Level = 150

	svc := appastrology.NewService(
		&astroMemFeatureRepo{states: map[int64]map[string]*domainfeature.CharacterFeatureState{}},
		&astroCharStore{char: char},
		zap.NewNop(),
	)
	h := NewHandler(svc, zap.NewNop())

	tr := &astroCapTransport{}
	conn := rtmp.NewConnection(9, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol("ws")
	conn.SetSceneInfo(9, 70)

	_, err := h.GetAstrologicData(&rtmp.RPCContext{
		Context:    context.Background(),
		Connection: conn,
	}, nil)
	if err != nil {
		t.Fatalf("GetAstrologicData error: %v", err)
	}
	if len(tr.cmds) != 1 || tr.cmds[0].method != "onGetAstrologicData" {
		t.Fatalf("expected onGetAstrologicData callback, got %+v", tr.cmds)
	}
	payload := tr.cmds[0].args[0].(map[string]interface{})
	if payload["pickCount"] != float64(appastrology.MaxPickTimes) {
		t.Fatalf("expected initial remaining pickCount=%d, got %v", appastrology.MaxPickTimes, payload["pickCount"])
	}
	if payload["refreshCount"] != float64(appastrology.MaxRefreshTimes) {
		t.Fatalf("expected initial remaining refreshCount=%d, got %v", appastrology.MaxRefreshTimes, payload["refreshCount"])
	}
}
