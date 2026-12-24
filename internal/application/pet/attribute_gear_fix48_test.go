// FIX_48 regression tests over all 476 pieces of Thuộc tính I and II gear (238 sets): each of the 167 sets that name a
// skill enhances it at every level, the other 71 change nothing, and a pet that can wear a set can own its skill.
package pet

import (
	"context"
	"strings"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/petseed"
)

type fix48Family map[int]*models.SkillTemplate

func fix48Families(t *testing.T, data *gamedata.Manager) map[string]fix48Family {
	t.Helper()
	families := map[string]fix48Family{}
	for _, id := range petseed.GearSkillIDs(t) {
		skill := data.GetSkill(id)
		if skill.ExSid1 <= 0 || skill.ExSid3 <= 0 {
			continue
		}
		code := strings.TrimSpace(skill.CodeName)
		if families[code] == nil {
			families[code] = fix48Family{}
		}
		families[code][int(skill.Level)] = skill
	}
	return families
}

func fix48Env(t *testing.T, data *gamedata.Manager, gear *models.EquiptTemplateTemplate, color, skill int) *fix41Env {
	t.Helper()
	pet := fix41Pet()
	pet.Level = 160
	pet.Property["skill1"] = skill
	if classes := gear.ParsePipeDelimitedInts(gear.ReqClass); len(classes) > 0 {
		pet.CreatureData["classId"] = classes[0]
	}
	if templates := gear.ParsePipeDelimitedInts(gear.ReqClassID); len(templates) > 0 {
		pet.TemplateID = templates[0]
	}
	item := fix41Gear(100, int(gear.ID), 0)
	item.Properties = map[string]interface{}{"color": color}
	env := newFix41Env(t, pet, item)
	env.svc.SetGameDataManager(data)
	return env
}

func TestFix48_EveryAttributeGearEnhancesItsSkill(t *testing.T) {
	ctx, data := context.Background(), petseed.Manager(t)
	families := fix48Families(t, data)
	sets, plain, skills := map[int]bool{}, map[int]bool{}, map[string]bool{}
	for _, id := range petseed.GearIDs(t) {
		gear := data.GetEquipment(id)
		code := strings.TrimSpace(data.GetEquiptSuit(int(gear.SuitID)).SiCodeName)
		if code == "" {
			plain[int(gear.SuitID)] = true
			env := fix48Env(t, data, gear, 4, 6903)
			if res, err := env.svc.EquipPetItem(ctx, 1, 10, 100); err != nil || res.Pet.EffectiveSkillID(6903) != 6903 {
				t.Fatalf("gear %d %s names no skill: err %v", id, gear.Name, err)
			}
			continue
		}
		sets[int(gear.SuitID)], skills[code] = true, true
		if len(families[code]) != 3 {
			t.Fatalf("gear %d %s: skill %s has levels %v", id, gear.Name, code, families[code])
		}
		for level, base := range families[code] {
			for color, want := range map[int]int{2: int(base.ID), 3: int(base.ExSid1), 4: int(base.ExSid3)} {
				env := fix48Env(t, data, gear, color, int(base.ID))
				res, err := env.svc.EquipPetItem(ctx, 1, 10, 100)
				if err != nil {
					t.Fatalf("gear %d %s: %v", id, gear.Name, err)
				}
				got := data.GetSkill(res.Pet.EffectiveSkillID(int(base.ID)))
				if int(got.ID) != want || int(got.Level) != level {
					t.Fatalf("gear %d %s colour %d: skill %d becomes %d, want %d", id, gear.Name, color, int(base.ID), int(got.ID), want)
				}
				if mark := map[int]string{3: "◆", 4: "★"}[color]; !strings.HasPrefix(got.Name, mark) || !strings.HasSuffix(got.Name, mark) {
					t.Fatalf("gear %d colour %d shows %q", id, color, got.Name)
				}
				if domainpet.SWFSafeSkillID(want) != want {
					t.Fatalf("skill %d %s is shown under another name on Flash", want, got.Name)
				}
				if off, err := env.svc.UnequipPetItem(ctx, 1, 10, 100); err != nil || off.Pet.EffectiveSkillID(int(base.ID)) != int(base.ID) {
					t.Fatalf("gear %d %s off: err %v", id, gear.Name, err)
				}
			}
		}
	}
	if len(sets) != 167 || len(plain) != 71 || len(skills) != 28 {
		t.Fatalf("%d sets with a skill, %d without, %d skills", len(sets), len(plain), len(skills))
	}
}

func TestFix48_WearersCanOwnTheSkillOfTheirGear(t *testing.T) {
	data := petseed.Manager(t)
	families, checked := fix48Families(t, data), map[string]bool{}
	books := map[string]int{"SKILL474501": 1563, "SKILL503401": 2122, "SKILL506801": 2264}
	for _, id := range petseed.GearIDs(t) {
		gear := data.GetEquipment(id)
		code := strings.TrimSpace(data.GetEquiptSuit(int(gear.SuitID)).SiCodeName)
		wearers := gear.ParsePipeDelimitedInts(gear.ReqClassID)
		if code == "" || checked[code+gear.ReqClassID] {
			continue
		}
		checked[code+gear.ReqClassID] = true
		if book := books[code]; book > 0 {
			class := gear.ParsePipeDelimitedInts(gear.ReqClass)[0]
			b := newFix47BookBench(t, book)
			b.svc.SetGameDataManager(data)
			b.pets.pets[10].TemplateID = wearers[0]
			b.pets.pets[10].CreatureData["classId"], b.pets.pets[10].CreatureData["classIds"] = class, class
			if res, err := b.learn(); err != nil || res.SkillID != int(families[code][1].ID) {
				t.Errorf("%s: pet %d cannot learn %s from book %d: %v", gear.Name, wearers[0], code, book, err)
			}
			continue
		}
		pet := fix41Pet()
		pet.TemplateID = wearers[0]
		env := newFix41Env(t, pet, []*domainitem.Item{}...)
		env.svc.SetGameDataManager(data)
		env.svc.seedDefaultPetSkills(pet)
		owns := false
		for _, learned := range pet.LearnedSkillSlots() {
			skill := data.GetSkill(learned.ID)
			owns = owns || skill != nil && strings.TrimSpace(skill.CodeName) == code
		}
		if !owns {
			t.Errorf("%s: a new pet %d does not have %s (%s)", gear.Name, wearers[0], families[code][1].Name, code)
		}
	}
}
