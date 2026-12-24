// Refined energy-stone skills: two or more stones with the same skill across a pet's equipment activate it.
// A stone passive (60901-60938) adds its buff to the pet. An attribute skill swaps the pet's own base skill for
// the ex_stone_sid version (of the gear-enhanced skill when gear enhances it): active skills through Pet.StoneSkills in battle, passive ones by adding their buff here.
package statfeature

import (
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

const (
	petStoneEnergySlot      = "1"
	petStoneSkillActivation = 2
	buffPropReducePhysical  = 41
	buffPropReduceMagic     = 42
	petPropReducePhysical   = 59
	petPropReduceMagic      = 60
)

func petStoneInlayEntry(raw interface{}) (stoneID, skillID int) {
	if entry, ok := raw.(map[string]interface{}); ok {
		stoneID, _ = intValue(entry["g"])
		skillID, _ = intValue(entry["s"])
		return stoneID, skillID
	}
	stoneID, _ = intValue(raw)
	return stoneID, 0
}

func (s *Service) applyPetStoneSkills(bonuses *domainpet.EquipmentStatBonuses, p *domainpet.Pet, counts map[int]int) {
	empowered := map[int]int{}
	for skillID, count := range counts {
		if count < petStoneSkillActivation {
			continue
		}
		tpl := s.gameDataManager.GetSkill(skillID)
		if tpl == nil {
			continue
		}
		target := int(tpl.ExStoneSid)
		effectiveID := p.EffectiveSkillID(skillID)
		if enhanced := s.gameDataManager.GetSkill(effectiveID); enhanced != nil && int(enhanced.ExStoneSid) > 0 {
			target = int(enhanced.ExStoneSid)
		}
		if target <= 0 {
			s.applyPetStoneBuff(bonuses, tpl)
			continue
		}
		stoneTpl := s.gameDataManager.GetSkill(target)
		if stoneTpl == nil || !p.HasSkill(skillID) {
			continue
		}
		if int(tpl.Kind) == 2 {
			if !s.applyPetStoneBuff(bonuses, stoneTpl) {
				continue
			}
		}
		empowered[skillID] = target
		empowered[effectiveID] = target
	}
	p.SetStoneSkills(empowered)
}

func (s *Service) applyPetStoneBuff(bonuses *domainpet.EquipmentStatBonuses, tpl *models.SkillTemplate) bool {
	if int(tpl.Kind) != 2 || tpl.BuffID <= 0 {
		return false
	}
	buff := s.gameDataManager.GetBuff(int(tpl.BuffID))
	if buff == nil {
		return false
	}
	props := []float64{buff.Prop1, buff.Prop2, buff.Prop3, buff.Prop4, buff.Prop5, buff.Prop6}
	values := []float64{buff.PropNum1, buff.PropNum2, buff.PropNum3, buff.PropNum4, buff.PropNum5, buff.PropNum6}
	for i, raw := range props {
		applyPetStoneBuffProp(bonuses, int(raw), values[i], int(buff.PercentFlag) == 1)
	}
	return true
}

func applyPetStoneBuffProp(bonuses *domainpet.EquipmentStatBonuses, propID int, value float64, percent bool) {
	switch propID {
	case buffPropReducePhysical:
		propID = petPropReducePhysical
	case buffPropReduceMagic:
		propID = petPropReduceMagic
	case 1, 2, 4, 5, 6, 7, 8, 9, 11:
		if percent {
			bonuses.AddPercentFloat(propID, value)
			return
		}
	}
	applyNormalizedPetFeatureProp(bonuses, propID, value)
}
