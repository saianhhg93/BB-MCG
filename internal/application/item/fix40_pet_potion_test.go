// FIX_40 Bug 3 regression tests for pet potion healing of zero-HP and one-HP pets.
// The tests cover dead-pet normalization, HP potion healing, and MP potion healing.
package item

import (
	"context"
	"testing"

	"mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

type fix40MockPetHealer struct {
	PetContractService
	pets  map[int64]*domainpet.Pet
	saved []*domainpet.Pet
}

func (m *fix40MockPetHealer) GetPetDetail(ctx context.Context, charID int64, petID int64) (*domainpet.Pet, error) {
	pet, ok := m.pets[petID]
	if !ok || pet == nil || pet.CharacterID != charID {
		return nil, nil
	}
	return pet, nil
}

func (m *fix40MockPetHealer) GetActivePetForRecovery(ctx context.Context, charID int64) (*domainpet.Pet, error) {
	for _, pet := range m.pets {
		if pet != nil && pet.CharacterID == charID {
			return pet, nil
		}
	}
	return nil, nil
}

func (m *fix40MockPetHealer) Save(ctx context.Context, pet *domainpet.Pet) error {
	m.saved = append(m.saved, pet)
	return nil
}

func TestFix40_PotionEffectHandler_HealsDeadAndLowHPPet(t *testing.T) {
	t.Run("legacy zero hp pet is normalized and healed", func(t *testing.T) {
		pet := &domainpet.Pet{ID: 31, CharacterID: 1, Name: "Loni", CurrentHP: 0, MaxHP: 904, CurrentMP: 0, MaxMP: 200}
		healer := &fix40MockPetHealer{pets: map[int64]*domainpet.Pet{31: pet}}
		svc := &Service{petService: healer}
		handler := &potionEffectHandler{itemService: svc}
		char := &character.Character{ID: 1, CurrentHP: 50, MaxHP: 100, CurrentMP: 10, MaxMP: 50}
		tpl := &models.ItemTemplateTemplate{ID: 1, I1: 300}

		res, err := handler.Apply(context.Background(), &UseContext{TargetType: 2, TargetID: 31, PetID: 31}, char, nil, tpl)
		if err != nil {
			t.Fatalf("Apply returned error: %v", err)
		}
		if pet.CurrentHP != 301 {
			t.Fatalf("pet CurrentHP = %d, want 301", pet.CurrentHP)
		}
		if res.HPHealed != 300 {
			t.Fatalf("result.HPHealed = %d, want 300", res.HPHealed)
		}
		if len(res.UpdatedPets) != 1 || res.UpdatedPets[0] != pet {
			t.Fatalf("result.UpdatedPets = %v, want [pet]", res.UpdatedPets)
		}
		if len(healer.saved) != 1 || healer.saved[0] != pet {
			t.Fatalf("saved pets = %v, want [pet]", healer.saved)
		}
		if char.CurrentHP != 50 {
			t.Fatalf("character CurrentHP = %d, want 50", char.CurrentHP)
		}
	})

	t.Run("large hp potion caps at pet max hp", func(t *testing.T) {
		pet := &domainpet.Pet{ID: 31, CharacterID: 1, Name: "Loni", CurrentHP: 1, MaxHP: 904, CurrentMP: 0, MaxMP: 200}
		healer := &fix40MockPetHealer{pets: map[int64]*domainpet.Pet{31: pet}}
		svc := &Service{petService: healer}
		handler := &potionEffectHandler{itemService: svc}
		char := &character.Character{ID: 1, CurrentHP: 50, MaxHP: 100, CurrentMP: 10, MaxMP: 50}
		tpl := &models.ItemTemplateTemplate{ID: 110, I1: 1000}

		res, err := handler.Apply(context.Background(), &UseContext{TargetType: 2, TargetID: 31, PetID: 31}, char, nil, tpl)
		if err != nil {
			t.Fatalf("Apply returned error: %v", err)
		}
		if pet.CurrentHP != 904 {
			t.Fatalf("pet CurrentHP = %d, want 904", pet.CurrentHP)
		}
		if res.HPHealed != 903 {
			t.Fatalf("result.HPHealed = %d, want 903", res.HPHealed)
		}
	})

	t.Run("mp potion caps at pet max mp", func(t *testing.T) {
		pet := &domainpet.Pet{ID: 31, CharacterID: 1, Name: "Loni", CurrentHP: 904, MaxHP: 904, CurrentMP: 0, MaxMP: 200}
		healer := &fix40MockPetHealer{pets: map[int64]*domainpet.Pet{31: pet}}
		svc := &Service{petService: healer}
		handler := &potionEffectHandler{itemService: svc}
		char := &character.Character{ID: 1, CurrentHP: 50, MaxHP: 100, CurrentMP: 10, MaxMP: 50}
		tpl := &models.ItemTemplateTemplate{ID: 158, I2: 300}

		res, err := handler.Apply(context.Background(), &UseContext{TargetType: 2, TargetID: 31, PetID: 31}, char, nil, tpl)
		if err != nil {
			t.Fatalf("Apply returned error: %v", err)
		}
		if pet.CurrentMP != 200 {
			t.Fatalf("pet CurrentMP = %d, want 200", pet.CurrentMP)
		}
		if res.MPRestored != 200 {
			t.Fatalf("result.MPRestored = %d, want 200", res.MPRestored)
		}
	})
}