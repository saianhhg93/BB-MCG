// FIX_83: health changes outside battle reach the character and the pet that fights with it, and only that pet.
package combat

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type vitalsPets struct {
	domainpet.Repository
	pets  []*domainpet.Pet
	saved []int64
}

func (r *vitalsPets) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return r.pets, nil
}

func (r *vitalsPets) Save(_ context.Context, p *domainpet.Pet) error {
	r.saved = append(r.saved, p.ID)
	return nil
}

func TestFix83_ChangeVitals(t *testing.T) {
	chars := memrepo.NewCharacters(&domainchar.Character{ID: 1, Level: 120, CurrentHP: 5, CurrentMP: 10})
	pets := &vitalsPets{pets: []*domainpet.Pet{{ID: 8, CharacterID: 1, Level: 50, CurrentHP: 3}, {ID: 9, CharacterID: 1, Level: 50, CurrentHP: 4, IsFollowing: true}}}
	h := &Handler{charService: appchar.NewService(chars, zap.NewNop()), petService: apppet.NewService(pets, zap.NewNop()), logger: zap.NewNop()}
	seen := map[int64][2]int{}
	change := func(to func(hp, maxHP int) int) {
		t.Helper()
		if err := h.ChangeVitals(context.Background(), 1, func(petID int64, hp, maxHP int) int {
			seen[petID] = [2]int{hp, maxHP}
			return to(hp, maxHP)
		}); err != nil {
			t.Fatal(err)
		}
	}
	change(func(hp, _ int) int { return hp })
	if len(pets.saved) != 0 || seen[0][0] != 5 || seen[9][0] != 4 || len(seen) != 2 {
		t.Fatalf("reading must change nothing: saved %v, seen %v", pets.saved, seen)
	}
	change(func(_, maxHP int) int { return maxHP })
	if got := chars.Get(1); got.CurrentHP != seen[0][1] || got.CurrentHP <= 5 || got.CurrentMP != 10 {
		t.Fatalf("character hp %d of %d", got.CurrentHP, seen[0][1])
	}
	if len(pets.saved) != 1 || pets.saved[0] != 9 || pets.pets[1].CurrentHP != seen[9][1] || pets.pets[0].CurrentHP != 3 {
		t.Fatalf("saved pets %v, hp %d and %d", pets.saved, pets.pets[0].CurrentHP, pets.pets[1].CurrentHP)
	}
}

func TestFix83_ClientCannotNameItsOwnHealing(t *testing.T) {
	d := rtmp.NewRPCDispatcher(zap.NewNop())
	(&Handler{logger: zap.NewNop()}).RegisterHandlers(d)
	if _, err := d.Dispatch(rtmp.NewConnection(1, nil, d, zap.NewNop()), "mazeRecover", []interface{}{float64(1e9)}); err == nil {
		t.Fatal("the battle handlers must not heal by a number from the client")
	}
}
