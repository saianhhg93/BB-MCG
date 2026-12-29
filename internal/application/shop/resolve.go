// Open-sourced by BaoLT

// Shop purchases are addressed by shop slot id only: an item or equipment template id is never accepted.
// NPC slots stored without any price sell at the item template silver price.
package shop

import (
	"fmt"

	"mcgame-server/internal/gamedata/models"
)

func (s *shopService) resolveSystemShopSlot(slotID int) (*models.ShopSlotTemplate, error) {
	if s.gameDataRec == nil {
		return nil, fmt.Errorf("game data manager not initialized")
	}

	if slot := s.gameDataRec.GetShopSlot(slotID); slot != nil {
		return slot, nil
	}

	return nil, fmt.Errorf("shop slot %d not found", slotID)
}

func npcSlotTemplateSilver(slot *models.ShopSlotTemplate, tpl *models.ItemTemplateTemplate) float64 {
	if slot == nil || tpl == nil || slot.Sid <= 0 {
		return 0
	}
	if slot.Gold > 0 || slot.Money > 0 || slot.Point > 0 || slot.PType1 > 0 || tpl.Gold > 0 {
		return 0
	}
	return tpl.Price
}
