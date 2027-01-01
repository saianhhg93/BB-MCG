// Stone seal (Ấn Thạch DURRAS) stats: "Phong ấn thạch bia tăng" (each stele stone by itself) plus "Thuộc tính kết ấn" (the
// pair of a gear gem and a stele stone). The gear gems themselves are counted by application/item. Rules of
// StoneSealPanel.refreshSelectPropTxt in both clients: a stele stone gives its own number in full, and nothing when the gem
// in the same hole of the gear has the same property (STONE_SEAL_CONF_NEGATIVE, "(giảm)"). The panel only counts a
// position while a piece is worn there.
package statfeature

import (
	"context"
	"math"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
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

	nowMs := s.now().UnixMilli()
	active := make([]*domainitem.Item, 0, len(equipped))
	for _, eq := range equipped {
		if eq == nil || domainitem.IsExpiredAt(eq, nowMs) {
			continue
		}
		active = append(active, eq)
	}
	if len(active) == 0 {
		return
	}

	worn := buildEquippedItemsByEquipSid(active)
	applySteleStones(state, worn, s.gameDataManager, bonuses)

	addBlock := computeStoneSealAddBlock(state, worn, s.gameDataManager)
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

const (
	stoneSealPositions = 12
	stoneSealHoles     = 10
)

func applySteleStones(
	state map[string]interface{},
	worn map[int]*domainitem.Item,
	accessor StoneSealItemAccessor,
	bonuses *domainchar.EquipmentStatBonuses,
) {
	stele := stateValueAsMap(state, "stone")
	for position := 1; position <= stoneSealPositions; position++ {
		piece := worn[position]
		entry, _ := stele[strconv.Itoa(position)].(map[string]interface{})
		stones := stateValueAsMap(entry, "data")
		if piece == nil || len(stones) == 0 {
			continue
		}
		for hole := 1; hole <= stoneSealHoles; hole++ {
			stone := jewelAt(accessor, stones["s"+strconv.Itoa(hole)])
			if stone == nil {
				continue
			}
			if gem := jewelAt(accessor, piece.Properties["t"+strconv.Itoa(hole)]); gem != nil && gem.PropType == stone.PropType {
				continue
			}
			domainchar.ApplyJewelBonus(bonuses, int(stone.PropType), int(stone.ProplNum))
		}
	}
}

func jewelAt(accessor StoneSealItemAccessor, raw interface{}) *models.ItemTemplateTemplate {
	id, ok := intValue(raw)
	if !ok || id <= 0 {
		return nil
	}
	return accessor.GetItem(id)
}
