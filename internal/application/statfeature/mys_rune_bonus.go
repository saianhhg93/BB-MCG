// Stat bonus aggregator for the Mystery Treasure codex (mysBook). Hồn Khí Vương Tộc bonuses are in deco_bonus.go.
package statfeature

import (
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
				applyPercentCharacterPropBonus(bonuses, propID, val)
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
