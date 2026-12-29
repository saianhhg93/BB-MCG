// Researcher XX (NPC 377) builds Dê Con II out of the four parts and one Quy Nguyên Đơn, as quest 3620 describes. Clients never show that
// quest, so it runs as a menu. Parts drop into the quest bag and may be moved to the ordinary bag, so both are searched.
package warspace

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	ResearcherNPC = 377
	ResearcherMap = 9
	PillID        = 1526
	PetID         = 728
	PetQuality    = 13
)

type Pets interface {
	HasPetCapacity(ctx context.Context, charID int64, incoming int) (bool, error)
	ContractPetsWithQuality(ctx context.Context, charID int64, templateIDs []int, quality int) ([]*domainpet.Pet, error)
}

type Workshop struct {
	Items *appitem.Service
	Pets  Pets
	Name  func(itemID int) string
}

func ingredients() []int { return append(dungeonrun.WarSpacePartIDs[:], PillID) }

func (w *Workshop) stock(ctx context.Context, charID int64) (map[int]*domainitem.Item, error) {
	items, err := w.Items.GetAllItems(ctx, charID)
	if err != nil {
		return nil, err
	}
	found := map[int]*domainitem.Item{}
	for _, it := range items {
		if it != nil && it.StackCount > 0 && (it.SlotType == domainitem.SlotTypeBag || it.SlotType == domainitem.SlotTypeQuestBag) {
			found[it.TemplateID] = it
		}
	}
	return found, nil
}

func (w *Workshop) HoldsPart(ctx context.Context, charID int64) bool {
	found, err := w.stock(ctx, charID)
	if err != nil {
		return false
	}
	for _, id := range dungeonrun.WarSpacePartIDs {
		if found[id] != nil {
			return true
		}
	}
	return false
}

func (w *Workshop) Assemble(ctx context.Context, charID int64) (*domainpet.Pet, *appitem.Ledger, error) {
	defer w.Items.LockCharacter(charID)()
	found, err := w.stock(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	var missing []string
	for _, id := range ingredients() {
		if found[id] == nil {
			missing = append(missing, "["+w.Name(id)+"]")
		}
	}
	if len(missing) > 0 {
		return nil, nil, appitem.Refusal(fmt.Sprintf("Còn thiếu: %s.", strings.Join(missing, ", ")))
	}
	room, err := w.Pets.HasPetCapacity(ctx, charID, 1)
	if err != nil {
		return nil, nil, err
	}
	if !room {
		return nil, nil, appitem.Refusal("Túi pet đã đầy, hãy chừa một ô trống rồi quay lại.")
	}
	ledger := w.Items.OpenLedger(charID)
	for _, id := range ingredients() {
		if err := ledger.Take(ctx, found[id].ID, 1); err != nil {
			return nil, ledger, errors.Join(err, ledger.Undo(ctx))
		}
	}
	pets, err := w.Pets.ContractPetsWithQuality(ctx, charID, []int{PetID}, PetQuality)
	if err == nil && len(pets) == 0 {
		err = pkgerrors.ErrSystemError
	}
	if err != nil {
		return nil, ledger, errors.Join(err, ledger.Undo(ctx))
	}
	return pets[0], ledger, nil
}
