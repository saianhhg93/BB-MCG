// FIX_123 crafting rollback test: Ledger.Take consumes a full material stack through CachedItemRepository
// backed by a unique-slot DB mock; Ledger.Undo must flush and reclaim the original slot so the player gets
// back the exact material count without duplicates or loss.
package item

import (
	"context"
	"errors"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/infrastructure/cache"
	"mcgame-server/internal/testsupport/memrepo"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type fix123NoopQuests struct{ domainquest.Repository }

func (fix123NoopQuests) FindAllByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}

type uniqueSlotItemRepo struct {
	mu     sync.Mutex
	nextID int64
	rows   map[int64]*domainitem.Item
}

func newUniqueSlotItemRepo(items ...*domainitem.Item) *uniqueSlotItemRepo {
	r := &uniqueSlotItemRepo{nextID: 1000, rows: make(map[int64]*domainitem.Item)}
	for _, it := range items {
		r.rows[it.ID] = it.Clone()
	}
	return r
}

func (r *uniqueSlotItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if it, ok := r.rows[id]; ok {
		return it.Clone(), nil
	}
	return nil, pkgerrors.ErrItemNotFound
}

func (r *uniqueSlotItemRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainitem.Item
	for _, it := range r.rows {
		if it.CharacterID == charID {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}

func (r *uniqueSlotItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainitem.Item
	for _, it := range r.rows {
		if it.CharacterID == charID && it.SlotType == st {
			out = append(out, it.Clone())
		}
	}
	return out, nil
}

func (r *uniqueSlotItemRepo) FindBySlot(_ context.Context, charID int64, st domainitem.SlotType, idx int) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, it := range r.rows {
		if it.CharacterID == charID && it.SlotType == st && it.SlotIndex == idx {
			return it.Clone(), nil
		}
	}
	return nil, pkgerrors.ErrItemNotFound
}

func (r *uniqueSlotItemRepo) FindEquipped(ctx context.Context, charID int64) ([]*domainitem.Item, error) {
	return r.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeEquipped)
}

func (r *uniqueSlotItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.rows {
		if existing.CharacterID == it.CharacterID && existing.SlotType == it.SlotType && existing.SlotIndex == it.SlotIndex {
			return errors.New("ERROR: duplicate key value violates unique constraint (SQLSTATE 23505)")
		}
	}
	r.nextID++
	it.ID = r.nextID
	r.rows[it.ID] = it.Clone()
	return nil
}

func (r *uniqueSlotItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rows[it.ID]; !ok {
		return pkgerrors.ErrItemNotFound
	}
	r.rows[it.ID] = it.Clone()
	return nil
}

func (r *uniqueSlotItemRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.rows[id]; !ok {
		return pkgerrors.ErrItemNotFound
	}
	delete(r.rows, id)
	return nil
}

func (r *uniqueSlotItemRepo) DeleteByCharacterID(context.Context, int64) error { return nil }

func (r *uniqueSlotItemRepo) MoveItem(_ context.Context, id int64, st domainitem.SlotType, idx int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.rows[id]
	if !ok {
		return pkgerrors.ErrItemNotFound
	}
	it.MoveTo(st, idx)
	return nil
}

func (r *uniqueSlotItemRepo) UpdateStack(_ context.Context, id int64, stack int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.rows[id]
	if !ok {
		return pkgerrors.ErrItemNotFound
	}
	it.StackCount = stack
	return nil
}

func (r *uniqueSlotItemRepo) FindFirstEmptySlot(ctx context.Context, charID int64, st domainitem.SlotType, maxSlots int) (int, error) {
	items, _ := r.FindByCharacterAndSlotType(ctx, charID, st)
	used := map[int]bool{}
	for _, it := range items {
		used[it.SlotIndex] = true
	}
	for i := 0; i < maxSlots; i++ {
		if !used[i] {
			return i, nil
		}
	}
	return -1, pkgerrors.ErrInventoryFull
}

func (r *uniqueSlotItemRepo) CountBySlotType(ctx context.Context, charID int64, st domainitem.SlotType) (int, error) {
	items, err := r.FindByCharacterAndSlotType(ctx, charID, st)
	return len(items), err
}

func TestFIX123_LedgerUndoRestoresFullyConsumedMaterialAtOriginalSlot(t *testing.T) {
	ctx := context.Background()
	char := &domainchar.Character{ID: 1, Name: "Crafter", Level: 80, BagSlots: 60}
	mat := &domainitem.Item{
		ID:          500,
		CharacterID: 1,
		TemplateID:  3001,
		ItemType:    domainitem.ItemTypeMaterial,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   7,
		StackCount:  5,
	}
	dbRepo := newUniqueSlotItemRepo(mat)
	pc := cache.NewPlayerCache(memrepo.NewCharacters(char), dbRepo, memrepo.NewSkills(1), memrepo.NewPets(), fix123NoopQuests{}, nil, zap.NewNop())
	if _, err := pc.LoadPlayer(ctx, 1); err != nil {
		t.Fatal(err)
	}
	cachedItems := cache.NewCachedItemRepository(pc, dbRepo)
	svc := NewService(cachedItems, zap.NewNop())

	ledger := svc.OpenLedger(1)
	if err := ledger.Take(ctx, 500, 5); err != nil {
		t.Fatalf("Ledger.Take failed: %v", err)
	}
	if err := ledger.Undo(ctx); err != nil {
		t.Fatalf("Ledger.Undo failed: %v", err)
	}
	if err := pc.SaveAndEvict(ctx, 1); err != nil {
		t.Fatalf("SaveAndEvict failed: %v", err)
	}

	items, err := dbRepo.FindByCharacterID(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, it := range items {
		if it.TemplateID == 3001 {
			total += it.StackCount
			if it.SlotIndex != 7 {
				t.Fatalf("restored material slot=%d, want original slot 7", it.SlotIndex)
			}
		}
	}
	if total != 5 || len(items) != 1 {
		t.Fatalf("expected exactly 1 stack of 5 restored, got count=%d total=%d items=%+v", len(items), total, items)
	}
}
