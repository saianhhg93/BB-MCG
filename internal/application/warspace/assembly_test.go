// Assembling Dê Con II takes exactly one of each part and one pill, and gives everything back when no pet comes out.
package warspace

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fakePets struct {
	full bool
	fail error
	made []int
}

func (f *fakePets) HasPetCapacity(context.Context, int64, int) (bool, error) { return !f.full, nil }

func (f *fakePets) ContractPetsWithQuality(_ context.Context, _ int64, ids []int, quality int) ([]*domainpet.Pet, error) {
	if f.fail != nil {
		return nil, f.fail
	}
	f.made = append(f.made, ids[0], quality)
	return []*domainpet.Pet{{TemplateID: ids[0], Name: "Dê Con II"}}, nil
}

func bench(pets *fakePets, skip int) (*Workshop, *memrepo.Items) {
	repo := memrepo.NewItems()
	for i, id := range ingredients() {
		if id == skip {
			continue
		}
		slot := domainitem.SlotTypeQuestBag
		if i%2 == 1 {
			slot = domainitem.SlotTypeBag
		}
		repo.Put(&domainitem.Item{ID: int64(100 + i), CharacterID: 1, TemplateID: id, StackCount: 2, SlotType: slot, SlotIndex: i})
	}
	svc := appitem.NewService(repo, zap.NewNop())
	svc.SetCharacterRepository(memrepo.NewCharacters(&domainchar.Character{ID: 1, BagSlots: 30}))
	return &Workshop{Items: svc, Pets: pets, Name: strconv.Itoa}, repo
}

func TestAssembleTakesOneOfEach(t *testing.T) {
	pets := &fakePets{}
	w, repo := bench(pets, 0)
	pet, ledger, err := w.Assemble(context.Background(), 1)
	if err != nil || pet == nil || len(pets.made) != 2 || pets.made[0] != 728 || pets.made[1] != 13 {
		t.Fatalf("pet %+v made %v err %v", pet, pets.made, err)
	}
	for _, id := range ingredients() {
		if repo.Total(id) != 1 {
			t.Fatalf("item %d left %d, want 1", id, repo.Total(id))
		}
	}
	if len(ledger.Drain().Stacks) != 5 {
		t.Fatal("the client is not told about every stack")
	}
}

func TestAssembleRefusalsTakeNothing(t *testing.T) {
	for name, tc := range map[string]struct {
		pets *fakePets
		skip int
		want string
	}{
		"missing part": {&fakePets{}, 1881, "[1881]"},
		"missing pill": {&fakePets{}, 1526, "[1526]"},
		"full":         {&fakePets{full: true}, 0, "đầy"},
		"failed":       {&fakePets{fail: errors.New("down")}, 0, "down"},
	} {
		w, repo := bench(tc.pets, tc.skip)
		_, _, err := w.Assemble(context.Background(), 1)
		if err == nil || !strings.Contains(appitem.RefusalText(err, err.Error()), tc.want) {
			t.Fatalf("%s: err %v", name, err)
		}
		for _, id := range ingredients() {
			if id != tc.skip && repo.Total(id) != 2 {
				t.Fatalf("%s: item %d left %d, want 2", name, id, repo.Total(id))
			}
		}
	}
}

func TestHoldsPartIgnoresThePill(t *testing.T) {
	w, repo := bench(&fakePets{}, 0)
	if !w.HoldsPart(context.Background(), 1) {
		t.Fatal("parts not seen")
	}
	for i := range int64(4) {
		_ = repo.Delete(context.Background(), 100+i)
	}
	if w.HoldsPart(context.Background(), 1) {
		t.Fatal("a pill alone is not a part")
	}
}
