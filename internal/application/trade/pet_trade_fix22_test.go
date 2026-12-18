// Unit tests for FIX_22 Pet trading validation, ownership transfer, capacity checks, and rollback.
package trade

import (
	"context"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type memTradePetRepo struct {
	mu   sync.Mutex
	pets map[int64]*domainpet.Pet
}

func (r *memTradePetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.pets[id]
	if p == nil {
		return nil, pkgerrors.ErrNotFound
	}
	return p.Clone(), nil
}

func (r *memTradePetRepo) Count(_ context.Context, charID int64) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cnt := 0
	for _, p := range r.pets {
		if p != nil && p.CharacterID == charID {
			cnt++
		}
	}
	return cnt, nil
}

func (r *memTradePetRepo) TransferOwner(_ context.Context, petID, fromCharID, toCharID int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.pets[petID]
	if p == nil || p.CharacterID != fromCharID {
		return false, nil
	}
	p.CharacterID = toCharID
	p.IsFollowing = false
	p.IsMounting = false
	return true, nil
}

func TestTradePet_SuccessAndGuards(t *testing.T) {
	ctx := context.Background()
	charRepo := newTradeCharacterRepo(
		&domainchar.Character{ID: 1, Name: "Alice", BagSlotNum: 10, PetMaxNum: 6},
		&domainchar.Character{ID: 2, Name: "Bob", BagSlotNum: 10, PetMaxNum: 6, Money: 1000},
	)
	petRepo := &memTradePetRepo{
		pets: map[int64]*domainpet.Pet{
			901: {ID: 901, CharacterID: 1, TemplateID: 1001, Name: "Fox"},
			902: {ID: 902, CharacterID: 1, TemplateID: 1002, Name: "Followed", IsFollowing: true},
		},
	}
	svc := NewService(charRepo, newTradeItemRepo(), petRepo, zap.NewNop())

	if _, err := svc.StartTrade(ctx, 1, 2); err != nil {
		t.Fatalf("StartTrade: %v", err)
	}
	if _, err := svc.LockTrade(ctx, 1, &LockInput{PetIDs: []int64{902}}); err == nil {
		t.Fatalf("expected following pet rejected at LockTrade")
	}
	if _, err := svc.LockTrade(ctx, 1, &LockInput{PetIDs: []int64{901}}); err != nil {
		t.Fatalf("LockTrade(1) pet 901 failed: %v", err)
	}
	if _, err := svc.LockTrade(ctx, 2, &LockInput{Money: 500}); err != nil {
		t.Fatalf("LockTrade(2) failed: %v", err)
	}
	_ = charRepo.Update(ctx, &domainchar.Character{ID: 1, Name: "Alice", BagSlotNum: 10, PetMaxNum: 6})
	_ = charRepo.Update(ctx, &domainchar.Character{ID: 2, Name: "Bob", BagSlotNum: 10, PetMaxNum: 6, Money: 1000})

	if _, err := svc.ConfirmTrade(ctx, 1); err != nil {
		t.Fatalf("ConfirmTrade(1): %v", err)
	}
	res, err := svc.ConfirmTrade(ctx, 2)
	if err != nil || !res.Completed || res.Failed {
		t.Fatalf("ConfirmTrade(2) failed: res=%+v err=%v", res, err)
	}
	if petRepo.pets[901].CharacterID != 2 {
		t.Fatalf("expected pet 901 owner=2 after trade, got %d", petRepo.pets[901].CharacterID)
	}
	if len(res.RemovedPetsByCharacter[1]) != 1 || len(res.AddedPetsByCharacter[2]) != 1 {
		t.Fatalf("expected removed[1] & added[2] pet deltas, got removed=%+v added=%+v", res.RemovedPetsByCharacter, res.AddedPetsByCharacter)
	}
}
