// Long buffs of the in-memory test repositories; one row per character and buff id, as in the database.
package memrepo

import (
	"context"
	"sort"
	"sync"
	"time"

	domainbuff "mcgame-server/internal/domain/buff"
)

type Buffs struct {
	mu     sync.Mutex
	nextID int64
	rows   map[int64]domainbuff.Buff
}

func NewBuffs() *Buffs {
	return &Buffs{rows: map[int64]domainbuff.Buff{}}
}

func (r *Buffs) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.rows)
}

func (r *Buffs) ListByCharacter(_ context.Context, charID int64) ([]*domainbuff.Buff, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainbuff.Buff, 0, len(r.rows))
	for _, b := range r.rows {
		if b.CharacterID == charID {
			cp := b
			out = append(out, &cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *Buffs) GetByID(_ context.Context, id int64) (*domainbuff.Buff, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if b, ok := r.rows[id]; ok {
		return &b, nil
	}
	return nil, nil
}

func (r *Buffs) Upsert(_ context.Context, b *domainbuff.Buff) (*domainbuff.Buff, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored := *b
	stored.ID = 0
	for id, old := range r.rows {
		if old.CharacterID == b.CharacterID && old.BuffID == b.BuffID {
			stored.ID = id
		}
	}
	if stored.ID == 0 {
		r.nextID++
		stored.ID = r.nextID
	}
	r.rows[stored.ID] = stored
	return &stored, nil
}

func (r *Buffs) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.rows, id)
	return nil
}

func (r *Buffs) DeleteExpired(_ context.Context, charID int64, now time.Time) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	removed := int64(0)
	for id, b := range r.rows {
		if b.CharacterID == charID && b.IsExpired(now) {
			delete(r.rows, id)
			removed++
		}
	}
	return removed, nil
}
