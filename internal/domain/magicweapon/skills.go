// Skills carried by a divine artifact. TBL_EQUIPT_TEMPLATE.artifactSkill has one token per position t1, t2, ...: a plain
// number is a skill id (the innate skill of a main artifact), "7-N" is a skill pool: 7-2..7-4 on main artifacts, 7-11..7-25
// on sub artifacts, one per position and colour. The contents of the "7-N" pools are in no table and no client file. What
// the data does show: the useEnv 5 passives come as chains of level 1..3 and as families with three names (plain, "Trung
// Cấp", "Cao Cấp") that match the three colours of the sub artifacts. So a main pool gives a level 1 passive of a chain (new
// skills start at level 1, EQUIPTFUNCPANEL_S[93]) and a sub pool gives a passive of the grade of its colour. The families
// are not split between the positions, because nothing says how. Sub families whose effect has no stat in TBL_BUFF or in the
// battle engine (Nộ Mục, Tụ Tài, Tu Hành, Ảo Linh, Chiến Phách) are known but never rolled.
package magicweapon

import (
	"slices"
	"strconv"
	"strings"

	"mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	SkillUseEnv  = 5
	SkillPassive = 2
	SkillSlots   = 10

	skillPoolPrefix = "7-"
)

var mainPassives = []int{4759, 4764, 4765, 4768, 4771, 4774, 4777, 4780, 4786, 4791, 4794, 4836, 4837}

var subPassives = [3][]int{
	{4908, 4909, 4910, 4915, 4916, 4917, 4918, 5392},
	{4853, 4852, 4851, 4846, 4845, 4844, 4843, 5393},
	{4897, 4898, 4899, 4904, 4905, 4906, 4907, 5394},
}

var subPassivesWithoutStat = []int{4911, 4923, 4924, 4913, 4848, 4902, 4914, 4847, 4903, 5386, 5387, 5388, 5389, 5390, 5391}

var debuffResistPassives = map[int]float64{4786: 5, 4787: 7, 4788: 10}

func DebuffResistOf(skillID int) float64 { return debuffResistPassives[skillID] }

func IsSubPassive(skillID int) bool {
	for _, grade := range subPassives {
		if slices.Contains(grade, skillID) {
			return true
		}
	}
	return slices.Contains(subPassivesWithoutStat, skillID)
}

func skillPool(tpl *models.EquiptTemplateTemplate) []int {
	if IsMainTemplate(tpl) {
		return mainPassives
	}
	if grade := int(tpl.Color); IsSubTemplate(tpl) && grade >= 0 && grade < len(subPassives) {
		return subPassives[grade]
	}
	return nil
}

func FillSkills(it *item.Item, tpl *models.EquiptTemplateTemplate, pick func(n int) int) bool {
	if it == nil || !IsMWTemplate(tpl) || tpl.ArtifactSkill == "" {
		return false
	}
	changed := false
	for index, token := range strings.Split(tpl.ArtifactSkill, "|") {
		slot := index + 1
		if slot > SkillSlots || TSlotValue(it, slot) > 0 {
			continue
		}
		token = strings.TrimSpace(token)
		skillID, err := strconv.Atoi(token)
		if err != nil && strings.HasPrefix(token, skillPoolPrefix) {
			skillID = rollSkill(it, skillPool(tpl), pick)
		}
		if skillID > 0 {
			SetTSlot(it, slot, skillID)
			changed = true
		}
	}
	return changed
}

func rollSkill(it *item.Item, pool []int, pick func(n int) int) int {
	free := make([]int, 0, len(pool))
	for _, id := range pool {
		if !HasSkill(it, id) {
			free = append(free, id)
		}
	}
	if len(free) == 0 {
		return 0
	}
	return free[pick(len(free))]
}

func HasSkill(it *item.Item, skillID int) bool {
	return slices.Contains(Skills(it), skillID)
}

func Skills(it *item.Item) []int {
	out := make([]int, 0, SkillSlots)
	for slot := 1; slot <= SkillSlots; slot++ {
		if id := TSlotValue(it, slot); id > 0 && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func IsBroken(it *item.Item) bool {
	return it.Durability != nil && it.MaxDurability != nil && *it.MaxDurability > 0 && *it.Durability <= 0
}
