// Equipment award rows that roll their own quality tier, and rows reserved for one class (FIX_44).
//
// payload.tier_weights maps the client quality number to a weight, one independent roll per granted piece.
// The client reads quality q as colour ceil(q/5) and prefix ((q-1)%5)+1:
//
//	11..15  purple, Binh Thuong .. Trac Viet
//	16..20  orange, Binh Thuong .. Trac Viet
//
// These pieces go through the quest reward path, which keeps that numbering and rolls the stat lines with the
// client multipliers. The older quality column uses a colour one step lower for equipment and rolls no stats.
//
// payload.class_only refuses the box when no row matches the class, instead of falling back to every row.
// payload.notice is the message shown after the reward is granted.
package item

import (
	"context"
	"errors"
	"sort"
	"strconv"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	awardPayloadTierWeights = "tier_weights"
	awardPayloadClassOnly   = "class_only"
	awardPayloadNotice      = "notice"
	maxEquipmentTier        = 20
)

var ErrClassRequired = errors.New("character class required")

type tierWeight struct {
	tier   int
	weight int
}

func awardTierWeights(payload map[string]interface{}) ([]tierWeight, int) {
	raw, ok := payload[awardPayloadTierWeights].(map[string]interface{})
	if !ok {
		return nil, 0
	}
	weights := make([]tierWeight, 0, len(raw))
	total := 0
	for key := range raw {
		tier, err := strconv.Atoi(key)
		weight, valid := awardPayloadInt(raw, key)
		if err != nil || !valid || tier <= 0 || tier > maxEquipmentTier || weight <= 0 {
			continue
		}
		weights = append(weights, tierWeight{tier: tier, weight: weight})
		total += weight
	}
	sort.Slice(weights, func(i, j int) bool { return weights[i].tier < weights[j].tier })
	return weights, total
}

func (p *awardPicker) rollTier(payload map[string]interface{}) int {
	weights, total := awardTierWeights(payload)
	if total <= 0 {
		return 0
	}
	roll := p.rngOrMin(1, total)
	for _, w := range weights {
		if roll <= w.weight {
			return w.tier
		}
		roll -= w.weight
	}
	return weights[len(weights)-1].tier
}

func lacksClassReward(awards []*models.ItemAwardTemplate, classID int) bool {
	reserved := false
	for _, a := range awards {
		if a == nil || !awardPayloadBool(a.Payload, awardPayloadClassOnly) {
			continue
		}
		reserved = true
		if id, ok := awardPayloadInt(a.Payload, "class_id"); ok && id > 0 && id == classID {
			return false
		}
	}
	return reserved
}

func (h *awardEffectHandler) grantTierEquipment(ctx context.Context, charID int64, templateID, count, tier int) ([]*GrantedItemResult, error) {
	if h.itemService == nil {
		return nil, nil
	}
	results := make([]*GrantedItemResult, 0, count)
	for range count {
		piece, err := h.itemService.AddItemWithColor(ctx, charID, templateID, domainitem.ItemTypeEquipment, 1, domainitem.QuestRewardEquipmentColorCodeFromQuality(tier))
		if err != nil {
			return nil, err
		}
		piece, err = h.itemService.UpdateQuestRewardEquipmentQuality(ctx, piece.ID, tier)
		if err != nil {
			return nil, err
		}
		results = append(results, &GrantedItemResult{TemplateID: templateID, Count: 1, Item: piece})
	}
	return results, nil
}
