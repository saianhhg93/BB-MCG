// FIX_41 service tests: pet star pills (2.2 + 0.13), protection/reset rules, star clear, and skill level 1->2->3.
package pet

import (
	"context"
	"encoding/json"
	"math"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type fix41Env struct {
	svc   *Service
	pets  *openSkillPetRepo
	items *petEquipmentItemRepo
	chars *petGuardCharacterRepo
}

func newFix41Env(t *testing.T, pet *domainpet.Pet, items ...*domainitem.Item) *fix41Env {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	load := func(table string, rows ...string) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			raw = append(raw, json.RawMessage(row))
		}
		if err := mgr.GetCache().LoadTable(table, raw); err != nil {
			t.Fatalf("LoadTable(%s): %v", table, err)
		}
	}
	load("TBL_ITEM_TEMPLATE",
		`{"id":408,"type":507,"useType":4,"propType":3,"proplNum":13}`,
		`{"id":2276,"type":507,"useType":4,"propType":6,"proplNum":1}`,
		`{"id":2245,"type":507,"useType":4,"propType":5,"proplNum":1}`,
		`{"id":1367,"type":550,"useType":4}`)
	load("TBL_SKILL",
		`{"id":7017,"name":"Trảm Linh","code_name":"S1","level":1,"kind":2,"cre_kind":"2|3","buff_id":901}`,
		`{"id":7018,"name":"Trảm Linh","code_name":"S1","level":2,"kind":2,"cre_kind":"2|3","buff_id":902}`,
		`{"id":7019,"name":"Trảm Linh","code_name":"S1","level":3,"kind":2,"cre_kind":"2|3","buff_id":903}`,
		`{"id":9018,"name":"Trảm Linh","code_name":"S1","level":2,"kind":2,"cre_kind":"","buff_id":901}`)
	load("TBL_BUFF",
		`{"id":901,"prop1":4,"prop_num1":100}`,
		`{"id":902,"prop1":4,"prop_num1":200}`,
		`{"id":903,"prop1":4,"prop_num1":400}`)
	rows := make([]string, 0, 8)
	for slot := 0; slot < 8; slot++ {
		row, _ := json.Marshal(map[string]interface{}{"id": 5000 + slot, "kind": 9, "position": 50 + slot, "reqLevel": 40,
			"reqClass": "|2|", "mainProp1": 4, "mainPropNum1": 100, "mainProp2": 1, "mainPropNum2": 200, "color": -1})
		rows = append(rows, string(row))
	}
	load("TBL_EQUIPT_TEMPLATE", rows...)

	env := &fix41Env{
		pets:  &openSkillPetRepo{pets: map[int64]*domainpet.Pet{pet.ID: pet}},
		items: &petEquipmentItemRepo{items: map[int64]*domainitem.Item{}},
		chars: &petGuardCharacterRepo{characters: map[int64]*character.Character{1: {ID: 1, Money: 1_000_000}}},
	}
	for _, it := range items {
		it.CharacterID = 1
		env.items.items[it.ID] = it
	}
	env.svc = NewService(env.pets, zap.NewNop())
	env.svc.SetItemRepository(env.items)
	env.svc.SetCharacterRepository(env.chars)
	itemSvc := appitem.NewService(env.items, zap.NewNop())
	itemSvc.SetCharacterRepository(env.chars)
	env.svc.SetItemService(itemSvc)
	env.svc.SetGameDataManager(mgr)
	return env
}

func fix41Pet() *domainpet.Pet {
	return &domainpet.Pet{
		ID: 10, CharacterID: 1, TemplateID: 2246, Name: "Võ Sĩ Shiba", Level: 60, GrowRate: 2.2,
		AptStrength: 1500, AptAgility: 3600, AptStamina: 4000, AptIntelligence: 4800, AptEnergy: 3000,
		Property:     map[string]interface{}{},
		CreatureData: map[string]interface{}{"id": 2246, "classId": 2, "qLevel": 3},
	}
}

func fix41Stack(id int64, tid, slot, count int) *domainitem.Item {
	return &domainitem.Item{ID: id, TemplateID: tid, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: slot, StackCount: count}
}

func TestFIX41_StarPillRaisesGrowthAndStats(t *testing.T) {
	ctx := context.Background()
	env := newFix41Env(t, fix41Pet(), fix41Stack(1, 408, 0, 2))
	before, _ := env.svc.GetPetDetail(ctx, 1, 10)
	oldAttack, oldHP := before.GetCombatStats()["attack"], before.MaxHP

	res, err := env.svc.UpgradeStar(ctx, 1, 10, 1, 0)
	if err != nil || !res.Success || res.StarItem.Remaining != 1 {
		t.Fatalf("UpgradeStar res=%+v err=%v", res, err)
	}
	after, _ := env.svc.GetPetDetail(ctx, 1, 10)
	if after.UpgradeNum != 1 || after.GrowRate != 2.2 || after.GrowRateAdd != 0.13 {
		t.Fatalf("want 2.2 + 0.13 at 1 star, got %v + %v at %d", after.GrowRate, after.GrowRateAdd, after.UpgradeNum)
	}
	if after.GetCombatStats()["attack"] <= oldAttack || after.MaxHP <= oldHP {
		t.Fatalf("combat stats did not rise: attack %d->%d hp %d->%d", oldAttack, after.GetCombatStats()["attack"], oldHP, after.MaxHP)
	}
	data := after.ToDTO()["data"].(map[string]interface{})
	if data["growRateAdd"] != 0.13 || data["property"].(map[string]interface{})["growRateAdd"] != 0.13 {
		t.Fatalf("growRateAdd missing from DTO: %v", data["growRateAdd"])
	}
}

func TestFIX41_StarFailureSafeAndClear(t *testing.T) {
	ctx := context.Background()
	pet := fix41Pet()
	for i := 0; i < 8; i++ {
		pet.AddStarGrowth(0.13)
	}
	pet.GrowRateAdd += 0.05
	env := newFix41Env(t, pet, fix41Stack(1, 408, 0, 9), fix41Stack(2, 2276, 1, 1), fix41Stack(3, 2245, 2, 1))
	env.svc.SetFusionRollFunc(func(int) int { return 99 })

	res, err := env.svc.UpgradeStar(ctx, 1, 10, 1, 2)
	if err != nil || res.Success || res.Reset || res.Pet.UpgradeNum != 8 || res.SafeItem == nil || res.SafeItem.Remaining != 0 {
		t.Fatalf("protected failure res=%+v err=%v", res, err)
	}
	res, err = env.svc.UpgradeStar(ctx, 1, 10, 1, 0)
	if err != nil || !res.Reset || res.Pet.UpgradeNum != 0 || math.Abs(res.Pet.GrowRateAdd-0.05) > 1e-9 {
		t.Fatalf("unprotected failure should reset stars only, res=%+v err=%v", res, err)
	}
	if _, err := env.svc.ClearStars(ctx, 1, 10, 3); err == nil || env.items.items[3] == nil {
		t.Fatalf("clearing a 0 star pet must fail and keep the item, err=%v", err)
	}
	env.svc.SetFusionRollFunc(func(int) int { return 0 })
	if _, err := env.svc.UpgradeStar(ctx, 1, 10, 1, 0); err != nil {
		t.Fatal(err)
	}
	if res, err := env.svc.ClearStars(ctx, 1, 10, 3); err != nil || res.Pet.UpgradeNum != 0 || env.items.items[3] != nil {
		t.Fatalf("ClearStars res=%+v err=%v", res, err)
	}
	if _, err := env.svc.UpgradeStar(ctx, 1, 10, 999, 0); err == nil {
		t.Fatal("missing pill must be rejected")
	}
}

func TestFIX41_StarMilestoneAndMax(t *testing.T) {
	pet := fix41Pet()
	pet.UpgradeNum = 12
	if got := pet.EffectiveGrowRateAdd(); got != 0.4 {
		t.Fatalf("12 star milestone = %v, want 0.4", got)
	}
	env := newFix41Env(t, pet, fix41Stack(1, 408, 0, 1))
	if _, err := env.svc.UpgradeStar(context.Background(), 1, 10, 1, 0); err == nil || env.items.items[1].StackCount != 1 {
		t.Fatalf("max star must reject without consuming, err=%v", err)
	}
}

func TestFIX41_StarConcurrentRequestsSpendOnePillOnce(t *testing.T) {
	env := newFix41Env(t, fix41Pet(), fix41Stack(1, 408, 0, 1))
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = env.svc.UpgradeStar(context.Background(), 1, 10, 1, 0)
		}()
	}
	wg.Wait()
	if pet := env.pets.pets[10]; pet.UpgradeNum != 1 || pet.GrowRateAdd != 0.13 {
		t.Fatalf("one pill gave %d stars / +%v", pet.UpgradeNum, pet.GrowRateAdd)
	}
}

func TestFIX41_SkillUpgradeToLevelThree(t *testing.T) {
	ctx := context.Background()
	pet := fix41Pet()
	pet.Property["skill1"] = 7017
	env := newFix41Env(t, pet, fix41Stack(1, 1367, 0, 2), fix41Stack(2, 1367, 1, 3))
	base, _ := env.svc.GetPetDetail(ctx, 1, 10)
	attack := base.GetCombatStats()["attack"]

	res, err := env.svc.UpgradePetSkill(ctx, 1, 10, 1)
	if err != nil || res.SkillID != 7018 || res.Level != 2 || res.Books[0].Remaining != 1 {
		t.Fatalf("1->2 res=%+v err=%v", res, err)
	}
	if got := res.Pet.GetCombatStats()["attack"]; got <= attack {
		t.Fatalf("passive stat not recalculated: %d -> %d", attack, got)
	}
	res, err = env.svc.UpgradePetSkill(ctx, 1, 10, 1)
	if err != nil || res.SkillID != 7019 || len(res.Books) != 2 || env.items.items[1] != nil || env.items.items[2].StackCount != 1 {
		t.Fatalf("2->3 res=%+v err=%v", res, err)
	}
	if _, err := env.svc.UpgradePetSkill(ctx, 1, 10, 1); err == nil || env.items.items[2].StackCount != 1 {
		t.Fatalf("level 3 must be final, err=%v", err)
	}
	if got := petSkillSlotValue(env.pets.pets[10], 1); got != 7019 {
		t.Fatalf("persisted skill = %d", got)
	}
}

func TestFIX41_SkillUpgradeNeedsBooks(t *testing.T) {
	pet := fix41Pet()
	pet.Property["skill1"] = 7018
	env := newFix41Env(t, pet, fix41Stack(1, 1367, 0, 2))
	if _, err := env.svc.UpgradePetSkill(context.Background(), 1, 10, 1); err == nil {
		t.Fatal("2->3 with 2 books must fail")
	}
	if petSkillSlotValue(env.pets.pets[10], 1) != 7018 || env.items.items[1].StackCount != 2 {
		t.Fatal("failed upgrade changed pet or books")
	}
}
