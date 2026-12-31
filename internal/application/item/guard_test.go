// Tests that guarded gear survives every shared way of taking items, and that the guard can be put on and taken off.
package item_test

import (
	"context"
	"errors"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func guardWorld(props map[string]interface{}) (*appitem.Service, *memrepo.Items) {
	repo := memrepo.NewItems(&domainitem.Item{
		ID: 10, CharacterID: 1, TemplateID: 700, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 3, StackCount: 1, Properties: props,
	})
	return appitem.NewService(repo, zap.NewNop()), repo
}

func TestGuardedGearCannotBeTaken(t *testing.T) {
	ctx := context.Background()
	svc, repo := guardWorld(map[string]interface{}{})
	if gear, err := svc.ToggleGuard(ctx, 1, 10); err != nil || !gear.Guarded() {
		t.Fatalf("guard: %v %v", gear, err)
	}
	takes := map[string]func() error{
		"drop":    func() error { _, err := svc.DropItem(ctx, 1, 10); return err },
		"one":     func() error { return svc.ConsumeItemByID(ctx, 1, 10) },
		"by id":   func() error { _, _, err := svc.ConsumeItemStackByID(ctx, 1, 10, 1); return err },
		"stack":   func() error { _, _, err := svc.ConsumeItemStack(ctx, 1, 10, 1); return err },
		"ledger":  func() error { return svc.OpenLedger(1).Take(ctx, 10, 1) },
		"carried": func() error { _, err := svc.ConsumeCarriedItemsByTemplate(ctx, 1, 700, 1, 19, -1); return err },
	}
	for name, take := range takes {
		err := take()
		if err == nil || (name != "carried" && !errors.Is(err, pkgerrors.ErrItemGuarded)) || repo.Get(10) == nil {
			t.Fatalf("%s: err %v, item %v", name, err, repo.Get(10))
		}
	}
	if it, _ := svc.ConsumeItemByTemplateID(ctx, 1, 700); it != nil {
		t.Fatal("taken by template")
	}
	if it, _, _ := svc.ConsumeItemByTemplateIDs(ctx, 1, []int{700}); it != nil {
		t.Fatal("taken by template list")
	}
	if ok, _ := svc.ConsumeItemsByTemplateID(ctx, 1, 700, 1); ok || repo.Get(10) == nil {
		t.Fatal("taken by template and count")
	}
	if n, _ := svc.CountCarriedItemsByTemplate(ctx, 1, 700, 19, -1); n != 0 {
		t.Fatalf("a quest counts %d guarded pieces", n)
	}

	if gear, err := svc.ToggleGuard(ctx, 1, 10); err != nil || gear.Guarded() {
		t.Fatalf("release: %v %v", gear, err)
	}
	if _, err := svc.DropItem(ctx, 1, 10); err != nil || repo.Get(10) != nil {
		t.Fatalf("released gear cannot be dropped: %v", err)
	}
}

func TestGuardRefusals(t *testing.T) {
	ctx := context.Background()
	svc, repo := guardWorld(map[string]interface{}{"t": "4102444800000"})
	if _, err := svc.ToggleGuard(ctx, 1, 10); err == nil {
		t.Fatal("gear with an end date was guarded")
	}
	if _, err := svc.ToggleGuard(ctx, 2, 10); err == nil {
		t.Fatal("another character guarded the gear")
	}
	svc, repo = guardWorld(map[string]interface{}{"t": "-1"})
	worn := repo.Get(10)
	worn.SlotType = domainitem.SlotTypeEquipped
	repo.Put(worn)
	if _, err := svc.ToggleGuard(ctx, 1, 10); err == nil {
		t.Fatal("worn gear was guarded from the bag button")
	}
}

func TestGuardSurvivesGearUpgrades(t *testing.T) {
	svc := appitem.NewService(nil, zap.NewNop())
	gear := &domainitem.Item{ID: 1, TemplateID: 170, ItemType: domainitem.ItemTypeEquipment, Properties: map[string]interface{}{}}
	gear.SetGuarded(true)
	appitem.SetGearStar(gear, 5)
	appitem.SetGearBound(gear)
	svc.RaiseEquipment(gear, &models.EquiptTemplateTemplate{ID: 171})
	if gear.TemplateID != 171 || !gear.Guarded() {
		t.Errorf("template %d, guarded %v", gear.TemplateID, gear.Guarded())
	}
}
