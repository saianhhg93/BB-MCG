// Stat bonus aggregators for Mystery Treasure codex (mysBook) and Deco Hole / Runes (FeatureDecoHole).
package statfeature

import (
	"encoding/json"
	"strconv"
	"strings"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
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
		if hid, okHID := intValue(hole["hid"]); okHID && hid > 0 {
			if holeTpl := s.gameDataManager.GetDecoHole(hid); holeTpl != nil {
				pairs := [4]struct {
					propID int
					val    float64
				}{
					{int(holeTpl.PropType1), holeTpl.PropNum1},
					{int(holeTpl.PropType2), holeTpl.PropNum2},
					{int(holeTpl.PropType3), holeTpl.PropNum3},
					{int(holeTpl.PropType4), holeTpl.PropNum4},
				}
				for _, p := range pairs {
					if p.propID <= 0 || p.val == 0 {
						continue
					}
					if int(holeTpl.Per) == 1 {
						bonuses.AddPercent(p.propID, int(p.val))
						continue
					}
					if p.propID == 13 {
						bonuses.AddFinal(13, p.val)
						continue
					}
					applyScaledFeaturePropBonus(bonuses, p.propID, p.val)
				}
			}
		}

		runeIDs := extractDecoHoleRuneIDs(hole)
		for _, runeID := range runeIDs {
			if runeID <= 0 {
				continue
			}
			tpl := s.gameDataManager.GetDecoRune(runeID)
			if tpl == nil || int(tpl.Kind) != 1 {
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

func (s *Service) applyCharDecoPetRuneBonuses(bonuses *domainpet.EquipmentStatBonuses, state map[string]interface{}) {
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
		for _, runeID := range extractDecoHoleRuneIDs(hole) {
			if runeID <= 0 {
				continue
			}
			tpl := s.gameDataManager.GetDecoRune(runeID)
			if tpl == nil || int(tpl.Kind) != 2 {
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
			applyNormalizedPetFeatureProp(bonuses, propID, val)
		}
	}
}

func extractDecoHoleRuneIDs(hole map[string]interface{}) []int {
	ids := make([]int, 0, 16)
	for i := 1; i <= 16; i++ {
		if runeID, ok := intValue(hole["r"+strconv.Itoa(i)]); ok && runeID > 0 {
			ids = append(ids, runeID)
		}
	}
	if len(ids) > 0 {
		return ids
	}
	rawFlag, _ := hole["activeFlag"].(string)
	if rawFlag == "" {
		rawFlag, _ = hole["active_flag"].(string)
	}
	trimmed := strings.TrimSpace(rawFlag)
	if trimmed == "" || trimmed == "{r:{},s:{}}" {
		return ids
	}
	var doc struct {
		R []interface{} `json:"r"`
	}
	if err := json.Unmarshal([]byte(trimmed), &doc); err != nil {
		return ids
	}
	for _, rawRune := range doc.R {
		if runeID, ok := intValue(rawRune); ok && runeID > 0 {
			ids = append(ids, runeID)
		}
	}
	return ids
}
