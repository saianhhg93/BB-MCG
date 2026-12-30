// FIX_41 service tests: all 8 pet gear slots, rejection reasons, group reuse, and colour upgrades (0-based display colour).
package pet

import (
	"context"
	"strings"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
)

type fix41Rates struct{ rates [4]int }

func (r fix41Rates) PetEquColorRates() [4]int { return r.rates }

func (r fix41Rates) PetFeatherRateMultiplier() float64 { return 2 }

func TestFeatherRateFollowsTheSetting(t *testing.T) {
	if got := (&Service{}).featherRate(0, 0); got != 35 {
		t.Fatalf("original rate = %d, want 35", got)
	}
	if got := (&Service{rateProvider: fix41Rates{}}).featherRate(0, 0); got != 70 {
		t.Fatalf("doubled rate = %d, want 70", got)
	}
}

func fix41Gear(id int64, tid, slot int) *domainitem.Item {
	return &domainitem.Item{ID: id, TemplateID: tid, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: slot, StackCount: 1}
}

func TestFIX41_EquipAndUnequipAllEightSlots(t *testing.T) {
	ctx := context.Background()
	gear := make([]*domainitem.Item, 0, 9)
	for i := 0; i < 8; i++ {
		gear = append(gear, fix41Gear(int64(100+i), 5000+i, i))
	}
	gear = append(gear, fix41Gear(200, 5000, 20))
	env := newFix41Env(t, fix41Pet(), gear...)
	base, _ := env.svc.GetPetDetail(ctx, 1, 10)
	attack := base.GetCombatStats()["attack"]

	for i := 0; i < 8; i++ {
		res, err := env.svc.EquipPetItem(ctx, 1, 10, int64(100+i))
		if err != nil || res.Slot != i+1 {
			t.Fatalf("slot %d res=%+v err=%v", i+1, res, err)
		}
		if got := res.Pet.GetCombatStats()["attack"]; got != attack+100*(i+1) {
			t.Fatalf("slot %d attack=%d want %d", i+1, got, attack+100*(i+1))
		}
	}
	if res, err := env.svc.EquipPetItem(ctx, 1, 10, 200); err != nil || res.OldItemID != 100 || env.items.items[100].SlotIndex != 20 {
		t.Fatalf("replace slot 1 res=%+v err=%v", res, err)
	}
	for _, id := range []int64{200, 101, 102, 103, 104, 105, 106, 107} {
		if _, err := env.svc.UnequipPetItem(ctx, 1, 10, id); err != nil {
			t.Fatalf("unequip %d: %v", id, err)
		}
	}
	if _, err := env.svc.UnequipPetItem(ctx, 1, 10, 107); err == nil {
		t.Fatal("second unequip must fail")
	}
	seen := map[int]bool{}
	for _, it := range env.items.items {
		if it.SlotType != domainitem.SlotTypeBag || seen[it.SlotIndex] {
			t.Fatalf("item %d lost or stacked at %d/%d", it.ID, it.SlotType, it.SlotIndex)
		}
		seen[it.SlotIndex] = true
	}
	final, _ := env.svc.GetPetDetail(ctx, 1, 10)
	if len(env.items.items) != 9 || final.GetCombatStats()["attack"] != attack {
		t.Fatalf("items=%d attack=%d want 9/%d", len(env.items.items), final.GetCombatStats()["attack"], attack)
	}
}

func TestFIX41_EquipRejectionReasons(t *testing.T) {
	pet := fix41Pet()
	pet.Level = 39
	env := newFix41Env(t, pet, fix41Gear(100, 5000, 0))
	_, err := env.svc.EquipPetItem(context.Background(), 1, 10, 100)
	if err == nil || !strings.Contains(PetOperationMessage(err, ""), "40") {
		t.Fatalf("level reason = %v", err)
	}
	env.pets.pets[10].Level = 60
	env.pets.pets[10].CreatureData["classId"] = 1
	if _, err := env.svc.EquipPetItem(context.Background(), 1, 10, 100); err == nil || !strings.Contains(err.Error(), "hệ") {
		t.Fatalf("class reason = %v", err)
	}
	if it := env.items.items[100]; it.SlotType != domainitem.SlotTypeBag || it.SlotIndex != 0 {
		t.Fatal("rejected item moved")
	}
}

func TestFIX41_EquipGroupIsReusedAfterUnequip(t *testing.T) {
	ctx := context.Background()
	env := newFix41Env(t, fix41Pet(), fix41Gear(100, 5000, 0), fix41Gear(101, 5000, 1))
	for id := int64(11); id < 45; id++ {
		other := fix41Pet()
		other.ID = id
		other.SetEquipmentGroup(int(id-11) % 25)
		env.pets.pets[id] = other
	}
	first, err := env.svc.EquipPetItem(ctx, 1, 10, 100)
	if err != nil {
		t.Fatalf("pets without gear must not block groups: %v", err)
	}
	second, err := env.svc.EquipPetItem(ctx, 1, 11, 101)
	if err != nil || first.Moves[0].ToSID == second.Moves[0].ToSID {
		t.Fatalf("group collision first=%+v second=%+v err=%v", first.Moves, second, err)
	}
}

func TestFIX41_ColourUpgradeAllTiers(t *testing.T) {
	ctx := context.Background()
	gear := fix41Gear(100, 5000, 0)
	gear.IsBound = true
	gear.Properties = map[string]interface{}{"color": "0", "mainProp1": 4, "mainPropNum1": 100, "mainProp2": 1, "mainPropNum2": 200}
	env := newFix41Env(t, fix41Pet(), gear, fix41Stack(1, petEquModColorLowTID, 1, 7), fix41Stack(2, petEquModColorHighTID, 2, 8))
	env.svc.SetRateProvider(fix41Rates{[4]int{100, 100, 100, 100}})
	worn, err := env.svc.EquipPetItem(ctx, 1, 10, 100)
	if err != nil {
		t.Fatal(err)
	}
	attack := worn.Pet.GetCombatStats()["attack"]
	steps := []struct{ mat, num, mainStat int }{{1, 1, 125}, {1, 2, 150}, {1, 4, 210}, {2, 8, 350}}
	for i, step := range steps {
		res, _, err := env.svc.PetEquModColor(ctx, 1, 100, int64(step.mat))
		if err != nil || res["flag"] != true || res["c"] != i+1 || res["num"] != step.num {
			t.Fatalf("tier %d res=%+v err=%v", i, res, err)
		}
		stored := env.items.items[100]
		if stored.ColorCode != i+2 || petEquipPropInt(stored.Properties, "mainPropNum1") != step.mainStat {
			t.Fatalf("tier %d stored code=%d props=%v", i, stored.ColorCode, stored.Properties)
		}
		dto, _, _ := env.svc.ItemClientState(ctx, 1, 100)
		if dto["color"] != i+1 {
			t.Fatalf("tier %d DTO color=%v", i, dto["color"])
		}
		if got := env.pets.pets[10].GetCombatStats()["attack"]; got != attack-100+step.mainStat {
			t.Fatalf("tier %d pet attack=%d want %d", i, got, attack-100+step.mainStat)
		}
	}
	if env.items.items[1] != nil || env.items.items[2] != nil || env.chars.characters[1].Money != 1_000_000-4*16000 {
		t.Fatalf("wrong cost, money=%d", env.chars.characters[1].Money)
	}
	if _, _, err := env.svc.PetEquModColor(ctx, 1, 100, 1); err == nil {
		t.Fatal("max colour must be rejected")
	}
}

func TestFIX41_ColourFailureAndMissingMaterial(t *testing.T) {
	ctx := context.Background()
	gear := fix41Gear(100, 5000, 0)
	gear.IsBound = true
	env := newFix41Env(t, fix41Pet(), gear, fix41Stack(1, petEquModColorLowTID, 1, 1))
	env.svc.SetRateProvider(fix41Rates{})
	res, char, err := env.svc.PetEquModColor(ctx, 1, 100, 1)
	if err != nil || res["flag"] != false || res["num"] != 1 || char == nil || env.items.items[100].ColorCode != 0 {
		t.Fatalf("failed roll res=%+v err=%v", res, err)
	}
	money := env.chars.characters[1].Money
	if _, _, err := env.svc.PetEquModColor(ctx, 1, 100, 1); err == nil || env.chars.characters[1].Money != money {
		t.Fatalf("missing material must not charge silver, err=%v", err)
	}
}
