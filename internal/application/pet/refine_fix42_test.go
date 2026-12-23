// FIX_42 service tests: aptitude wash, growth reroll, point refund, virtualization, element cost, evolution gate, feathering.
package pet

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type fix42Env struct {
	svc   *Service
	pets  *fix37PetRepo
	items *petEquipmentItemRepo
	chars *petGuardCharacterRepo
	feats *p3FeatureRepo
	roll  int
}

type fix42Souls map[int64]map[string]interface{}

func (s fix42Souls) PetSoulInfo(_ context.Context, petID int64) map[string]interface{} {
	return map[string]interface{}{"data": s[petID]}
}

func newFix42Env(t *testing.T, stacks map[int]int, pets ...*domainpet.Pet) *fix42Env {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	for table, rows := range map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":1526,"type":507,"propType":1,"proplNum":1,"color":4}`, `{"id":275,"type":507,"propType":2,"proplNum":1,"color":3}`,
			`{"id":1652,"type":507,"propType":2,"proplNum":1,"color":4}`, `{"id":1870,"type":507,"propType":4,"proplNum":1,"color":4}`,
			`{"id":2325,"type":507,"propType":7,"proplNum":1,"color":3}`, `{"id":2326,"type":507,"propType":7,"proplNum":1,"color":4}`,
			`{"id":3911,"type":550}`},
		"TBL_CREATURE": {
			`{"id":19,"class_id":5,"class_ids":10,"apt_strength":1000,"apt_agility":1000,"apt_stamina":1000,"apt_intelligence":1000,"apt_energy":1000,"att_strength":10}`,
			`{"id":1407,"class_id":5,"class_ids":10,"apt_strength":1500,"apt_agility":1500,"apt_stamina":1500,"apt_intelligence":1500,"apt_energy":1500}`,
			`{"id":77,"class_id":2,"class_ids":2,"apt_strength":800}`},
		"TBL_CREATURE_HANDBOOK": {`{"id":1,"relate_id":19,"evolution_id":1407,"active_num1":100}`},
	} {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, row := range rows {
			raw = append(raw, json.RawMessage(row))
		}
		if err := mgr.GetCache().LoadTable(table, raw); err != nil {
			t.Fatalf("LoadTable(%s): %v", table, err)
		}
	}
	env := &fix42Env{
		pets:  &fix37PetRepo{pets: map[int64]*domainpet.Pet{}},
		items: &petEquipmentItemRepo{items: map[int64]*domainitem.Item{}},
		chars: &petGuardCharacterRepo{characters: map[int64]*character.Character{1: {ID: 1, Money: 1_000_000, Gold: 1000, NpPoint: 100000}}},
		feats: &p3FeatureRepo{},
	}
	for _, p := range pets {
		env.pets.pets[p.ID] = p
	}
	for tid, count := range stacks {
		env.items.items[int64(tid)] = &domainitem.Item{ID: int64(tid), CharacterID: 1, TemplateID: tid, SlotType: domainitem.SlotTypeBag, SlotIndex: tid % 50, StackCount: count, ItemType: domainitem.ItemTypeMaterial}
	}
	env.svc = NewService(env.pets, zap.NewNop())
	env.svc.SetItemRepository(env.items)
	env.svc.SetItemService(appitem.NewService(env.items, zap.NewNop()))
	env.svc.SetCharacterRepository(env.chars)
	env.svc.SetStatFeatureRepository(env.feats)
	env.svc.SetGameDataManager(mgr)
	env.svc.SetFusionRollFunc(func(int) int { return env.roll })
	return env
}

func (e *fix42Env) char() *character.Character { return e.chars.characters[1] }

func (e *fix42Env) stack(tid int) int {
	if it := e.items.items[int64(tid)]; it != nil {
		return it.StackCount
	}
	return 0
}

func fix42Pet(id int64, tid int, grow float64) *domainpet.Pet {
	return &domainpet.Pet{ID: id, CharacterID: 1, TemplateID: tid, Level: 10, GrowRate: grow, AptStrength: 1000, AptStamina: 1000,
		Property: map[string]interface{}{"binded": 1}}
}

func TestFIX42_WashAptitude(t *testing.T) {
	ctx := context.Background()
	env := newFix42Env(t, map[int]int{275: 5, 1652: 5}, fix42Pet(1, 19, 1.5))
	env.roll = 0
	res, err := env.svc.WashAptitude(ctx, 1, 1, 275)
	if err != nil || res.Before != 1000 || res.Rolled != 800 || res.Value != 1000 || res.Item.Remaining != 4 {
		t.Fatalf("worse roll must keep the value: %+v err=%v", res, err)
	}
	env.roll = 350
	if res, err = env.svc.WashAptitude(ctx, 1, 1, 275); err != nil || res.Value != 1150 || env.pets.pets[1].AptStrength != 1150 {
		t.Fatalf("better roll: %+v err=%v", res, err)
	}
	env.roll = 0
	if res, err = env.svc.WashAptitude(ctx, 1, 1, 1652); err != nil || !res.Higher || res.Value != 1151 {
		t.Fatalf("advanced pill must raise: %+v err=%v", res, err)
	}
	env.pets.pets[1].AptStrength = 1200
	if _, err = env.svc.WashAptitude(ctx, 1, 1, 1652); err == nil || env.stack(1652) != 4 {
		t.Fatalf("maxed aptitude consumed the pill: err=%v left=%d", err, env.stack(1652))
	}
	env.pets.pets[1].Property["binded"] = 0
	if _, err = env.svc.WashAptitude(ctx, 1, 1, 275); err == nil || env.stack(275) != 3 {
		t.Fatalf("unbound pet accepted: err=%v left=%d", err, env.stack(275))
	}
	if _, err = env.svc.RerollGrowth(ctx, 1, 1, 275); err == nil {
		t.Fatal("wrong pill type accepted")
	}
}

func TestFIX42_RerollGrowthStaysInColorBand(t *testing.T) {
	ctx := context.Background()
	env := newFix42Env(t, map[int]int{1870: 5}, fix42Pet(1, 19, 1.8), fix42Pet(2, 19, 0.8), fix42Pet(3, 19, 2.0))
	env.roll = 1 << 20
	if res, err := env.svc.RerollGrowth(ctx, 1, 1, 1870); err != nil || res.Value != 2.0 || domainpet.ColorByGrowRate(res.Value) != 3 {
		t.Fatalf("growth=%+v err=%v", res, err)
	}
	for _, id := range []int64{2, 3} {
		if _, err := env.svc.RerollGrowth(ctx, 1, id, 1870); err == nil {
			t.Fatalf("pet %d must be rejected", id)
		}
	}
	if env.stack(1870) != 4 {
		t.Fatalf("pills left=%d", env.stack(1870))
	}
}

func TestFIX42_ResetPetPoints(t *testing.T) {
	ctx := context.Background()
	divine, wild := fix42Pet(1, 19, 1.5), fix42Pet(2, 77, 1.5)
	for _, p := range []*domainpet.Pet{divine, wild} {
		p.AttrPoints = 5
		p.AllocateAttributePoints(5, 0, 0, 0, 0)
	}
	env := newFix42Env(t, map[int]int{1526: 3}, divine, wild)
	if res, err := env.svc.ResetPetPoints(ctx, 1, 1, 1526); err != nil || res.Pet.AttrPoints != 5 || res.Pet.DistributedAttrPoints != 0 {
		t.Fatalf("reset=%+v err=%v", res, err)
	}
	if _, err := env.svc.ResetPetPoints(ctx, 1, 1, 1526); err == nil {
		t.Fatal("nothing to reset must be rejected")
	}
	if _, err := env.svc.ResetPetPoints(ctx, 1, 2, 1526); err == nil || env.stack(1526) != 2 {
		t.Fatalf("wild pet accepted: %v left=%d", err, env.stack(1526))
	}
}

func TestFIX42_VirtualizePet(t *testing.T) {
	ctx := context.Background()
	env := newFix42Env(t, map[int]int{2325: 9, 2326: 9}, fix42Pet(1, 19, 2.2), fix42Pet(2, 19, 2.2), fix42Pet(3, 19, 1.8), fix42Pet(4, 19, 2.2), fix42Pet(5, 19, 1.2), fix42Pet(6, 19, 2.2))
	if rate, stones := petEatRate(&domainpet.Pet{GrowRate: 2.2, CreatureData: map[string]interface{}{"classId": 5, "classIds": 10}}, &domainpet.Pet{GrowRate: 2.2, CreatureData: map[string]interface{}{"classId": 5, "classIds": 10}}, 5); rate != 100 || stones != 1 {
		t.Fatalf("rate=%v stones=%d", rate, stones)
	}
	res, err := env.svc.VirtualizePet(ctx, 1, 1, 2, 2326, 9, 1)
	if err != nil || !res.Success || res.Value != 250 || res.LuckUsed != 1 || env.stack(2326) != 8 || env.pets.pets[2] != nil {
		t.Fatalf("first=%+v err=%v stones=%d", res, err, env.stack(2326))
	}
	if got := env.pets.pets[1]; got.AptStrengthEx != 250 || got.AptStrength != 1000 {
		t.Fatalf("aptitude=%d+%d", got.AptStrength, got.AptStrengthEx)
	}
	res, err = env.svc.VirtualizePet(ctx, 1, 1, 3, 0, 0, 1)
	if err != nil || res.Success || !res.NeedChoice || res.Value != 100 || env.pets.pets[1].AptStrengthEx != 250 {
		t.Fatalf("second=%+v err=%v", res, err)
	}
	if res, err = env.svc.ConfirmVirtualizePet(ctx, 1, 1); err != nil || res.Value != 100 || env.pets.pets[1].AptStrengthEx != 100 {
		t.Fatalf("confirm=%+v err=%v", res, err)
	}
	if _, err = env.svc.ConfirmVirtualizePet(ctx, 1, 1); err == nil {
		t.Fatal("confirm twice must fail")
	}
	env.roll = 1 << 20
	if res, err = env.svc.VirtualizePet(ctx, 1, 1, 4, 0, 0, 1); err != nil || res.Success || res.NeedChoice || env.pets.pets[4] != nil {
		t.Fatalf("failure=%+v err=%v", res, err)
	}
	if _, err = env.svc.VirtualizePet(ctx, 1, 1, 5, 0, 0, 1); err == nil || env.pets.pets[5] == nil {
		t.Fatal("low quality material must be rejected and kept")
	}
	if _, err = env.svc.VirtualizePet(ctx, 1, 1, 6, 2325, 1, 1); err == nil {
		t.Fatal("purple stone with an orange material must be rejected")
	}
	env.svc.soulProvider = fix42Souls{6: {"1": map[string]interface{}{"id": 1}}}
	if _, err = env.svc.VirtualizePet(ctx, 1, 1, 6, 0, 0, 1); err == nil || env.pets.pets[6] == nil {
		t.Fatal("material with souls must be rejected and kept")
	}
}

func TestFIX42_ElementCostAndSameElement(t *testing.T) {
	env := newFix42Env(t, nil, fix42Pet(1, 19, 1.5))
	before := env.char().Money
	if _, err := env.svc.ElementPet(context.Background(), 1, 1, 2); err != nil {
		t.Fatal(err)
	}
	if spent := before - env.char().Money; spent != petElementCost(10) || spent <= 0 {
		t.Fatalf("spent=%d want %d", spent, petElementCost(10))
	}
	left := env.char().Money
	if _, err := env.svc.ElementPet(context.Background(), 1, 1, 2); err == nil || env.char().Money != left {
		t.Fatal("same element must be rejected for free")
	}
}

func TestFIX42_EvolutionGateAndFeatherRules(t *testing.T) {
	ctx := context.Background()
	env := newFix42Env(t, map[int]int{3911: 3}, fix42Pet(1, 19, 1.5), fix42Pet(2, 77, 1.5))
	for _, id := range []int64{1, 2} {
		if _, err := env.svc.EvolvePetWithHandbook(ctx, 1, id); err == nil {
			t.Fatalf("pet %d evolved without an active handbook entry", id)
		}
	}
	_ = env.feats.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{CharacterID: 1, FeatureKey: domainfeature.FeatureActivePet,
		State: map[string]interface{}{"1": map[string]interface{}{"activedNum": 100, "actived": true}}})
	if _, err := env.svc.FeatherPet(ctx, 1, 1, false); err == nil || env.char().NpPoint != 100000 {
		t.Fatal("unevolved pet must not feather")
	}
	if _, err := env.svc.EvolvePetWithHandbook(ctx, 1, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := env.svc.EvolvePetWithHandbook(ctx, 1, 1); err == nil {
		t.Fatal("evolved twice")
	}
	step := func(roll int, protect, success bool, round, stage int) {
		t.Helper()
		env.roll = roll
		res, err := env.svc.FeatherPet(ctx, 1, 1, protect)
		if err != nil || res.Success != success || res.Round != round || res.Stage != stage {
			t.Fatalf("feather=%+v err=%v want success=%v %d/%d", res, err, success, round, stage)
		}
	}
	step(0, false, true, 0, 1)
	step(0, false, true, 0, 2)
	step(99, true, false, 0, 2)
	if env.stack(3911) != 1 {
		t.Fatalf("charms left=%d want 1", env.stack(3911))
	}
	np := env.char().NpPoint
	if _, err := env.svc.FeatherPet(ctx, 1, 1, true); err == nil || env.char().NpPoint != np || env.stack(3911) != 1 {
		t.Fatal("missing charms must cost nothing")
	}
	step(99, false, false, 0, 0)
	res, err := env.svc.FeatherPetNextStep(ctx, 1, 1)
	if err != nil || res.Stage != 3 || env.char().Gold != 400 {
		t.Fatalf("gold step=%+v gold=%d err=%v", res, env.char().Gold, err)
	}
	if _, err = env.svc.FeatherPetNextStep(ctx, 1, 1); err == nil || env.char().Gold != 400 {
		t.Fatal("gold step without gold must fail for free")
	}
	for stage := 4; stage <= 8; stage++ {
		step(0, false, true, 0, stage)
	}
	step(0, false, true, 1, 0)
	if env.pets.pets[1].Property["aptStrengthEvolution"] == nil {
		t.Fatal("feather aptitude not stored")
	}
}

func TestFIX42_ContractExpRolls(t *testing.T) {
	env := newFix42Env(t, nil)
	for roll, want := range map[int]int{0: 60, 5: 40, 19: 40, 20: 20, 99: 20} {
		env.roll = roll
		if got := env.svc.rollContractExp(); got != want {
			t.Fatalf("roll %d exp=%d want %d", roll, got, want)
		}
	}
}

func TestFIX42_FusionRejectsSubPetWithSouls(t *testing.T) {
	env := newFix42Env(t, nil, fix42Pet(1, 19, 1.0), fix42Pet(2, 19, 1.0), fix42Pet(3, 19, 1.0), fix42Pet(4, 19, 1.0), fix42Pet(5, 19, 1.0))
	env.svc.soulProvider = fix42Souls{4: {"1": map[string]interface{}{"id": 1}}}
	if _, err := env.svc.FusePetsBatch(context.Background(), 1, 1, []int64{2, 3, 4, 5}, false); err == nil || len(env.pets.pets) != 5 {
		t.Fatalf("fusion err=%v pets=%d", err, len(env.pets.pets))
	}
}
