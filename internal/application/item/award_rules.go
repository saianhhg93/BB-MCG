// Payload rules for gift box award rows (TBL_ITEM_AWARD.payload), added by FIX_43:
//
//	guaranteed      the row is always granted
//	choose          the row is one line of the client's choose-one panel
//	chance          independent roll in basis points (500 = 5%); it never replaces the other rewards
//	group           pool rows are split by group: one group is drawn uniformly, then one row inside it
//	group_weight    weight of the row's group in that draw; a group without it weighs 1
//	min / max       the granted count is drawn in [min, max] instead of the fixed count column
//	expire_minutes  instance expiry for equipment, counted from the moment the box is opened
//
// Pet rows store quality multiplied by 10 (15 means growth 1.5).
package item

import (
	"context"
	"sort"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"
)

const (
	awardPayloadChance        = "chance"
	awardPayloadGroup         = "group"
	awardPayloadGroupWeight   = "group_weight"
	awardPayloadMin           = "min"
	awardPayloadMax           = "max"
	awardPayloadExpireMinutes = "expire_minutes"
	awardPayloadPerLevelMin   = "per_level_min"
	awardPayloadPerLevelMax   = "per_level_max"
	awardPayloadPoolChance    = "pool_chance"
	awardChanceBase           = 10000
	petAwardQualityScaleFloor = 5
	awardMaxCharLevel         = 160
)

func awardChance(a *models.ItemAwardTemplate) (int, bool) {
	if a == nil {
		return 0, false
	}
	return awardPayloadInt(a.Payload, awardPayloadChance)
}

func awardCountRange(a *models.ItemAwardTemplate) (int, int) {
	fixed := int(a.Count)
	if fixed <= 0 {
		fixed = 1
	}
	low, hasLow := awardPayloadInt(a.Payload, awardPayloadMin)
	high, hasHigh := awardPayloadInt(a.Payload, awardPayloadMax)
	if !hasLow || !hasHigh || low <= 0 || high < low {
		return fixed, fixed
	}
	return low, high
}

func (p *awardPicker) rollCount(a *models.ItemAwardTemplate) int {
	low, high := awardCountRange(a)
	if low == high {
		return low
	}
	return p.rngOrMin(low, high)
}

func (p *awardPicker) rollCountForLevel(a *models.ItemAwardTemplate, charLevel int) int {
	if a == nil {
		return 1
	}
	perMin, hasMin := awardPayloadInt(a.Payload, awardPayloadPerLevelMin)
	perMax, hasMax := awardPayloadInt(a.Payload, awardPayloadPerLevelMax)
	if !hasMin || !hasMax || perMin <= 0 || perMax < perMin {
		return p.rollCount(a)
	}
	lv := charLevel
	if lv < 1 {
		lv = 1
	}
	if lv > awardMaxCharLevel {
		lv = awardMaxCharLevel
	}
	low, high := lv*perMin, lv*perMax
	if low == high {
		return low
	}
	return p.rngOrMin(low, high)
}

func awardPoolChance(pool []*models.ItemAwardTemplate) (int, bool) {
	for _, a := range pool {
		if v, ok := awardPayloadInt(a.Payload, awardPayloadPoolChance); ok {
			return v, true
		}
	}
	return 0, false
}

func (p *awardPicker) rollChances(rows []*models.ItemAwardTemplate) []*models.ItemAwardTemplate {
	var hits []*models.ItemAwardTemplate
	for _, a := range rows {
		chance, _ := awardChance(a)
		if chance > 0 && p.rng != nil && p.rng(1, awardChanceBase) <= chance {
			hits = append(hits, a)
		}
	}
	return hits
}

func (p *awardPicker) narrowToGroup(pool []*models.ItemAwardTemplate) []*models.ItemAwardTemplate {
	byGroup := make(map[string][]*models.ItemAwardTemplate)
	for _, a := range pool {
		name := awardPayloadString(a.Payload, awardPayloadGroup, "")
		byGroup[name] = append(byGroup[name], a)
	}
	if len(byGroup) <= 1 {
		return pool
	}
	names := make([]string, 0, len(byGroup))
	for name := range byGroup {
		names = append(names, name)
	}
	sort.Strings(names)
	total := 0
	for _, name := range names {
		total += awardGroupWeight(byGroup[name])
	}
	roll := p.rngOrMin(1, total)
	for _, name := range names {
		weight := awardGroupWeight(byGroup[name])
		if roll <= weight {
			return byGroup[name]
		}
		roll -= weight
	}
	return byGroup[names[len(names)-1]]
}

func awardGroupWeight(rows []*models.ItemAwardTemplate) int {
	weight := 1
	for _, a := range rows {
		if value, ok := awardPayloadInt(a.Payload, awardPayloadGroupWeight); ok && value > weight {
			weight = value
		}
	}
	return weight
}

func normalizePetAwardQuality(quality float64) float64 {
	if quality <= 0 {
		return 0
	}
	if quality >= petAwardQualityScaleFloor {
		return quality / 10
	}
	return quality
}

func (s *Service) overrideEquipmentExpiry(ctx context.Context, it *domainitem.Item, minutes int) (*domainitem.Item, error) {
	if it == nil || minutes <= 0 || it.ItemType != domainitem.ItemTypeEquipment {
		return it, nil
	}
	if it.Properties == nil {
		it.Properties = make(map[string]interface{})
	}
	it.Properties["t"] = ComputeTemplateExpiryValue(float64(minutes), gametime.Now().Truncate(time.Millisecond))
	if err := s.itemRepo.Update(ctx, it); err != nil {
		return nil, err
	}
	return it, nil
}
