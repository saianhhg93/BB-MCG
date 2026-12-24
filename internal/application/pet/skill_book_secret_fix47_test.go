// FIX_47 regression tests of the Mật Thư, Cấm Kỵ and Thánh Thú Hủy Diệt books, on the real book, skill and buff rows.
package pet

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/testsupport/petseed"

	"go.uber.org/zap"
)

const fix47BookItem = int64(9001)

type fix47BookBench struct {
	svc   *Service
	pets  *openSkillPetRepo
	items *bookSkillItemRepo
}

func newFix47BookBench(t *testing.T, bookID int, skills ...int) *fix47BookBench {
	t.Helper()
	property := map[string]interface{}{}
	for i, id := range skills {
		property["skill"+string(rune('1'+i))] = id
	}
	b := &fix47BookBench{
		pets: &openSkillPetRepo{pets: map[int64]*domainpet.Pet{10: {
			ID: 10, CharacterID: 1, TemplateID: 1, Level: 100, GrowRate: 2,
			AptStrength: 3000, AptAgility: 3000, AptStamina: 3000, AptIntelligence: 3000, AptEnergy: 3000,
			Property: property, CreatureData: map[string]interface{}{"id": 1, "classId": 1, "classIds": 1, "qLevel": 3},
		}}},
		items: &bookSkillItemRepo{items: map[int64]*domainitem.Item{fix47BookItem: {ID: fix47BookItem, CharacterID: 1, TemplateID: bookID, StackCount: 1}}},
	}
	b.svc = NewService(b.pets, zap.NewNop())
	b.svc.SetItemRepository(b.items)
	b.svc.SetGameDataManager(petseed.Manager(t))
	return b
}

func (b *fix47BookBench) learn() (*PetSkillBookResult, error) {
	return b.svc.LearnSkillFromBook(context.Background(), 1, 10, fix47BookItem)
}

func (b *fix47BookBench) learned() []int {
	var ids []int
	for _, skill := range b.pets.pets[10].LearnedSkillSlots() {
		ids = append(ids, skill.ID)
	}
	slices.Sort(ids)
	return ids
}

func TestFix47_SecretBooksReplaceTheirPrerequisites(t *testing.T) {
	const other = 6903
	for _, c := range []struct{ book, skill, first, second int }{
		{4762, 6440, 5551, 5527}, {4763, 6443, 5530, 5536}, {4764, 6446, 5557, 5554}, {4765, 6449, 5539, 5542},
		{4766, 6452, 5545, 5533}, {4767, 6455, 5941, 5855}, {4768, 6458, 5941, 5873},
		{4769, 6461, 5548, 6440}, {4770, 6464, 5867, 6443}, {4771, 6467, 6446, 6449}, {4772, 6470, 5861, 6452},
		{4773, 6473, 5873, 6455}, {4774, 6476, 5855, 6458},
	} {
		for level := 0; level < 3; level++ {
			b := newFix47BookBench(t, c.book, other, c.first+level, c.second+2-level)
			result, err := b.learn()
			if err != nil {
				t.Fatalf("book %d with levels %d/%d: %v", c.book, level+1, 3-level, err)
			}
			if got := b.learned(); !slices.Equal(got, sorted(other, c.skill)) {
				t.Fatalf("book %d: skills %v, want %d and %d only", c.book, got, other, c.skill)
			}
			if result.SkillID != c.skill || b.items.items[fix47BookItem] != nil || len(result.UpdatedSlots) != 2 {
				t.Fatalf("book %d: result %+v, book left %v", c.book, result, b.items.items[fix47BookItem])
			}
		}
		for _, only := range []int{c.first, c.second} {
			b := newFix47BookBench(t, c.book, only)
			_, err := b.learn()
			var refused *PetSkillBookError
			if !errors.As(err, &refused) || !strings.Contains(refused.Message, "còn thiếu kỹ năng") {
				t.Fatalf("book %d with %d only: err %v", c.book, only, err)
			}
			if !slices.Equal(b.learned(), []int{only}) || b.items.items[fix47BookItem].StackCount != 1 {
				t.Fatalf("book %d: a refused book changed skills %v or was spent", c.book, b.learned())
			}
		}
	}
}

func sorted(ids ...int) []int {
	slices.Sort(ids)
	return ids
}

func TestFix47_GuardianBooksNeedOnlyAFreeSlot(t *testing.T) {
	for i := 0; i < 5; i++ {
		b := newFix47BookBench(t, 4775+i, 6903)
		if _, err := b.learn(); err != nil || !slices.Equal(b.learned(), sorted(6903, 6479+3*i)) {
			t.Fatalf("book %d: %v, skills %v", 4775+i, err, b.learned())
		}
		again := newFix47BookBench(t, 4775+i, 6480+3*i)
		if _, err := again.learn(); err == nil || again.items.items[fix47BookItem].StackCount != 1 {
			t.Fatalf("book %d was learned twice", 4775+i)
		}
	}
}

func TestFix47_ForbiddenSkillKeepsItsMaterialsAway(t *testing.T) {
	b := newFix47BookBench(t, 4762, 6461, 5551, 5527)
	_, err := b.learn()
	var refused *PetSkillBookError
	if !errors.As(err, &refused) || !strings.Contains(refused.Message, "bậc cao hơn [Cấm Kỵ - Liệt]") {
		t.Fatalf("learning Mật Thư - Linh Tư below Cấm Kỵ - Liệt: %v", err)
	}
	b = newFix47BookBench(t, 4762, 5551, 5527, 6440)
	if _, err := b.learn(); err == nil {
		t.Fatal("Mật Thư - Linh Tư was learned twice")
	}
}
