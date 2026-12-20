package item

import (
	"strings"

	"mcgame-server/internal/gamedata/models"
)

func isMonsterHeartBoxID(id int) bool {
	switch id {
	case 5842, 5843, 5844, 5845, 5846, 5847, 5848, 5849, 5850, 5885, 5886, 5889, 5890:
		return true
	default:
		return false
	}
}

func resolveMonsterHeartBoxChoices(allItems []*models.ItemTemplateTemplate, tpl *models.ItemTemplateTemplate) []*GiftBoxChoice {
	if tpl == nil {
		return nil
	}
	id := int(tpl.ID)
	combined := normalizePetSummonText(tpl.Name + " " + tpl.Description)

	var choices []*GiftBoxChoice
	switch id {
	case 5886, 5890:
		choices = exactItemChoices(allItems, []int{5818, 5819, 5820, 5829, 5830, 5837, 5840, 5841})
	case 5843:
		choices = exactItemChoices(allItems, []int{5783, 5785, 5786, 5787, 5788, 5790, 5791})
	case 5846:
		choices = exactItemChoices(allItems, []int{5807, 5809, 5810, 5811, 5812, 5814, 5815})
	case 5849:
		choices = exactItemChoices(allItems, []int{5831, 5833, 5834, 5835, 5836, 5838, 5839})
	case 5844:
		choices = exactItemChoices(allItems, []int{5782, 5789, 5793})
	case 5847:
		choices = exactItemChoices(allItems, []int{5806, 5813, 5817})
	case 5850:
		choices = exactItemChoices(allItems, []int{5830, 5837, 5841})
	case 5842:
		choices = exactItemChoices(allItems, []int{5770, 5771, 5772, 5773, 5774, 5775, 5776, 5777, 5778, 5779, 5780, 5781, 5784, 5792})
	case 5845:
		choices = exactItemChoices(allItems, []int{5794, 5795, 5796, 5797, 5798, 5799, 5800, 5801, 5802, 5803, 5804, 5805, 5808, 5816})
	case 5848:
		choices = exactItemChoices(allItems, []int{5818, 5819, 5820, 5821, 5822, 5823, 5824, 5825, 5826, 5827, 5828, 5829, 5832, 5840})
	case 5885, 5889:
		choices = exactItemChoices(allItems, []int{5821, 5822, 5823, 5824, 5825, 5826, 5827, 5828, 5831, 5832, 5833, 5834, 5835, 5836, 5838, 5839})
	}
	if len(choices) > 0 {
		return choices
	}
	wantTag := ""
	switch {
	case strings.Contains(combined, " tim "):
		wantTag = "[Tím]"
	case strings.Contains(combined, " cam "):
		wantTag = "[Cam]"
	case strings.Contains(combined, " do "):
		wantTag = "[Đỏ]"
	}
	return filterItemChoices(allItems, id, 36, func(it *models.ItemTemplateTemplate, ln string) bool {
		if !strings.HasPrefix(strings.ToLower(it.Name), "ma tâm (") {
			return false
		}
		if wantTag != "" && !strings.Contains(it.Name, wantTag) {
			return false
		}
		return true
	})
}

func exactItemChoices(allItems []*models.ItemTemplateTemplate, ids []int) []*GiftBoxChoice {
	byID := make(map[int]*models.ItemTemplateTemplate, len(allItems))
	for _, it := range allItems {
		if it != nil {
			byID[int(it.ID)] = it
		}
	}
	choices := make([]*GiftBoxChoice, 0, len(ids))
	for _, id := range ids {
		it := byID[id]
		if it == nil {
			continue
		}
		choices = append(choices, &GiftBoxChoice{
			TableType: 29,
			ID:        id,
			StackNum:  1,
			Quality:   int(it.Color),
		})
	}
	return choices
}
