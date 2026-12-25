// Unit tests for bank transfers, bank sorting, and temporary bag item claims.
package item

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type bankTestCharRepo struct {
	chars map[int64]*domainchar.Character
}

func newBankTestCharRepo(chars ...*domainchar.Character) *bankTestCharRepo {
	m := make(map[int64]*domainchar.Character, len(chars))
	for _, c := range chars {
		cp := *c
		m[c.ID] = &cp
	}
	return &bankTestCharRepo{chars: m}
}

func (r *bankTestCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	c, ok := r.chars[id]
	if !ok {
		return nil, nil
	}
	cp := *c
	return &cp, nil
}
func (r *bankTestCharRepo) FindByAccountID(_ context.Context, _ uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *bankTestCharRepo) FindByMapID(_ context.Context, _ int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *bankTestCharRepo) FindByName(_ context.Context, _ string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *bankTestCharRepo) Create(_ context.Context, _ *domainchar.Character) error { return nil }
func (r *bankTestCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	cp := *c
	r.chars[c.ID] = &cp
	return nil
}
func (r *bankTestCharRepo) Delete(_ context.Context, _ int64) error                { return nil }
func (r *bankTestCharRepo) ExistsByName(_ context.Context, _ string) (bool, error) { return false, nil }
func (r *bankTestCharRepo) UpdatePosition(_ context.Context, _ int64, _ domainchar.Position) error {
	return nil
}
func (r *bankTestCharRepo) UpdateStats(_ context.Context, _ int64, _, _, _ int) error { return nil }
func (r *bankTestCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type bankTestGDRepo struct {
	tables map[string][]json.RawMessage
}

func (r *bankTestGDRepo) GetByTableAndID(_ context.Context, _ string, _ int) (json.RawMessage, error) {
	return nil, errors.New("na")
}
func (r *bankTestGDRepo) GetAllByTable(_ context.Context, t string) ([]json.RawMessage, error) {
	return r.tables[t], nil
}
func (r *bankTestGDRepo) Upsert(_ context.Context, _ string, _ int, _ json.RawMessage) error {
	return nil
}
func (r *bankTestGDRepo) UpsertBatch(_ context.Context, _ string, _ []gamedata.Record) error {
	return nil
}
func (r *bankTestGDRepo) DeleteByTableAndID(_ context.Context, _ string, _ int) error { return nil }
func (r *bankTestGDRepo) DeleteAllByTable(_ context.Context, _ string) error          { return nil }
func (r *bankTestGDRepo) CountByTable(_ context.Context, _ string) (int, error)       { return 0, nil }
func (r *bankTestGDRepo) GetTableNames(_ context.Context) ([]string, error) {
	return []string{models.TableItemTemplate}, nil
}

func TestMoveBetweenBagAndBank(t *testing.T) {
	ctx := context.Background()
	repo := newItemServiceTestRepo()
	charRepo := newBankTestCharRepo(&domainchar.Character{ID: 1, BagSlots: 30, BankSlots: 2})
	svc := NewService(repo, zap.NewNop())
	svc.SetCharacterRepository(charRepo)

	it := &domainitem.Item{
		CharacterID: 1,
		TemplateID:  1001,
		ItemType:    domainitem.ItemTypeMaterial,
		SlotType:    domainitem.SlotTypeBag,
		SlotIndex:   3,
		StackCount:  5,
	}
	_ = repo.Create(ctx, it)

	toBank, err := svc.MoveBetweenBagAndBank(ctx, 1, it.CalculateSID(), int(domainitem.SlotTypeBank))
	if err != nil {
		t.Fatalf("MoveBetweenBagAndBank to bank failed: %v", err)
	}
	if toBank.Item.SlotType != domainitem.SlotTypeBank || toBank.Item.SlotIndex != 0 {
		t.Fatalf("unexpected bank slot: type=%d idx=%d", toBank.Item.SlotType, toBank.Item.SlotIndex)
	}

	toBag, err := svc.MoveBetweenBagAndBank(ctx, 1, toBank.NewSID, int(domainitem.SlotTypeBag))
	if err != nil {
		t.Fatalf("MoveBetweenBagAndBank to bag failed: %v", err)
	}
	if toBag.Item.SlotType != domainitem.SlotTypeBag || toBag.Item.SlotIndex != 0 {
		t.Fatalf("unexpected bag slot: type=%d idx=%d", toBag.Item.SlotType, toBag.Item.SlotIndex)
	}
}

func TestSortBank(t *testing.T) {
	ctx := context.Background()
	repo := newItemServiceTestRepo()
	gd := gamedata.NewManager(&bankTestGDRepo{
		tables: map[string][]json.RawMessage{
			models.TableItemTemplate: {
				json.RawMessage(`{"id":2001,"name":"Herb","type":3,"stack_max":99}`),
				json.RawMessage(`{"id":1005,"name":"Ore","type":3,"stack_max":99}`),
			},
		},
	}, zap.NewNop())
	if err := gd.LoadAll(ctx); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(gd)

	_ = repo.Create(ctx, &domainitem.Item{
		CharacterID: 1, TemplateID: 2001, ItemType: domainitem.ItemTypeMaterial,
		SlotType: domainitem.SlotTypeBank, SlotIndex: 5, StackCount: 3,
	})
	_ = repo.Create(ctx, &domainitem.Item{
		CharacterID: 1, TemplateID: 2001, ItemType: domainitem.ItemTypeMaterial,
		SlotType: domainitem.SlotTypeBank, SlotIndex: 1, StackCount: 4,
	})
	_ = repo.Create(ctx, &domainitem.Item{
		CharacterID: 1, TemplateID: 1005, ItemType: domainitem.ItemTypeMaterial,
		SlotType: domainitem.SlotTypeBank, SlotIndex: 8, StackCount: 2,
	})

	sorted, err := svc.SortBank(ctx, 1)
	if err != nil {
		t.Fatalf("SortBank failed: %v", err)
	}
	if len(sorted) != 2 {
		t.Fatalf("sorted item count = %d, want 2 after merge", len(sorted))
	}
	if sorted[0].SlotIndex != 0 || sorted[1].SlotIndex != 1 {
		t.Fatalf("expected compacted indices 0,1; got %d,%d", sorted[0].SlotIndex, sorted[1].SlotIndex)
	}
	if sorted[0].TemplateID != 1005 || sorted[1].StackCount != 7 {
		t.Fatalf("unexpected sorted result: %+v, %+v", sorted[0], sorted[1])
	}
}

func TestMoveTempItemsToBag(t *testing.T) {
	ctx := context.Background()
	repo := newItemServiceTestRepo()
	charRepo := newBankTestCharRepo(&domainchar.Character{ID: 1, BagSlots: 10})
	svc := NewService(repo, zap.NewNop())
	svc.SetCharacterRepository(charRepo)

	_ = repo.Create(ctx, &domainitem.Item{
		CharacterID: 1, TemplateID: 3001, ItemType: domainitem.ItemTypeMaterial,
		SlotType: domainitem.SlotTypeTempBag, SlotIndex: 2, StackCount: 1,
	})
	_ = repo.Create(ctx, &domainitem.Item{
		CharacterID: 1, TemplateID: 3002, ItemType: domainitem.ItemTypeMaterial,
		SlotType: domainitem.SlotTypeTempBag, SlotIndex: 1, StackCount: 1,
	})
	_ = repo.Create(ctx, &domainitem.Item{
		CharacterID: 1, TemplateID: 3003, ItemType: domainitem.ItemTypeMaterial,
		SlotType: domainitem.SlotTypeTempBag, SlotIndex: 101, StackCount: 1,
	})

	single, err := svc.MoveTempItemToBag(ctx, 1, 2)
	if err != nil || single.Item.SlotType != domainitem.SlotTypeBag {
		t.Fatalf("MoveTempItemToBag failed: res=%+v err=%v", single, err)
	}

	moved, err := svc.MoveAllTempItemsToBag(ctx, 1)
	if err != nil {
		t.Fatalf("MoveAllTempItemsToBag failed: %v", err)
	}
	if len(moved) != 1 || moved[0].Item.TemplateID != 3002 {
		t.Fatalf("expected only remaining normal temp item moved, got %+v", moved)
	}

	mxLeft, _ := repo.FindBySlot(ctx, 1, domainitem.SlotTypeTempBag, 101)
	if mxLeft == nil {
		t.Fatalf("expected mx temp item (>= 100) to remain untouched")
	}
}
