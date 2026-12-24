// FIX_45: pet special view activation tells the player why it failed, and parallel requests spend five cards once.
package pet

import (
	"context"
	"strings"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func newPSVWorld(cards, petTemplate int) (*Service, *petEquipmentItemRepo) {
	char := character.NewCharacter(uuid.New(), "psv", 1, 0)
	char.ID = 10
	pets := &psvTestPetRepo{pets: map[int64]*domainpet.Pet{501: {ID: 501, CharacterID: 10, TemplateID: petTemplate, Property: map[string]interface{}{}}}}
	items := &petEquipmentItemRepo{items: map[int64]*domainitem.Item{801: {ID: 801, CharacterID: 10, TemplateID: psvCardItemTID,
		ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, StackCount: cards}}}
	svc := NewService(pets, zap.NewNop())
	svc.SetCharacterRepository(&petGuardCharacterRepo{characters: map[int64]*character.Character{10: char}})
	svc.SetItemRepository(items)
	svc.SetItemService(appitem.NewService(items, zap.NewNop()))
	return svc, items
}

func TestFix45_PSVFailuresKeepCardsAndExplain(t *testing.T) {
	for _, tc := range []struct {
		cards, pet int
		text       string
	}{{4, 2277, "Cần 5 Thẻ"}, {9, 1, "không có dị tướng"}} {
		svc, items := newPSVWorld(tc.cards, tc.pet)
		_, err := svc.ActivatePSV(context.Background(), 10, 501, tc.pet)
		if err == nil || !strings.Contains(PetOperationMessage(err, ""), tc.text) || items.items[801].StackCount != tc.cards {
			t.Fatalf("%+v: err %v, cards %d", tc, err, items.items[801].StackCount)
		}
	}
}

func TestFix45_ParallelPSVSpendsFiveCards(t *testing.T) {
	svc, items := newPSVWorld(20, 2277)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = svc.ActivatePSV(context.Background(), 10, 501, 2277)
		}()
	}
	wg.Wait()
	if left := items.items[801].StackCount; left != 15 {
		t.Fatalf("%d cards left, want 15", left)
	}
}
