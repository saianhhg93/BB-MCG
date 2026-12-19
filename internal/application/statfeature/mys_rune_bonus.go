// Stat bonus aggregators for Mystery Treasure codex (mysBook) and socketed Decorate Runes (FeatureDecoHole).
package statfeature

import (
	"encoding/json"
	"strings"

	domainchar "mcgame-server/internal/domain/character"
)

func (s *Service) applyMysteryTreasureBonus(bonuses *domainchar.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}
	book := stateValueAsMap(state, "mysBook")
	if len(book) == 0 {
		return
	}
	for _, rawKind := range book {
		kindMap, ok := rawKind.(map[string]interface{})
		if !ok {
			continue
		}
		for midStr := range kindMap {
			mid, err := strconvAtoi(midStr)
			if err != nil || mid <= 0 {
				continue
			}
			tpl := s.gameDataManager.MysGetMystre(mid)
			if tpl == nil {
				continue
			}
			propID := int(tpl.PropType)
			val := tpl.PropNum
			if propID <= 0 || val == 0 {
				continue
			}
			if int(tpl.Per) == 1 {
				bonuses.AddPercent(propID, int(val))
				continue
			}
			if propID == 13 {
				bonuses.AddFinal(13, val)
				continue
			}
			applyScaledFeaturePropBonus(bonuses, propID, val)
		}
	}
}

func (s *Service) applyDecoRuneBonus(bonuses *domainchar.EquipmentStatBonuses, state map[string]interface{}) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil {
		return
	}
	positions := stateValueAsMap(state, "positions")
	if len(positions) == 0 {
		positions = state
	}
	for _, posKey := range []string{"1", "2", "3", "4"} {
		hole, ok := positions[posKey].(map[string]interface{})
		if !ok {
			continue
		}
		rawFlag, _ := hole["activeFlag"].(string)
		if rawFlag == "" {
			rawFlag, _ = hole["active_flag"].(string)
		}
		trimmed := strings.TrimSpace(rawFlag)
		if trimmed == "" || trimmed == "{r:{},s:{}}" {
			continue
		}
		var doc struct {
			R []interface{} `json:"r"`
		}
		if err := json.Unmarshal([]byte(trimmed), &doc); err != nil {
			continue
		}
		for _, rawRune := range doc.R {
			runeID, okID := intValue(rawRune)
			if !okID || runeID <= 0 {
				continue
			}
			tpl := s.gameDataManager.GetDecoRune(runeID)
			if tpl == nil || int(tpl.Type) != 1 {
				continue
			}
			propID := int(tpl.PropType)
			val := tpl.PropNum
			if propID <= 0 || val == 0 {
				continue
			}
			if int(tpl.Per) == 1 {
				bonuses.AddPercent(propID, int(val))
				continue
			}
			if propID == 13 {
				bonuses.AddFinal(13, val)
				continue
			}
			applyScaledFeaturePropBonus(bonuses, propID, val)
		}
	}
}
