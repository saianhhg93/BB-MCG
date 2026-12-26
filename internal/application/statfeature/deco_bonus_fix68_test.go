// FIX_68: Hồn Khí stats from the clients' own tables. Every level, appearance and rune gives the number the panel prints,
// to the character and the fielded pet as target_type and kind say, and nothing to a resting pet.
package statfeature_test

import (
	"context"
	"fmt"
	"math"
	"testing"

	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix68Bench struct {
	svc  *appstatfeature.Service
	repo *memrepo.StatFeatures
}

func newFix68Bench(t *testing.T) *fix68Bench {
	repo := memrepo.NewStatFeatures()
	svc := appstatfeature.NewService(repo, zap.NewNop())
	svc.SetGameDataManager(memrepo.DecoGameData(t))
	return &fix68Bench{svc: svc, repo: repo}
}

func (b *fix68Bench) wear(t *testing.T, positions map[string]interface{}) {
	t.Helper()
	if err := b.repo.UpsertCharacterFeatureState(context.Background(), &domainfeature.CharacterFeatureState{
		CharacterID: 1, FeatureKey: domainfeature.FeatureDecoHole, State: map[string]interface{}{"positions": positions},
	}); err != nil {
		t.Fatal(err)
	}
}

func (b *fix68Bench) char() domainchar.EquipmentStatBonuses {
	return b.svc.AggregateCharacterStatBonuses(context.Background(), 1)
}

func (b *fix68Bench) pet(state domainpet.PetState) domainpet.EquipmentStatBonuses {
	p := &domainpet.Pet{ID: 5, CharacterID: 1, Property: map[string]interface{}{"state": int(state)}}
	return b.svc.AggregateCharacterPetBonuses(context.Background(), 1, p)
}

func fix68Expect(t *testing.T, name string, char domainchar.EquipmentStatBonuses, pet domainpet.EquipmentStatBonuses, hp, attack, magic, speed int) {
	t.Helper()
	if char.Flat[domainchar.PropMaxHP] != hp || char.Flat[domainchar.PropAttack] != attack || char.Flat[domainchar.PropMagicAttack] != magic || char.Flat[domainchar.PropSpeed] != speed {
		t.Fatalf("%s: character %v", name, char.Flat)
	}
	if pet.Flat[1] != hp || pet.Flat[4] != attack || pet.Flat[5] != magic || pet.Flat[11] != speed {
		t.Fatalf("%s: pet %v", name, pet.Flat)
	}
}

func TestFIX68_HoleLevelsReachCharacterAndFieldedPet(t *testing.T) {
	b := newFix68Bench(t)
	b.wear(t, map[string]interface{}{"1": map[string]interface{}{"hid": 6.0}})
	fix68Expect(t, "Hoàng Quan Lv2", b.char(), b.pet(domainpet.PetStateBattle), 55, 14, 11, 5)
	b.wear(t, map[string]interface{}{"2": map[string]interface{}{"hid": 104.0}})
	fix68Expect(t, "Thánh Quang Lv50", b.char(), b.pet(domainpet.PetStateBattle), 7500, 1875, 1500, 750)
	b.wear(t, map[string]interface{}{
		"1": map[string]interface{}{"hid": 54}, "2": map[string]interface{}{"hid": 104},
		"3": map[string]interface{}{"hid": 154}, "4": map[string]interface{}{"hid": 204},
	})
	fix68Expect(t, "four at Lv50", b.char(), b.pet(domainpet.PetStateBattle), 30000, 7500, 6000, 3000)
	for _, state := range []domainpet.PetState{domainpet.PetStateRest, domainpet.PetStateFollowing} {
		if got := b.pet(state); !got.IsZero() {
			t.Fatalf("pet in state %d got %+v", state, got)
		}
	}
}

func TestFIX68_ActivatedAppearancesReachBoth(t *testing.T) {
	b := newFix68Bench(t)
	b.wear(t, map[string]interface{}{
		"1": map[string]interface{}{"activeFlag": `{"r":[],"s":{"1":1,"5":1,"2":1}}`},
		"2": map[string]interface{}{"activeFlag": `{"r":[],"s":{"2":1,"6":0}}`},
		"4": map[string]interface{}{"activeFlag": `{"r":[],"s":{"4":1}}`},
	})
	fix68Expect(t, "appearances", b.char(), b.pet(domainpet.PetStateBattle), 1300, 65, 65, 50)
	if got := b.pet(domainpet.PetStateRest); !got.IsZero() {
		t.Fatalf("resting pet got %+v", got)
	}
}

func TestFIX68_EveryRuneCountsInThePrintedUnit(t *testing.T) {
	b := newFix68Bench(t)
	petKey := map[int]int{31: 27, 32: 28, 59: 15, 60: 16, 61: 29, 62: 30, 63: 31}
	runes := map[int]float64{1: 15000, 4: 3750, 5: 3000, 6: 12000, 7: 12000, 11: 1500, 8: 6, 9: 6, 13: 3, 31: 3,
		14: 2.5, 61: 2.5, 32: 3, 58: 3, 62: 5, 59: 5, 63: 5, 60: 5, 34: 5}
	order := []int{1, 4, 5, 6, 7, 11, 8, 9, 13, 31, 14, 61, 32, 58, 62, 59, 63, 60, 34}
	for i, prop := range order {
		want := runes[prop]
		t.Run(fmt.Sprintf("prop %d", prop), func(t *testing.T) {
			b.wear(t, map[string]interface{}{"3": map[string]interface{}{"r1": 40 + 40*i}})
			char := b.char()
			semantic := domainchar.NormalizeCharacterPropType(prop)
			if got := float64(char.Flat[semantic]) + char.Float[semantic] + char.FinalAdds[prop]; math.Abs(got-want) > 1e-9 {
				t.Fatalf("character rune gives %v, panel prints %v (%+v)", got, want, char)
			}
			if got := b.pet(domainpet.PetStateBattle); !got.IsZero() {
				t.Fatalf("character rune leaked to the pet: %+v", got)
			}

			b.wear(t, map[string]interface{}{"3": map[string]interface{}{"r2": 800 + 40*i}})
			pet := b.pet(domainpet.PetStateBattle)
			key := prop
			if mapped, ok := petKey[prop]; ok {
				key = mapped
			}
			if got := float64(pet.Flat[prop]) + pet.Float[key]; math.Abs(got-want) > 1e-9 || len(pet.Percent) != 0 {
				t.Fatalf("pet rune gives %v, panel prints %v (%+v)", got, want, pet)
			}
			if char := b.char(); len(char.Flat)+len(char.Float)+len(char.FinalAdds)+len(char.Percent) != 0 {
				t.Fatalf("pet rune leaked to the character: %+v", char)
			}
			if got := b.pet(domainpet.PetStateRest); !got.IsZero() {
				t.Fatalf("resting pet got %+v", got)
			}
		})
	}
}
