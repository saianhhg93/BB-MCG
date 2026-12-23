// Pet gear repair: only the chosen pet's worn items count, silver is charged once, others keep their wear.
package item

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"

	"go.uber.org/zap"
)

func TestFix42RepairPetEquipment(t *testing.T) {
	ctx := context.Background()
	repo := newItemServiceTestRepo()
	wear := func(id int64, slot, left int) {
		full := 50
		repo.items[id] = &domainitem.Item{ID: id, CharacterID: 1, TemplateID: int(id) * 100, SlotType: domainitem.SlotTypePetEquipped, SlotIndex: slot, Durability: &left, MaxDurability: &full}
	}
	wear(1, 8, 40)
	wear(2, 9, 30)
	wear(3, 0, 10)
	chars := &bankTestCharRepo{chars: map[int64]*domainchar.Character{1: {ID: 1, Money: 350}}}
	svc := NewService(repo, zap.NewNop())
	svc.SetCharacterRepository(chars)
	p := &domainpet.Pet{ID: 7, CharacterID: 1, Property: map[string]interface{}{}}
	p.SetEquipmentGroup(1)

	if res, err := svc.RepairPetEquipment(ctx, 1, p, 100); err != nil || res.Cost != 100 || res.NewMoney != 250 {
		t.Fatalf("single repair = %+v err = %v", res, err)
	}
	if res, err := svc.RepairPetEquipment(ctx, 1, p, 0); err != nil || res.Cost != 200 || res.NewMoney != 50 {
		t.Fatalf("repair all = %+v err = %v", res, err)
	}
	if *repo.items[1].Durability != 50 || *repo.items[2].Durability != 50 || *repo.items[3].Durability != 10 {
		t.Fatal("wrong items repaired")
	}
	p.SetEquipmentGroup(0)
	if _, err := svc.RepairPetEquipment(ctx, 1, p, 0); err == nil || *repo.items[3].Durability != 10 {
		t.Fatal("repair without enough silver must fail")
	}
	if _, err := svc.RepairPetEquipment(ctx, 2, p, 0); err == nil {
		t.Fatal("foreign pet repaired")
	}
}
