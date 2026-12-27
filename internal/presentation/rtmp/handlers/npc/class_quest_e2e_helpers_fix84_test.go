// In-memory fakes for FIX_84 6-category class quest end-to-end tests.
package npc_test

import (
	"context"
	"sync"
	"time"

	combatdomain "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	domainfeature "mcgame-server/internal/domain/statfeature"
)

type e2eTransport struct {
	mu    sync.Mutex
	calls []e2eCall
}

type e2eCall struct {
	method string
	args   []interface{}
}

func (t *e2eTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	t.calls = append(t.calls, e2eCall{method: method, args: args})
	t.mu.Unlock()
	return nil
}
func (t *e2eTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *e2eTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *e2eTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *e2eTransport) Close() error                                          { return nil }
func (t *e2eTransport) Kind() string                                          { return "mock" }
func (t *e2eTransport) count(method string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := 0
	for _, c := range t.calls {
		if c.method == method {
			n++
		}
	}
	return n
}

func (t *e2eTransport) findLast(method string) (e2eCall, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i := len(t.calls) - 1; i >= 0; i-- {
		if t.calls[i].method == method {
			return t.calls[i], true
		}
	}
	return e2eCall{}, false
}

func (t *e2eTransport) reset() {
	t.mu.Lock()
	t.calls = nil
	t.mu.Unlock()
}

type e2eQuestRepo struct {
	domainquest.Repository
	mu      sync.Mutex
	active  map[int]*domainquest.QuestProgress
	history []*domainquest.QuestHistory
	nextID  int64
}

func newE2EQuestRepo() *e2eQuestRepo {
	return &e2eQuestRepo{active: make(map[int]*domainquest.QuestProgress)}
}
func (r *e2eQuestRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainquest.QuestProgress
	for _, qp := range r.active {
		if qp.Status == domainquest.QuestStatusActive {
			out = append(out, qp)
		}
	}
	return out, nil
}
func (r *e2eQuestRepo) FindByCharacterAndQuest(_ context.Context, _ int64, qid int) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.active[qid], nil
}
func (r *e2eQuestRepo) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	qp.ID = r.nextID
	r.active[qp.QuestID] = qp
	return nil
}
func (r *e2eQuestRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.active[qp.QuestID] = qp
	return nil
}
func (r *e2eQuestRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, qp := range r.active {
		if qp.ID == id {
			delete(r.active, k)
		}
	}
	return nil
}
func (r *e2eQuestRepo) RecordHistory(_ context.Context, h *domainquest.QuestHistory) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *h
	r.history = append(r.history, &cp)
	return nil
}
func (r *e2eQuestRepo) GetCompletedQuestIDs(_ context.Context, charID int64) ([]int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []int
	for _, h := range r.history {
		if h.CharacterID == charID {
			out = append(out, h.QuestID)
		}
	}
	return out, nil
}
func (r *e2eQuestRepo) GetCompletedQuestIDsWithDate(_ context.Context, charID int64) (map[int]time.Time, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[int]time.Time)
	for _, h := range r.history {
		if h.CharacterID == charID {
			out[h.QuestID] = h.CompletedAt
		}
	}
	return out, nil
}

type e2eFeatureRepo struct {
	states map[int64]map[string]*domainfeature.CharacterFeatureState
}

func (r *e2eFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *e2eFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *e2eFeatureRepo) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states[charID] {
		out = append(out, st)
	}
	return out, nil
}
func (r *e2eFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.states[st.CharacterID] == nil {
		r.states[st.CharacterID] = make(map[string]*domainfeature.CharacterFeatureState)
	}
	r.states[st.CharacterID][st.FeatureKey] = st
	return nil
}
func (r *e2eFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *e2eFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *e2eFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *e2eFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type e2ePetRepo struct {
	domainpet.Repository
	pets   []*domainpet.Pet
	nextID int64
}

func (r *e2ePetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return r.pets, nil
}
func (r *e2ePetRepo) FindActiveByCharacter(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (r *e2ePetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	for _, p := range r.pets {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, nil
}
func (r *e2ePetRepo) Delete(_ context.Context, id int64) error {
	var kept []*domainpet.Pet
	for _, p := range r.pets {
		if p.ID != id {
			kept = append(kept, p)
		}
	}
	r.pets = kept
	return nil
}

type e2eBattleLogRepo struct {
	combatdomain.BattleLogRepository
}

func (e2eBattleLogRepo) Save(context.Context, *combatdomain.Battle) error { return nil }
func (e2eBattleLogRepo) CreateInitial(context.Context, *combatdomain.Battle) (int64, error) {
	return 1, nil
}
