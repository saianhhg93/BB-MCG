// FIX_47 regression tests: Mệnh Hồn slots open with the pet's level (80, 100, 120, 140) for new and existing pets, and
// gems inlaid, taken out or levelled there are still so after a relog. The gem rows are the real ones.
package soul

import (
	"context"
	"errors"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/testsupport/petseed"

	"go.uber.org/zap"
)

type fix47Pets map[int64]*domainpet.Pet

func (p fix47Pets) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) { return p[id], nil }

type fix47Bench struct {
	repo  *fakeFeatureRepo
	chars *fakeCharRepo
	pets  fix47Pets
	svc   *Service
}

func newFix47Bench(t *testing.T, level int, gems ...int) *fix47Bench {
	t.Helper()
	b := &fix47Bench{
		repo:  newFakeRepo(),
		chars: &fakeCharRepo{chars: map[int64]*domainchar.Character{1: {ID: 1, SoulExp: 1000}}},
		pets:  fix47Pets{77: {ID: 77, CharacterID: 1, Level: level}, 78: {ID: 78, CharacterID: 2, Level: 160}},
	}
	b.relog(t)
	openSlots(t, b.svc, 1, 6)
	for i, sid := range gems {
		if err := b.svc.AddSoulToSlot(context.Background(), 1, i+1, sid, 0); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

func (b *fix47Bench) relog(t *testing.T) {
	t.Helper()
	b.svc = NewService(b.repo, b.chars, petseed.Manager(t), zap.NewNop())
	b.svc.SetPetLookup(b.pets)
}

func (b *fix47Bench) petSlots(t *testing.T) map[int]SoulSlot {
	t.Helper()
	b.relog(t)
	state, err := b.svc.loadPetState(context.Background(), 77)
	if err != nil {
		t.Fatal(err)
	}
	return state.Slots
}

func TestFix47_PetLevelOpensSoulSlots(t *testing.T) {
	for level, open := range map[int]int{79: 0, 80: 5, 100: 6, 120: 7, 140: 8, 160: 8} {
		for slot := 1; slot <= 9; slot++ {
			b := newFix47Bench(t, level, 51)
			result, err := b.svc.MoveSoul(context.Background(), 1, 77, 1, petSoulWireOffset+slot)
			if slot <= open {
				if err != nil || result["f"] != 1 || b.petSlots(t)[slot].Sid != 51 {
					t.Fatalf("level %d slot %d: %v, %v", level, slot, result, err)
				}
				continue
			}
			if !errors.Is(err, ErrPetSlotLocked) || len(b.petSlots(t)) != 0 {
				t.Fatalf("level %d slot %d must stay locked: %v, %v", level, slot, result, err)
			}
			if bag, _ := b.svc.loadCharState(context.Background(), 1); bag.Slots[1].Sid != 51 {
				t.Fatalf("level %d slot %d: the refused gem left the bag", level, slot)
			}
		}
	}
}

func TestFix47_InlayLevelAndTakeOutPersist(t *testing.T) {
	ctx := context.Background()
	b := newFix47Bench(t, 160, 51, 52, 1)
	if _, err := b.svc.MoveSoul(ctx, 1, 77, 1, petSoulWireOffset+8); err != nil {
		t.Fatal(err)
	}
	if result, err := b.svc.MoveSoul(ctx, 1, 77, 2, petSoulWireOffset+1); err != nil || result["f"] != 0 {
		t.Fatalf("a second attack gem: %v, %v, want f 0", result, err)
	}
	if result, err := b.svc.MoveSoul(ctx, 1, 77, 3, petSoulWireOffset+1); err != nil || result["f"] != 1 {
		t.Fatalf("a health gem: %v, %v", result, err)
	}
	if _, left, err := b.svc.SoulLevelUpPet(ctx, 1, 77, petSoulWireOffset+8); err != nil || left != 900 {
		t.Fatalf("level up: %d exp left, %v, want 1000 - 100", left, err)
	}
	slots := b.petSlots(t)
	if len(slots) != 2 || slots[8].Sid != 52 || slots[1].Sid != 1 {
		t.Fatalf("after relog the pet holds %+v", slots)
	}
	if result, err := b.svc.MoveSoul(ctx, 1, 77, petSoulWireOffset+8, 5); err != nil || result["type"] != 3 {
		t.Fatalf("take out: %v, %v", result, err)
	}
	if slots := b.petSlots(t); len(slots) != 1 {
		t.Fatalf("after taking one gem out the pet holds %+v", slots)
	}
	if bag, _ := b.svc.loadCharState(ctx, 1); bag.Slots[5].Sid != 52 || bag.Slots[5].Exp != 100 {
		t.Fatalf("bag slot 5 = %+v", bag.Slots[5])
	}
	result, err := b.svc.TransformExp(ctx, 1, 5)
	if err != nil || result["soulExp"] != int64(1020) {
		t.Fatalf("absorbing the level 2 gem: %v, %v, want 900 + 100 + 20", result, err)
	}
}

func TestFix47_AnotherPlayersPetIsRefused(t *testing.T) {
	b := newFix47Bench(t, 160, 51)
	for _, petID := range []int64{78, 79} {
		if _, err := b.svc.MoveSoul(context.Background(), 1, petID, 1, petSoulWireOffset+1); !errors.Is(err, ErrPetNotFound) {
			t.Fatalf("pet %d: %v", petID, err)
		}
	}
}
