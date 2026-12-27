// Per-character locked state store backed by player.character_stat_features.
// Propagates read/write errors so failed DB loads can never overwrite saved progress.
package stagerun

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"

	domainfeature "mcgame-server/internal/domain/statfeature"
)

type StateStore struct {
	repo  domainfeature.Repository
	mu    sync.Mutex
	locks map[int64]*sync.Mutex
}

func NewStateStore(repo domainfeature.Repository) *StateStore {
	return &StateStore{
		repo:  repo,
		locks: make(map[int64]*sync.Mutex),
	}
}

func (s *StateStore) charLock(charID int64) *sync.Mutex {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.locks[charID]
	if l == nil {
		l = &sync.Mutex{}
		s.locks[charID] = l
	}
	return l
}

func (s *StateStore) WithLock(charID int64, fn func() error) error {
	l := s.charLock(charID)
	l.Lock()
	defer l.Unlock()
	return fn()
}

func (s *StateStore) Load(ctx context.Context, charID int64, featureKey string) (map[string]interface{}, error) {
	if s == nil || s.repo == nil {
		return nil, fmt.Errorf("stage state store repository is nil")
	}
	if charID <= 0 {
		return nil, fmt.Errorf("invalid character id %d", charID)
	}
	states, err := s.repo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, err
	}
	for _, st := range states {
		if st != nil && st.FeatureKey == featureKey {
			return CloneMap(st.State), nil
		}
	}
	return make(map[string]interface{}), nil
}

func (s *StateStore) Save(ctx context.Context, charID int64, featureKey string, state map[string]interface{}) error {
	if s == nil || s.repo == nil {
		return fmt.Errorf("stage state store repository is nil")
	}
	if charID <= 0 {
		return fmt.Errorf("invalid character id %d", charID)
	}
	return s.repo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  featureKey,
		State:       CloneMap(state),
	})
}

func (s *StateStore) Update(ctx context.Context, charID int64, featureKey string, fn func(st map[string]interface{}) (bool, error)) (map[string]interface{}, error) {
	var out map[string]interface{}
	err := s.WithLock(charID, func() error {
		st, loadErr := s.Load(ctx, charID, featureKey)
		if loadErr != nil {
			return loadErr
		}
		dirty, fnErr := fn(st)
		if fnErr != nil {
			return fnErr
		}
		if dirty {
			if saveErr := s.Save(ctx, charID, featureKey, st); saveErr != nil {
				return saveErr
			}
		}
		out = CloneMap(st)
		return nil
	})
	return out, err
}

func (s *StateStore) UpdateWithRetry(ctx context.Context, charID int64, featureKey string, fn func(st map[string]interface{}) (bool, error)) (map[string]interface{}, error) {
	out, err := s.Update(ctx, charID, featureKey, fn)
	if err != nil {
		return s.Update(ctx, charID, featureKey, fn)
	}
	return out, nil
}

func CloneMap(src map[string]interface{}) map[string]interface{} {
	if src == nil {
		return make(map[string]interface{})
	}
	raw, err := json.Marshal(src)
	if err != nil {
		out := make(map[string]interface{}, len(src))
		for k, v := range src {
			out[k] = v
		}
		return out
	}
	var dst map[string]interface{}
	if err := json.Unmarshal(raw, &dst); err != nil || dst == nil {
		out := make(map[string]interface{}, len(src))
		for k, v := range src {
			out[k] = v
		}
		return out
	}
	return dst
}

func ReadInt(m map[string]interface{}, key string, def int) int {
	if m == nil {
		return def
	}
	switch v := m[key].(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	case float64:
		return int(v)
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return int(n)
		}
	case string:
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func ReadInt64(m map[string]interface{}, key string, def int64) int64 {
	if m == nil {
		return def
	}
	switch v := m[key].(type) {
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case int64:
		return v
	case float64:
		return int64(v)
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n
		}
	case string:
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return def
}

func ReadString(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	s, _ := m[key].(string)
	return s
}

func ReadStrMap(m map[string]interface{}, key string) map[string]interface{} {
	if m == nil {
		return make(map[string]interface{})
	}
	if sub, ok := m[key].(map[string]interface{}); ok && sub != nil {
		return CloneMap(sub)
	}
	return make(map[string]interface{})
}
