// Pet skill book tier validation, TBL_SKILL_POOL eligibility, and Super Skill slot replacement.
package pet

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
)

type PetSkillSlotUpdate struct {
	Key     string
	SkillID int
}

const (
	skillTierBase  = 1
	skillTierMid   = 2
	skillTierHigh  = 3
	skillTierSuper = 4
)

func skillTierInfo(name string) (string, int) {
	trimmed := strings.TrimSpace(name)
	switch {
	case strings.HasSuffix(trimmed, " Siêu Cấp"):
		return strings.TrimSpace(strings.TrimSuffix(trimmed, " Siêu Cấp")), skillTierSuper
	case strings.HasSuffix(trimmed, " Cao Cấp"):
		return strings.TrimSpace(strings.TrimSuffix(trimmed, " Cao Cấp")), skillTierHigh
	case strings.HasSuffix(trimmed, " Trung Cấp"):
		return strings.TrimSpace(strings.TrimSuffix(trimmed, " Trung Cấp")), skillTierMid
	case strings.HasSuffix(trimmed, " Sơ Cấp"):
		return strings.TrimSpace(strings.TrimSuffix(trimmed, " Sơ Cấp")), skillTierBase
	default:
		return trimmed, skillTierBase
	}
}

func (s *Service) resolvePetSkillBookSkillForPet(p *domainpet.Pet, bookTemplate *models.ItemTemplateTemplate) *models.SkillTemplate {
	if s == nil || s.gameDataManager == nil || bookTemplate == nil {
		return nil
	}

	if bookTemplate.SkillID > 0 {
		if skill := s.gameDataManager.GetSkill(int(bookTemplate.SkillID)); skill != nil {
			return skill
		}
	}

	if int(bookTemplate.PropType) > 0 {
		poolRows := s.gameDataManager.GetSkillPoolByPI(int(bookTemplate.PropType))
		if len(poolRows) > 0 {
			owned := make(map[int]bool)
			for slot := 1; slot <= domainpet.TotalPetSkillSlots; slot++ {
				if sid := petSkillSlotValue(p, slot); sid > 0 {
					owned[sid] = true
				}
			}
			candidates := make([]*models.SkillTemplate, 0, len(poolRows))
			unowned := make([]*models.SkillTemplate, 0, len(poolRows))
			for _, sp := range poolRows {
				if sp == nil || int(sp.Si) <= 0 {
					continue
				}
				skill := s.gameDataManager.GetSkill(int(sp.Si))
				if skill == nil {
					continue
				}
				candidates = append(candidates, skill)
				if !owned[skill.GetID()] {
					unowned = append(unowned, skill)
				}
			}
			if len(unowned) > 0 {
				if len(unowned) == 1 {
					return unowned[0]
				}
				return unowned[rand.Intn(len(unowned))]
			}
			if len(candidates) > 0 {
				return candidates[0]
			}
		}
	}

	return s.resolvePetSkillBookSkill(bookTemplate)
}

func (s *Service) petCanLearnBookAndSkill(p *domainpet.Pet, book *models.ItemTemplateTemplate, skill *models.SkillTemplate) bool {
	if p == nil || skill == nil {
		return false
	}
	if book != nil && strings.TrimSpace(book.ReqClass) != "" {
		petClass := s.petSkillClassID(p)
		allowed := parsePipeClassSet(book.ReqClass)
		if len(allowed) > 0 && petClass > 0 {
			if !allowed[petClass] {
				if !(petClass == 7 && len(allowed) >= 5) {
					return false
				}
			}
		}
		if int(book.ProplNum) > 0 && s.petSkillQualityLevel(p) < int(book.ProplNum) {
			return false
		}
		return true
	}
	return s.petCanLearnSkillTemplate(p, skill)
}

func parsePipeClassSet(raw string) map[int]bool {
	result := make(map[int]bool)
	for _, part := range strings.Split(raw, "|") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.Atoi(part)
		if err == nil && id > 0 {
			result[id] = true
		}
	}
	return result
}

func findPetOwnedFamilyTiers(p *domainpet.Pet, gd *gamedata.Manager, baseName string) map[int][]int {
	found := make(map[int][]int)
	if p == nil || gd == nil || baseName == "" {
		return found
	}
	for slot := 1; slot <= domainpet.TotalPetSkillSlots; slot++ {
		sid := petSkillSlotValue(p, slot)
		if sid <= 0 {
			continue
		}
		sk := gd.GetSkill(sid)
		if sk == nil {
			continue
		}
		skBase, skTier := skillTierInfo(sk.Name)
		if skBase == baseName {
			found[skTier] = append(found[skTier], slot)
		}
	}
	return found
}

func (s *Service) checkSuperSkillPrerequisites(p *domainpet.Pet, learnedSkill *models.SkillTemplate) ([]int, string) {
	if p == nil || learnedSkill == nil || s.gameDataManager == nil {
		return nil, ""
	}
	if slots, message := s.checkSecretBookPrerequisites(p, learnedSkill); len(slots) > 0 || message != "" {
		return slots, message
	}
	baseName, tier := skillTierInfo(learnedSkill.Name)
	familySlots := findPetOwnedFamilyTiers(p, s.gameDataManager, baseName)

	if tier == skillTierSuper {
		missing := make([]string, 0, 3)
		removeSlots := make([]int, 0, 3)
		if len(familySlots[skillTierBase]) == 0 {
			missing = append(missing, "Sơ Cấp")
		} else {
			removeSlots = append(removeSlots, familySlots[skillTierBase]...)
		}
		if len(familySlots[skillTierMid]) == 0 {
			missing = append(missing, "Trung Cấp")
		} else {
			removeSlots = append(removeSlots, familySlots[skillTierMid]...)
		}
		if len(familySlots[skillTierHigh]) == 0 {
			missing = append(missing, "Cao Cấp")
		} else {
			removeSlots = append(removeSlots, familySlots[skillTierHigh]...)
		}
		if len(missing) > 0 {
			return nil, fmt.Sprintf("Để học [%s] cần có đủ Sơ Cấp, Trung Cấp và Cao Cấp (còn thiếu: %s).", learnedSkill.Name, strings.Join(missing, ", "))
		}
		return removeSlots, ""
	}

	if len(familySlots[skillTierSuper]) > 0 {
		return nil, fmt.Sprintf("Pet đã học kỹ năng Siêu Cấp của [%s], không thể học lại bậc thấp hơn.", baseName)
	}
	return nil, ""
}

func applySuperSkillReplacement(p *domainpet.Pet, removeSlots []int, newSkillID int) []PetSkillSlotUpdate {
	removeSet := make(map[int]bool, len(removeSlots))
	for _, sl := range removeSlots {
		removeSet[sl] = true
	}

	before := make([]int, domainpet.TotalPetSkillSlots+1)
	openSlots := make([]int, 0, domainpet.TotalPetSkillSlots)
	keptSkills := make([]int, 0, domainpet.TotalPetSkillSlots)
	for slot := 1; slot <= domainpet.TotalPetSkillSlots; slot++ {
		val := petSkillSlotValue(p, slot)
		before[slot] = val
		if val < 0 {
			continue
		}
		openSlots = append(openSlots, slot)
		if val > 0 && !removeSet[slot] {
			keptSkills = append(keptSkills, val)
		}
	}
	keptSkills = append(keptSkills, newSkillID)

	for i, slot := range openSlots {
		newVal := 0
		if i < len(keptSkills) {
			newVal = keptSkills[i]
		}
		setPetSkillSlotValue(p, slot, newVal)
	}

	updates := make([]PetSkillSlotUpdate, 0, len(openSlots))
	for _, slot := range openSlots {
		afterVal := petSkillSlotValue(p, slot)
		if afterVal != before[slot] {
			updates = append(updates, PetSkillSlotUpdate{
				Key:     petSkillSlotKey(slot),
				SkillID: afterVal,
			})
		}
	}
	return updates
}
