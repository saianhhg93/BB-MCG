// FIX_47 regression tests: items used on a pet through useItem and useMultiItem, with the arguments each client sends
// (Flash numbers, H5 strings), must act on that pet, spend the stack and push the new values.
package item

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

type fix47Pets struct {
	*itemGiftTestPetService
	mu    sync.Mutex
	pets  map[int64]*domainpet.Pet
	saved int
}

func (s *fix47Pets) GetPetDetail(_ context.Context, charID, petID int64) (*domainpet.Pet, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if pet := s.pets[petID]; pet != nil && pet.CharacterID == charID {
		return pet, nil
	}
	return nil, errors.New("not found")
}

func (s *fix47Pets) GetActivePetForRecovery(ctx context.Context, charID int64) (*domainpet.Pet, error) {
	return s.GetPetDetail(ctx, charID, 11)
}

func (s *fix47Pets) Save(context.Context, *domainpet.Pet) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saved++
	return nil
}

type fix47Item struct {
	*fix43Bench
	out  *fix44Transport
	pets *fix47Pets
	ws   bool
}

func newFix47Item(t *testing.T, protocol string, id, useType, reqLevel, stack int) *fix47Item {
	t.Helper()
	pet := func(id, owner int64) *domainpet.Pet {
		return &domainpet.Pet{ID: id, CharacterID: owner, Level: 60, Life: 5000, MaxHP: 5000, CurrentHP: 1000, MaxMP: 4000, CurrentMP: 1000, Property: map[string]interface{}{}}
	}
	kind := 501
	if id == 7250 {
		kind = 550
	}
	tpl := models.ItemTemplateTemplate{ID: int64(id), Name: "Vật phẩm", Type: float64(kind), ReqLevel: float64(reqLevel), StackMax: 99}
	b := newFix43Bench(t, protocol, 0, stack, tpl, nil)
	tpl.UseType = float64(useType)
	b.load(models.TableItemTemplate, tpl)
	b.char.MaxHP, b.char.CurrentHP, b.char.MaxMP, b.char.CurrentMP = 9000, 10, 9000, 10
	w := &fix47Item{fix43Bench: b, ws: protocol == "ws", pets: &fix47Pets{
		itemGiftTestPetService: &itemGiftTestPetService{},
		pets:                   map[int64]*domainpet.Pet{10: pet(10, 1), 11: pet(11, 1), 12: pet(12, 2)},
	}}
	b.handler.itemService.SetPetService(w.pets)
	w.out = transportOf(b)
	return w
}

func (w *fix47Item) arg(value int64) interface{} {
	if w.ws {
		return strconv.FormatInt(value, 10)
	}
	return float64(value)
}

func (w *fix47Item) usePet(petID int64) {
	w.t.Helper()
	if _, err := w.handler.UseItem(w.ctx, []interface{}{w.arg(2), w.arg(petID), w.arg(fix43BoxItemID)}); err != nil {
		w.t.Fatalf("useItem: %v", err)
	}
}

func (w *fix47Item) useMany(petID int64, count int64) {
	w.t.Helper()
	_, _ = w.handler.UseMultiItem(w.ctx, []interface{}{w.arg(2), w.arg(petID), w.arg(fix43BoxItemID), w.arg(count)})
}

func (w *fix47Item) pushed(field, value string) bool {
	for _, args := range w.out.all("onUpdatePet") {
		if args[0] == float64(10) && args[1] == field && args[2] == value {
			return true
		}
	}
	return false
}

func TestFix47_PetPotionsHealThePet(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for id, hits := range map[int][2]bool{1136: {true, true}, 1137: {true, false}, 1138: {false, true}} {
			w := newFix47Item(t, protocol, id, 3, 1, 2)
			w.usePet(10)
			pet, other := w.pets.pets[10], w.pets.pets[11]
			if pet.CurrentHP > 1000 != hits[0] || pet.CurrentMP > 1000 != hits[1] {
				t.Fatalf("potion %d: hp %d mp %d, want changes %v", id, pet.CurrentHP, pet.CurrentMP, hits)
			}
			if w.boxLeft() != 1 || w.pets.saved != 1 || other.CurrentHP != 1000 || w.char.CurrentHP != 10 || w.char.CurrentMP != 10 {
				t.Fatalf("potion %d: %d left, %d saves, other pet %d, character %d", id, w.boxLeft(), w.pets.saved, other.CurrentHP, w.char.CurrentHP)
			}
			if !w.pushed("currentHp", strconv.Itoa(pet.CurrentHP)) || !w.pushed("currentMp", strconv.Itoa(pet.CurrentMP)) || len(w.out.all("onRefreshPetProp")) == 0 {
				t.Fatalf("potion %d: pushes %v", id, w.out.all("onUpdatePet"))
			}
			w.pets.pets[10].CurrentHP, w.pets.pets[10].CurrentMP = 5000, 4000
			w.usePet(10)
			if w.boxLeft() != 1 || !w.out.mentions("đã đầy") {
				t.Fatalf("potion %d was spent on a pet with full bars", id)
			}
			w.pets.pets[10].CurrentHP, w.pets.pets[10].CurrentMP = 4999, 3999
			w.usePet(10)
			if w.boxLeft() != 0 || len(w.out.all("onDelCharactorSlot")) != 1 {
				t.Fatalf("potion %d: last one left %d, slot pushes %v", id, w.boxLeft(), w.out.all("onDelCharactorSlot"))
			}
		}
	})
}

func TestFix47_PetExperienceItemsLevelThePet(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		w := newFix47Item(t, protocol, 962, 2, 1, 3)
		before := w.pets.pets[10].ClientExperience()
		w.usePet(10)
		pet := w.pets.pets[10]
		if got := pet.ClientExperience() - before; got != 150000 || w.boxLeft() != 2 {
			t.Fatalf("experience +%d, %d left", got, w.boxLeft())
		}
		if !w.pushed("exp", strconv.FormatInt(pet.ClientExperience(), 10)) || !w.pushed("level", strconv.Itoa(pet.Level)) {
			t.Fatalf("pushes %v", w.out.all("onUpdatePet"))
		}

		w = newFix47Item(t, protocol, 1451, 2, 1, 99)
		w.char.Level = 75
		w.useMany(10, 99)
		if got := w.pets.pets[10].Level; got != 80 || w.boxLeft() < 90 {
			t.Fatalf("level %d with %d left, want level 80 and only the needed ones spent", got, w.boxLeft())
		}
		opened := w.out.all("onPetLevelUp")
		if len(opened) != 1 || opened[0][0].(map[string]interface{})["openNum"] != 5 {
			t.Fatalf("level 80 must open 5 Mệnh Hồn slots: %v", opened)
		}
		left := w.boxLeft()
		w.usePet(10)
		if w.boxLeft() != left || !w.out.mentions("tối đa hơn nhân vật 5 cấp") {
			t.Fatal("an experience item was spent past the level cap")
		}

		w = newFix47Item(t, protocol, 7250, 3, 1, 5)
		w.useMany(10, 3)
		if w.pets.pets[10].Level != 63 || w.boxLeft() != 2 {
			t.Fatalf("level cards: level %d, %d left", w.pets.pets[10].Level, w.boxLeft())
		}
	})
}

func TestFix47_PetLifeAndLoyaltyItems(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		w := newFix47Item(t, protocol, 1533, 2, 1, 1)
		w.usePet(10)
		if w.pets.pets[10].Life != domainpet.MaxLife || w.boxLeft() != 0 || !w.pushed("life", strconv.Itoa(domainpet.MaxLife)) {
			t.Fatalf("life %d, %d left, pushes %v", w.pets.pets[10].Life, w.boxLeft(), w.out.all("onUpdatePet"))
		}
		w = newFix47Item(t, protocol, 425, 2, 1, 1)
		w.usePet(10)
		if w.boxLeft() != 1 || !w.out.mentions("Độ trung thành") {
			t.Fatal("loyalty water must be refused with the reason: loyalty is always full")
		}
	})
}

func TestFix47_PetItemRefusals(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for _, petID := range []int64{12, 99} {
			w := newFix47Item(t, protocol, 1136, 3, 1, 2)
			w.usePet(petID)
			if w.boxLeft() != 2 || w.pets.saved != 0 || !w.out.mentions("Không tìm thấy pet") {
				t.Fatalf("pet %d: %d left", petID, w.boxLeft())
			}
		}
		w := newFix47Item(t, protocol, 1136, 3, 61, 2)
		w.usePet(10)
		if w.boxLeft() != 2 || !w.out.mentions("Pet cần đạt cấp 61") {
			t.Fatal("the pet's own level must be checked")
		}
		for _, count := range []int64{-5, 0} {
			w = newFix47Item(t, protocol, 1136, 3, 1, 2)
			w.useMany(10, count)
			if w.boxLeft() != 2 || w.pets.saved != 0 {
				t.Fatalf("count %d: %d left", count, w.boxLeft())
			}
		}
	})
}
