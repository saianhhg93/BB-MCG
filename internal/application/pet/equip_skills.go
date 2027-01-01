// Skill enhancement from the attribute gear in slots 7 and 8 (Thuộc tính I and II).
//
// A set names the skill it enhances (data_tbl_equipt_suit.si_code_name). Purple gear turns that skill into its ex_sid1
// row and orange gear into its ex_sid3 row; with both slots on the same skill the better colour wins.
package pet

import (
	"context"
	"strings"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

const (
	petEquDisplayPurple = 3
	petEquDisplayOrange = 4
)

func (s *Service) syncPetEquipSkills(ctx context.Context, p *domainpet.Pet) {
	if p == nil || s.itemRepo == nil || s.gameDataManager == nil {
		return
	}
	nowMs := s.now().UnixMilli()
	colors := map[string]int{}
	for _, slot := range []int{domainpet.AttributeOneEquipSlot, domainpet.AttributeTwoEquipSlot} {
		itemID := p.EquipmentItemID(slot)
		if itemID <= 0 {
			continue
		}
		item, err := s.itemRepo.FindByID(ctx, itemID)
		if err != nil || item == nil || item.CharacterID != p.CharacterID || domainitem.IsExpiredAt(item, nowMs) {
			continue
		}
		if code := s.petEquSkillCode(item); code != "" {
			colors[code] = max(colors[code], petEquDisplayColor(item))
		}
	}
	p.SetEquipSkills(s.enhancedPetSkills(p, colors))
}

func (s *Service) petEquSkillCode(item *domainitem.Item) string {
	template := s.gameDataManager.GetEquipment(item.TemplateID)
	if template == nil || template.SuitID <= 0 {
		return ""
	}
	suit := s.gameDataManager.GetEquiptSuit(int(template.SuitID))
	if suit == nil {
		return ""
	}
	return strings.TrimSpace(suit.SiCodeName)
}

func (s *Service) enhancedPetSkills(p *domainpet.Pet, colors map[string]int) map[int]int {
	if len(colors) == 0 {
		return nil
	}
	enhanced := map[int]int{}
	for _, learned := range p.LearnedSkillSlots() {
		skill := s.gameDataManager.GetSkill(learned.ID)
		if skill == nil {
			continue
		}
		target := enhancedSkillID(skill, colors[strings.TrimSpace(skill.CodeName)])
		if target > 0 && s.gameDataManager.GetSkill(target) != nil {
			enhanced[learned.ID] = target
		}
	}
	return enhanced
}

func enhancedSkillID(skill *models.SkillTemplate, displayColor int) int {
	switch {
	case displayColor >= petEquDisplayOrange:
		return int(skill.ExSid3)
	case displayColor == petEquDisplayPurple:
		return int(skill.ExSid1)
	default:
		return 0
	}
}
