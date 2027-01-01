// Aggregates sublimation element damage bonus/reduction percentages from equipped character gear.
package item

import (
	"context"
	"encoding/json"
	"strings"

	domainelement "mcgame-server/internal/domain/element"
)

func (s *Service) AggregateSublimationElementMods(ctx context.Context, charID int64) ([7]float64, [7]float64) {
	var bonus [7]float64
	var reduce [7]float64
	if s == nil || s.itemRepo == nil || s.gameDataRec == nil {
		return bonus, reduce
	}
	equipped, err := s.itemRepo.FindEquipped(ctx, charID)
	if err != nil {
		return bonus, reduce
	}
	now := s.now()
	for _, eq := range equipped {
		if eq == nil || len(eq.Properties) == 0 || IsEquipmentExpiredAt(eq, now) {
			continue
		}
		rawFlag, ok := eq.Properties["flag"].(string)
		if !ok || !strings.Contains(rawFlag, "sublimeId") {
			continue
		}
		var parsed map[string]interface{}
		if err := json.Unmarshal([]byte(rawFlag), &parsed); err != nil {
			continue
		}
		subID := equipPropertyInt(parsed, "sublimeId")
		if subID <= 0 {
			continue
		}
		elem := domainelement.NormalizeClientElementID(equipPropertyInt(parsed, "sublimeElement"))
		if elem <= 0 {
			continue
		}
		sub := s.gameDataRec.GetSublimation(subID)
		if sub == nil || sub.ElementNum <= 0 {
			continue
		}
		pos := 0
		if tpl := s.GetEquipmentTemplate(eq.TemplateID); tpl != nil {
			pos = int(tpl.Position)
		}
		if isAttackEquipPosition(pos) {
			bonus[elem] += sub.ElementNum
		} else {
			reduce[elem] += sub.ElementNum
		}
	}
	return bonus, reduce
}
