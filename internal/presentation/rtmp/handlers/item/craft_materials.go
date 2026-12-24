// Open-sourced by BaoLT

// Materials a player put on a crafting page, checked against the recipe of the piece. One stack may serve two recipe
// slots only when it holds enough for both.
package item

import (
	"strconv"

	domainitem "mcgame-server/internal/domain/item"
	gamedatamodels "mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
)

type craftMaterialRef struct {
	idx         int64
	tempBagFlag bool
}

type craftRequirement struct {
	slot        int
	templateID  int
	requiredNum int
}

type craftMaterialSelection struct {
	requirement craftRequirement
	item        *domainitem.Item
}

func parseCraftMaterialRefs(materials map[string]interface{}) map[int]craftMaterialRef {
	refs := make(map[int]craftMaterialRef)
	for slot := 1; slot <= 3; slot++ {
		key := strconv.Itoa(slot)
		matData, exists := materials[key]
		if !exists {
			continue
		}
		matMap, ok := matData.(map[string]interface{})
		if !ok {
			continue
		}
		idx, ok := parseFlexibleInt64(matMap["idx"])
		if !ok {
			continue
		}
		tempBag, _ := parseFlexibleBool(matMap["tempBagFlag"])
		refs[slot] = craftMaterialRef{idx: idx, tempBagFlag: tempBag}
	}
	return refs
}

func buildCraftRequirements(equipTemplate *gamedatamodels.EquiptTemplateTemplate) []craftRequirement {
	if equipTemplate == nil {
		return nil
	}

	all := []craftRequirement{
		{slot: 1, templateID: int(equipTemplate.RequireItem1), requiredNum: int(equipTemplate.RequireNum1)},
		{slot: 2, templateID: int(equipTemplate.RequireItem2), requiredNum: int(equipTemplate.RequireNum2)},
		{slot: 3, templateID: int(equipTemplate.RequireItem3), requiredNum: int(equipTemplate.RequireNum3)},
	}

	requirements := make([]craftRequirement, 0, len(all))
	for _, requirement := range all {
		if requirement.templateID == 0 || requirement.requiredNum == 0 {
			continue
		}
		requirements = append(requirements, requirement)
	}
	return requirements
}

func (h *Handler) getCraftMaterialItem(ctx *rtmp.RPCContext, characterID int64, ref craftMaterialRef) (*domainitem.Item, error) {
	if ref.tempBagFlag {
		return h.itemService.GetItemInSlot(ctx.Context, characterID, domainitem.SlotTypeTempBag, int(ref.idx))
	}
	return h.itemService.GetItemByID(ctx.Context, characterID, ref.idx)
}

func (t *craftTable) selections(tpl *gamedatamodels.EquiptTemplateTemplate, refs map[int]craftMaterialRef) ([]craftMaterialSelection, bool) {
	requirements := buildCraftRequirements(tpl)
	if len(requirements) == 0 {
		return nil, false
	}
	chosen := make([]craftMaterialSelection, 0, len(requirements))
	needed := make(map[int64]int, len(requirements))
	for _, requirement := range requirements {
		ref, ok := refs[requirement.slot]
		if !ok {
			return nil, false
		}
		it := t.material(ref)
		if it == nil || it.TemplateID != requirement.templateID {
			return nil, false
		}
		needed[it.ID] += requirement.requiredNum
		if it.StackCount < needed[it.ID] {
			return nil, false
		}
		chosen = append(chosen, craftMaterialSelection{requirement: requirement, item: it})
	}
	return chosen, true
}

func (t *craftTable) recipeSelections(tpl *gamedatamodels.EquiptTemplateTemplate, refs map[int]craftMaterialRef) ([]craftMaterialSelection, int, string) {
	chosen, ok := t.selections(tpl, refs)
	if !ok {
		return nil, 0, noticeCraftWrongItems
	}
	level := craftMaterialLevel(t.h.gameData, chosen[0].item)
	for _, selection := range chosen[1:] {
		if craftMaterialLevel(t.h.gameData, selection.item) != level {
			return nil, 0, noticeCraftSameLevel
		}
	}
	return chosen, level, ""
}

func (t *craftTable) takeSelections(chosen []craftMaterialSelection) bool {
	for _, selection := range chosen {
		if !t.take(selection.item.ID, selection.requirement.requiredNum) {
			return false
		}
	}
	return true
}
