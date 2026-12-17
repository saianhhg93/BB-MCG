// Stone Seal (Ấn Thạch) character stat bonus calculation combining equipped item gems and inlaid stones.
package statfeature

import (
	"context"
	"math"

	domainchar "mcgame-server/internal/domain/character"
)

func (s *Service) applyStoneSealBonus(
	ctx context.Context,
	charID int64,
	bonuses *domainchar.EquipmentStatBonuses,
	state map[string]interface{},
) {
	if bonuses == nil || len(state) == 0 || s.gameDataManager == nil || s.itemRepo == nil {
		return
	}

	equipped, err := s.itemRepo.FindEquipped(ctx, charID)
	if err != nil || len(equipped) == 0 {
		return
	}

	addBlock := computeStoneSealAddBlock(state, buildEquippedItemsByEquipSid(equipped), s.gameDataManager)
	if len(addBlock) == 0 {
		return
	}

	for _, rawHoles := range addBlock {
		holesMap, ok := rawHoles.(map[string]interface{})
		if !ok {
			continue
		}
		for _, rawEntry := range holesMap {
			entry, okEntry := rawEntry.(map[string]interface{})
			if !okEntry {
				continue
			}
			propID, okProp := intValue(entry["t"])
			rawN, okN := floatValue(entry["n"])
			if !okProp || !okN || propID <= 0 || rawN == 0 {
				continue
			}
			val := math.Floor((rawN/10000.0)*100) / 100
			applyScaledFeaturePropBonus(bonuses, propID, val)
		}
	}
}
