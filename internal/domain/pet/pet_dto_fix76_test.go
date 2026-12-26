// FIX_76: every field the pet panel and the pet tooltip of both clients read is in the pet DTO.
package pet

import (
	"fmt"
	"testing"
)

func fix76Pet() *Pet {
	return &Pet{
		ID: 10, CharacterID: 1, TemplateID: 2246, Name: "Võ Sĩ Shiba", Level: 60, Experience: 5000, GrowRate: 2.2, GrowRateAdd: 0.13, UpgradeNum: 1,
		Life: 4321, AttrPoints: 17, AptStrength: 1500, AptAgility: 3600, AptStamina: 4000, AptIntelligence: 4800, AptEnergy: 3000,
		AptStrengthEx: 11, AptAgilityEx: 12, AptStaminaEx: 13, AptIntelligenceEx: 14, AptEnergyEx: 15,
		Property:     map[string]interface{}{"skill1": 2001, "skill3": "2003"},
		CreatureData: map[string]interface{}{"id": 2246, "name": "Võ Sĩ Shiba", "classId": 2, "qLevel": 3},
	}
}

func TestFIX76_PetDTOHasEveryPanelField(t *testing.T) {
	p := fix76Pet()
	p.RecalculateStats()
	data, ok := p.ToDTO()["data"].(map[string]interface{})
	if !ok {
		t.Fatal("no data block")
	}
	for key, want := range map[string]string{
		"id": "10", "tid": "2246", "petName": "Võ Sĩ Shiba", "close": "100", "life": "4321", "attLastPoint": "17", "upgradeNum": "1",
		"aptStrength": "1500", "aptAgility": "3600", "aptStamina": "4000", "aptIntelligence": "4800", "aptEnergy": "3000",
		"aptStrengthEx": "11", "aptAgilityEx": "12", "aptStaminaEx": "13", "aptIntelligenceEx": "14", "aptEnergyEx": "15",
		"growRate": "2.2", "growRateAdd": "0.13", "skill2": "-1", "skill15": "-1",
	} {
		if got := fmt.Sprint(data[key]); got != want {
			t.Errorf("%s = %s, want %s", key, got, want)
		}
	}
	for _, name := range []string{"Strength", "Agility", "Stamina", "Intelligence", "Energy"} {
		if got := petStatNumberValue(data["att"+name]); got <= 0 {
			t.Errorf("att%s = %v", name, data["att"+name])
		}
	}
	for slot, id := range map[string]int{"skill1": 2001, "skill3": 2003} {
		if fmt.Sprint(data[slot]) != fmt.Sprint(p.DisplaySkillID(id)) {
			t.Errorf("%s = %v", slot, data[slot])
		}
	}
	for _, key := range []string{"exp", "element", "binded", "state", "hpMax", "mpMax", "currentHp", "currentMp", "property", "creatureData"} {
		if data[key] == nil {
			t.Errorf("%s is missing", key)
		}
	}
	if _, ok := data["property"].(map[string]interface{}); !ok {
		t.Errorf("property is %T", data["property"])
	}
}
