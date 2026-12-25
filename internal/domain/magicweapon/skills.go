// Skills carried by a divine artifact. TBL_EQUIPT_TEMPLATE.artifactSkill has one token per position t1, t2, ...: a plain
// number is a skill id (the innate skill of a main artifact), "7-N" is a skill pool: 7-2..7-4 on main artifacts, 7-11..7-25
// on sub artifacts, one per position and colour. No table or client file lists the pools; they come from the official guide:
// vuaphapthuat.go.vn/bai-viet/ky-nang-than-khi/4312.html (the skills of "Kỹ năng 1/2/3" and of each sub artifact),
// thang-cap/4316.html (grown skill 1 appears at artifact level 3, grown skills 2 and 3 at level 4) and
// tai-thiet-ky-nang/4317.html (a reset gives a random level 1 skill, possibly the same one again).
// The ids are the level 1 rows of TBL_SKILL with those names.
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
)

var skillPools = map[string][]int{
	"7-2": {4764, 4837, 4786, 4777, 4794, 4836},
	"7-3": {4795, 4798, 4807, 4814, 4826, 4823},
	"7-4": {4802, 4808, 4811, 4840, 4833, 4859},

	"7-11": {4909, 4908, 4915},
	"7-12": {4852, 4853, 4846},
	"7-13": {4898, 4897, 4904},
	"7-14": {4918, 4917, 4911},
	"7-15": {4843, 4844, 4923},
	"7-16": {4907, 4906, 4924},
	"7-17": {4916, 4910},
	"7-18": {4845, 4851},
	"7-19": {4905, 4899, 5149},
	"7-20": {4914, 4913},
	"7-21": {4847, 4848},
	"7-22": {4903, 4902, 5148},
	"7-23": {5386, 5389, 5392},
	"7-24": {5387, 5390, 5393},
	"7-25": {5388, 5391, 5394},
}

var grownSkillLevels = map[int]int{2: 3, 3: 4, 4: 4}

func skillTokens(tpl *models.EquiptTemplateTemplate) []string {
	if !IsMWTemplate(tpl) || tpl.ArtifactSkill == "" {
		return nil
	}
	return strings.Split(tpl.ArtifactSkill, "|")
}

func SkillPool(tpl *models.EquiptTemplateTemplate, slot int) []int {
	tokens := skillTokens(tpl)
	if slot < 1 || slot > len(tokens) {
		return nil
	}
	return skillPools[strings.TrimSpace(tokens[slot-1])]
}

func FillSkills(it *item.Item, tpl *models.EquiptTemplateTemplate, pick func(n int) int) bool {
	if it == nil {
		return false
	}
	changed := false
	for index, token := range skillTokens(tpl) {
		slot := index + 1
		if slot > SkillSlots || TSlotValue(it, slot) > 0 {
			continue
		}
		if IsMainTemplate(tpl) && it.StarLevel < grownSkillLevels[slot] {
			continue
		}
		skillID, _ := strconv.Atoi(strings.TrimSpace(token))
		if pool := SkillPool(tpl, slot); len(pool) > 0 {
			skillID = pool[pick(len(pool))]
		}
		if skillID > 0 {
			SetTSlot(it, slot, skillID)
			changed = true
		}
	}
	return changed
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
