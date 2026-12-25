// FIX_55: the pet list and the following pet, read at login, keep the HP above the maximum without gear.
package pet

import (
	"context"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
)

func TestFIX55_PetKeepsVitalsAtLogin(t *testing.T) {
	ctx := context.Background()
	env := newFix51Env(t, true)
	worn := env.items.Get(100)
	worn.Properties["mainPropNum2"] = 900000
	env.items.Put(worn)
	bare := fix41Pet()
	bare.RecalculateStats()
	if _, err := env.svc.GetPetList(ctx, 1); err != nil {
		t.Fatal(err)
	}
	stored := fix41Pet()
	stored.SetEquipmentBonuses(domainpet.EquipmentStatBonuses{Flat: map[int]int{1: 900000}})
	stored.RecalculateStats()
	env.svc.charPetBonusProvider = fix55PetBonus{}
	stored.CurrentHP, stored.CurrentMP = bare.MaxHP+500000, 3
	env.pets.pets[10] = stored
	list, err := env.svc.GetPetList(ctx, 1)
	if err != nil || len(list) != 1 {
		t.Fatalf("%v %v", list, err)
	}
	if list[0].MaxHP <= bare.MaxHP+500000 || list[0].CurrentHP != bare.MaxHP+500000 || list[0].CurrentMP != 3 {
		t.Fatalf("pet %d/%d hp %d mp, want %d hp 3 mp", list[0].CurrentHP, list[0].MaxHP, list[0].CurrentMP, bare.MaxHP+500000)
	}
}

type fix55PetBonus struct{}

func (fix55PetBonus) AggregateCharacterPetBonuses(context.Context, int64, *domainpet.Pet) domainpet.EquipmentStatBonuses {
	return domainpet.EquipmentStatBonuses{Flat: map[int]int{1: 900000}}
}
