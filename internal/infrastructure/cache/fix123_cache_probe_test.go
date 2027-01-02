// Review probe: deletes and updates of rows that are already gone from the DB, and re-accepting a quest during a save.
package cache

import (
	"context"
	"testing"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

type strictItemRepo struct {
	*copyItemRepo
}

func (r *strictItemRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rows[id]; !ok {
		return pkgerrors.ErrItemNotFound
	}
	delete(r.rows, id)
	return nil
}

func (r *strictItemRepo) UpdateStack(_ context.Context, id int64, n int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.rows[id]
	if !ok {
		return pkgerrors.ErrItemNotFound
	}
	it.StackCount = n
	r.rows[id] = it
	return nil
}

func probeItems(t *testing.T) (*PlayerCache, *strictItemRepo, *CachedItemRepository) {
	c, cr, _, _, _, _ := newTestPlayerCache(t)
	cr.characters[1] = &character.Character{ID: 1, Name: "T"}
	r := &strictItemRepo{&copyItemRepo{mockItemRepo: newMockItemRepo(), rows: map[int64]item.Item{
		900000001: {ID: 900000001, CharacterID: 1, TemplateID: 5834, StackCount: 3, SlotType: item.SlotTypeBag},
	}}}
	c.itemRepo = r
	if _, err := c.LoadPlayer(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	return c, r, NewCachedItemRepository(c, r)
}

func TestProbeDeletedItemIsGone(t *testing.T) {
	_, _, repo := probeItems(t)
	ctx := context.Background()
	if err := repo.Delete(ctx, 900000001); err != nil {
		t.Fatal(err)
	}
	if it, err := repo.FindByID(ctx, 900000001); it != nil || err == nil {
		t.Errorf("deleted item is still readable: %+v", it)
	}
	if err := repo.UpdateStack(ctx, 900000001, 2); err == nil {
		t.Errorf("deleted item still accepts UpdateStack")
	}
	if err := repo.Delete(ctx, 900000001); err == nil {
		t.Errorf("deleted item can be deleted again")
	}
}

func TestProbeRowAlreadyGoneDoesNotBlockEviction(t *testing.T) {
	c, r, repo := probeItems(t)
	ctx := context.Background()
	if err := repo.Delete(ctx, 900000001); err != nil {
		t.Fatal(err)
	}
	delete(r.rows, 900000001)
	for i := 0; i < 3; i++ {
		t.Logf("SaveAndEvict #%d err=%v cached=%v", i+1, c.SaveAndEvict(ctx, 1), c.HasPlayer(1))
	}
	if c.HasPlayer(1) {
		t.Errorf("session is stuck in memory")
	}
}
