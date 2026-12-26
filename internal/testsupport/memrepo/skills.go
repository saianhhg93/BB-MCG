// Character skills of the in-memory test repositories.
package memrepo

import (
	"context"
	"slices"
	"sync"

	domainskill "mcgame-server/internal/domain/skill"
	pkgerrors "mcgame-server/pkg/errors"
)

type Skills struct {
	domainskill.Repository
	mu     sync.Mutex
	nextID int64
	rows   []domainskill.CharacterSkill
}

func NewSkills(charID int64, skillIDs ...int) *Skills {
	r := &Skills{}
	for _, id := range skillIDs {
		_ = r.Create(context.Background(), domainskill.NewCharacterSkill(charID, id))
	}
	return r
}

func (r *Skills) IDs(charID int64) []int {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []int{}
	for _, row := range r.rows {
		if row.CharacterID == charID {
			out = append(out, row.SkillID)
		}
	}
	slices.Sort(out)
	return out
}

func (r *Skills) FindByCharacterID(_ context.Context, charID int64) ([]*domainskill.CharacterSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainskill.CharacterSkill
	for _, row := range r.rows {
		if row.CharacterID == charID {
			cp := row
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *Skills) FindByCharacterAndSkill(ctx context.Context, charID int64, skillID int) (*domainskill.CharacterSkill, error) {
	rows, _ := r.FindByCharacterID(ctx, charID)
	for _, row := range rows {
		if row.SkillID == skillID {
			return row, nil
		}
	}
	return nil, pkgerrors.ErrNotFound
}

func (r *Skills) HasSkill(ctx context.Context, charID int64, skillID int) (bool, error) {
	_, err := r.FindByCharacterAndSkill(ctx, charID, skillID)
	return err == nil, nil
}

func (r *Skills) Create(_ context.Context, sk *domainskill.CharacterSkill) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	sk.ID = r.nextID
	r.rows = append(r.rows, *sk)
	return nil
}

func (r *Skills) Update(_ context.Context, sk *domainskill.CharacterSkill) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.rows {
		if r.rows[i].ID == sk.ID {
			r.rows[i] = *sk
			return nil
		}
	}
	return pkgerrors.ErrNotFound
}

func (r *Skills) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rows = slices.DeleteFunc(r.rows, func(row domainskill.CharacterSkill) bool { return row.ID == id })
	return nil
}
