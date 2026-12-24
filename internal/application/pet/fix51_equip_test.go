// FIX_51: pet gear tab. Every page needs bound gear, a failed write gives material, silver and gold back, and the pet that
// wears the piece gets its new stats at once.
package pet

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix51Env struct {
	svc   *Service
	items *memrepo.Items
	chars *memrepo.Characters
	pets  *openSkillPetRepo
}

func fix51GameData(t *testing.T) *gamedata.Manager {
	return memrepo.GameData(t, map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {
			`{"id":5000,"kind":9,"position":50,"reqLevel":40,"reqClass":"|2|","nextEquTid":5100,"mainProp1":4,"mainPropNum1":100,"mainProp2":1,"mainPropNum2":200,"prop1":8,"propNum1":10,"bindPropNum":10,"color":-1}`,
			`{"id":5100,"kind":9,"position":50,"reqLevel":50,"reqClass":"|2|","mainProp1":4,"mainPropNum1":200,"mainProp2":1,"mainPropNum2":400,"prop1":8,"propNum1":20,"bindPropNum":20,"color":-1}`,
		},
		"TBL_SUBLIMATION_PET": {`{"id":1,"rate":100,"item_num1":3,"item_num2":3,"prop1":4,"prop_num1":150}`},
	})
}

func newFix51Env(t *testing.T, bound bool) *fix51Env {
	t.Helper()
	gear := &domainitem.Item{ID: 100, CharacterID: 1, TemplateID: 5000, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: 0,
		StackCount: 1, IsBound: bound, ColorCode: 4, Properties: map[string]interface{}{"color": "3", "q": 20, "quality": 20, "preNameType": 5,
			"mainProp1": 4, "mainPropNum1": 100, "mainProp2": 1, "mainPropNum2": 200}}
	rows := []*domainitem.Item{gear}
	for i, tid := range []int{petEquLevelUpItemTID, petEquModColorHighTID, petEquModBindItemTID, petEquModPreItemTID, appitem.RestrainDustTID} {
		row := fix41Stack(int64(i+1), tid, i+1, 99)
		row.CharacterID = 1
		rows = append(rows, row)
	}
	dust := fix41Stack(6, appitem.SublimeDustTID, 6, 2)
	dust.CharacterID = 1
	env := &fix51Env{
		items: memrepo.NewItems(append(rows, dust)...),
		chars: memrepo.NewCharacters(&character.Character{ID: 1, Money: 1_000_000, Gold: 100}),
		pets:  &openSkillPetRepo{pets: map[int64]*domainpet.Pet{10: fix41Pet()}},
	}
	data := fix51GameData(t)
	itemSvc := appitem.NewService(env.items, zap.NewNop())
	itemSvc.SetCharacterRepository(env.chars)
	itemSvc.SetGameDataManager(data)
	env.svc = NewService(env.pets, zap.NewNop())
	env.svc.SetItemRepository(env.items)
	env.svc.SetCharacterRepository(env.chars)
	env.svc.SetItemService(itemSvc)
	env.svc.SetGameDataManager(data)
	env.svc.SetRateProvider(fix41Rates{[4]int{100, 100, 100, 100}})
	return env
}

func (e *fix51Env) pages() map[string]func() error {
	ctx := context.Background()
	return map[string]func() error{
		"level":   func() error { _, _, err := e.svc.PetEquLevelUp(ctx, 1, 100, 1); return err },
		"colour":  func() error { _, _, err := e.svc.PetEquModColor(ctx, 1, 100, 2); return err },
		"bind":    func() error { _, _, err := e.svc.PetEquModBind(ctx, 1, 100, 3); return err },
		"pre":     func() error { _, _, err := e.svc.PetEquModPre(ctx, 1, 100, 4); return err },
		"sublime": func() error { _, err := e.svc.SublimePetEquip(ctx, 1, 100, 6, true); return err },
	}
}

func (e *fix51Env) goods() int {
	total := 0
	for _, tid := range []int{petEquLevelUpItemTID, petEquModColorHighTID, petEquModBindItemTID, petEquModPreItemTID, appitem.SublimeDustTID} {
		total += e.items.Total(tid)
	}
	return total
}

func TestFIX51_PetGearPagesNeedBoundGearAndRefund(t *testing.T) {
	for name := range newFix51Env(t, true).pages() {
		loose := newFix51Env(t, false)
		if err := loose.pages()[name](); err == nil || loose.goods() != 398 || loose.chars.Get(1).Money != 1_000_000 {
			t.Fatalf("%s: unbound gear err=%v goods=%d", name, err, loose.goods())
		}
		ok := newFix51Env(t, true)
		if err := ok.pages()[name](); err != nil || ok.goods() >= 398 {
			t.Fatalf("%s: err=%v goods=%d", name, err, ok.goods())
		}
		for step := 1; step <= 2; step++ {
			broken := newFix51Env(t, true)
			broken.items.FailNext(step)
			err := broken.pages()[name]()
			char := broken.chars.Get(1)
			if err != nil && (broken.goods() != 398 || char.Money != 1_000_000 || char.Gold != 100) {
				t.Fatalf("%s write %d: err=%v goods=%d money=%d gold=%d", name, step, err, broken.goods(), char.Money, char.Gold)
			}
		}
	}
}

func TestFIX51_PetSublimeBuysDustAndRestrainChecksElement(t *testing.T) {
	ctx := context.Background()
	env := newFix51Env(t, true)
	if _, err := env.svc.EquipPetItem(ctx, 1, 10, 100); err != nil {
		t.Fatal(err)
	}
	before := env.pets.pets[10].GetCombatStats()["attack"]
	if _, err := env.svc.RestrainPetEquip(ctx, 1, 100, 5, 3, false); err == nil {
		t.Fatal("restrain before sublimation")
	}
	ask, err := env.svc.SublimePetEquip(ctx, 1, 100, 6, false)
	if err != nil || ask.NeedConfirm != 5 || env.items.Total(appitem.SublimeDustTID) != 2 {
		t.Fatalf("one dust is missing: %+v %v", ask, err)
	}
	res, err := env.svc.SublimePetEquip(ctx, 1, 100, 6, true)
	if err != nil || env.chars.Get(1).Gold != 95 || env.items.Total(appitem.SublimeDustTID) != 0 || res.DustRemaining == nil || *res.DustRemaining != 0 {
		t.Fatalf("sublime %+v %v", res, err)
	}
	if after := env.pets.pets[10].GetCombatStats()["attack"]; after != before+150 {
		t.Fatalf("pet attack %d -> %d", before, after)
	}
	if _, err = env.svc.RestrainPetEquip(ctx, 1, 100, 5, 1, false); err == nil {
		t.Fatal("the same element was sold again")
	}
	if _, err = env.svc.RestrainPetEquip(ctx, 1, 100, 5, 4, false); err != nil || env.items.Total(appitem.RestrainDustTID) != 98 {
		t.Fatalf("restrain: %v", err)
	}
}
