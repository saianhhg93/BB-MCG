// Shared helpers for pet upgrade operations: per-character locking, player-facing failure reasons,
// bag material lookup/consumption, and the client state of an item after an operation.
package pet

import (
	"context"
	"errors"
	"sort"
	"sync"

	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

type ActiveBuffChecker interface {
	HasActiveBuff(ctx context.Context, charID int64, buffID int) bool
}

type PetMaterialUse struct {
	ItemID    int64
	SID       int
	Remaining int
}

type PetOperationError struct {
	Message string
	cause   error
}

func (e *PetOperationError) Error() string { return e.Message }

func (e *PetOperationError) Unwrap() error { return e.cause }

func newPetOperationError(message string, cause error) error {
	return &PetOperationError{Message: message, cause: cause}
}

func PetOperationMessage(err error, fallback string) string {
	var opErr *PetOperationError
	if errors.As(err, &opErr) && opErr.Message != "" {
		return opErr.Message
	}
	if pkgerrors.Is(err, pkgerrors.ErrInventoryFull) {
		return "Túi đồ đã đầy!"
	}
	return fallback
}

func (s *Service) SetActiveBuffChecker(checker ActiveBuffChecker) {
	s.buffChecker = checker
}

func (s *Service) lockPetUpgrade(charID int64) func() {
	v, _ := s.upgradeLocks.LoadOrStore(charID, &sync.Mutex{})
	mu := v.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) findOwnedBagItem(ctx context.Context, charID, itemID int64) (*domainitem.Item, error) {
	it, err := s.itemRepo.FindByID(ctx, itemID)
	if err != nil {
		return nil, err
	}
	if it == nil || it.CharacterID != charID {
		return nil, pkgerrors.ErrItemNotOwned
	}
	if it.SlotType != domainitem.SlotTypeBag || it.StackCount <= 0 {
		return nil, pkgerrors.ErrItemNotFound
	}
	if it.Guarded() {
		return nil, newPetOperationError(pkgerrors.ErrItemGuarded.Error(), pkgerrors.ErrItemGuarded)
	}
	return it, nil
}

func (s *Service) consumeBagStack(ctx context.Context, it *domainitem.Item, count int) (PetMaterialUse, error) {
	use := PetMaterialUse{ItemID: it.ID, SID: it.CalculateSID(), Remaining: it.StackCount - count}
	if count <= 0 || use.Remaining < 0 {
		return PetMaterialUse{}, pkgerrors.ErrInsufficientItems
	}
	if it.Guarded() {
		return PetMaterialUse{}, pkgerrors.ErrItemGuarded
	}
	if use.Remaining == 0 {
		return use, s.itemRepo.Delete(ctx, it.ID)
	}
	return use, s.itemRepo.UpdateStack(ctx, it.ID, use.Remaining)
}

func (s *Service) consumeBagTemplate(ctx context.Context, charID int64, templateID, count int) ([]PetMaterialUse, error) {
	items, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, domainitem.SlotTypeBag)
	if err != nil {
		return nil, err
	}
	stacks := make([]*domainitem.Item, 0, len(items))
	total := 0
	for _, it := range items {
		if it != nil && it.TemplateID == templateID && it.StackCount > 0 && !it.Guarded() {
			stacks = append(stacks, it)
			total += it.StackCount
		}
	}
	if total < count {
		return nil, pkgerrors.ErrInsufficientItems
	}
	sort.Slice(stacks, func(i, j int) bool { return stacks[i].SlotIndex < stacks[j].SlotIndex })
	uses := make([]PetMaterialUse, 0, 1)
	for _, it := range stacks {
		if count <= 0 {
			break
		}
		take := min(count, it.StackCount)
		use, err := s.consumeBagStack(ctx, it, take)
		if err != nil {
			return uses, err
		}
		uses = append(uses, use)
		count -= take
	}
	return uses, nil
}

func (s *Service) ItemDTO(it *domainitem.Item) map[string]interface{} {
	return s.itemService.BuildClientItemDTO(it)
}

func (s *Service) ItemClientState(ctx context.Context, charID, itemID int64) (map[string]interface{}, PetMaterialUse, bool) {
	if s == nil || s.itemRepo == nil || s.itemService == nil {
		return nil, PetMaterialUse{}, false
	}
	it, err := s.itemRepo.FindByID(ctx, itemID)
	if err != nil || it == nil || it.CharacterID != charID || it.StackCount <= 0 && !it.IsEquipment() {
		return nil, PetMaterialUse{}, false
	}
	use := PetMaterialUse{ItemID: it.ID, SID: it.CalculateSID(), Remaining: it.StackCount}
	return s.itemService.BuildClientItemDTO(it), use, true
}

func (s *Service) ClientItemDTO(it *domainitem.Item) map[string]interface{} {
	return s.itemService.BuildClientItemDTO(it)
}
