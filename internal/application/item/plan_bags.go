// Prize bags whose content is a list of the plan table, every row of it given: the ranking bags of Ảo Cảnh Tầm Bảo (4612-4616). The award
// table holds rows of an unrelated random box for them, so those are used only if the plan is missing.
package item

import (
	"cmp"
	"slices"

	"mcgame-server/internal/gamedata/models"
)

const planBagType = 3

var planBags = map[int]string{4612: "3-1450", 4613: "3-1451", 4614: "3-1452", 4615: "3-1453", 4616: "3-1454"}

type awardSource interface {
	GetItemAwardsByItemID(itemID int) []*models.ItemAwardTemplate
	PlansByType(t int) []*models.PlanTemplate
}

func bagAwards(data awardSource, itemID int) []*models.ItemAwardTemplate {
	plan, listed := planBags[itemID]
	if !listed {
		return data.GetItemAwardsByItemID(itemID)
	}
	var out []*models.ItemAwardTemplate
	for _, p := range data.PlansByType(planBagType) {
		if p.St == plan {
			out = append(out, &models.ItemAwardTemplate{ID: p.ID, ItemID: float64(itemID), AwardID: p.Ii, Type: p.Ti, Count: p.N, Rate: 1,
				Payload: map[string]interface{}{models.AwardPayloadGuaranteedKey: true}})
		}
	}
	if len(out) == 0 {
		return data.GetItemAwardsByItemID(itemID)
	}
	slices.SortFunc(out, func(a, b *models.ItemAwardTemplate) int { return cmp.Compare(a.ID, b.ID) })
	return out
}
