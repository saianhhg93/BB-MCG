// Characters and JSON feature states of the in-memory test repositories. Feature states go through encoding/json, so
// reading one back is the same as reading it after a relog.
package memrepo

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type Characters struct {
	domainchar.Repository
	failer
	mu   sync.Mutex
	rows map[int64]*domainchar.Character
}

func NewCharacters(chars ...*domainchar.Character) *Characters {
	r := &Characters{rows: map[int64]*domainchar.Character{}}
	for _, char := range chars {
		r.rows[char.ID] = char.Clone()
	}
	return r
}

func (r *Characters) Get(id int64) *domainchar.Character {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.rows[id].Clone()
}

func (r *Characters) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.Get(id), nil
}

func (r *Characters) GetByID(ctx context.Context, id int64) (*domainchar.Character, error) {
	return r.FindByID(ctx, id)
}

func (r *Characters) Update(_ context.Context, char *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	r.rows[char.ID] = char.Clone()
	return nil
}

func (r *Characters) SetMaxVigor(_ context.Context, id int64, maxVigor int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	if c, ok := r.rows[id]; ok && c != nil {
		c.MaxVigor = maxVigor
	}
	return nil
}

type Features struct {
	domainfeature.Repository
	failer
	mu   sync.Mutex
	rows map[int64]map[string][]byte
}

func NewFeatures() *Features {
	return &Features{rows: map[int64]map[string][]byte{}}
}

func (r *Features) ListCharacterFeatureStates(_ context.Context, charID int64) ([]*domainfeature.CharacterFeatureState, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainfeature.CharacterFeatureState, 0, len(r.rows[charID]))
	for key, raw := range r.rows[charID] {
		state := map[string]interface{}{}
		if err := json.Unmarshal(raw, &state); err != nil {
			return nil, err
		}
		out = append(out, &domainfeature.CharacterFeatureState{CharacterID: charID, FeatureKey: key, State: state})
	}
	return out, nil
}

func (r *Features) UpsertCharacterFeatureState(_ context.Context, state *domainfeature.CharacterFeatureState) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.check(); err != nil {
		return err
	}
	raw, err := json.Marshal(state.State)
	if err != nil {
		return err
	}
	if r.rows[state.CharacterID] == nil {
		r.rows[state.CharacterID] = map[string][]byte{}
	}
	r.rows[state.CharacterID][state.FeatureKey] = raw
	return nil
}

func (r *Features) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}

func (r *Features) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}

func (r *Features) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}

func GameData(t testing.TB, tables map[string][]string) *gamedata.Manager {
	t.Helper()
	data := gamedata.NewManager(nil, zap.NewNop())
	for table, rows := range tables {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			raw = append(raw, json.RawMessage(row))
		}
		if err := data.GetCache().LoadTable(table, raw); err != nil {
			t.Fatal(err)
		}
	}
	return data
}
