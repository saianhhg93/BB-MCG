// Hard-deletes expired equipped pet gear and clears equ<N> references under the per-character pet lock.
package pet

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"

	"go.uber.org/zap"
)

type PurgedPetEquipment struct {
	Pet  *domainpet.Pet
	Item *domainitem.Item
	SID  int
	Slot int
	Name string
}

func (s *Service) PurgeExpiredPetEquipment(ctx context.Context, charID int64) ([]PurgedPetEquipment, error) {
	if s == nil || s.petRepo == nil || s.itemRepo == nil || charID <= 0 {
		return nil, nil
	}
	defer s.lockPetUpgrade(charID)()
	pets, err := s.petRepo.FindByCharacterID(ctx, charID)
	if err != nil {
		return nil, err
	}
	nowMs := s.now().UnixMilli()
	var purged []PurgedPetEquipment
	for _, p := range pets {
		if p == nil || !p.HasEquippedItems() {
			continue
		}
		changed := false
		for slot := 1; slot <= domainpet.TotalPetEquipmentSlots; slot++ {
			itemID := p.EquipmentItemID(slot)
			if itemID <= 0 {
				continue
			}
			fresh, err := s.itemRepo.FindByID(ctx, itemID)
			if err != nil || fresh == nil {
				continue
			}
			if fresh.CharacterID != charID || fresh.SlotType != domainitem.SlotTypePetEquipped || !domainitem.IsExpiredAt(fresh, nowMs) {
				continue
			}
			sid := fresh.CalculateSID()
			name := "Trang bị pet"
			if s.gameDataManager != nil {
				if tpl := s.gameDataManager.GetEquipment(fresh.TemplateID); tpl != nil && tpl.Name != "" {
					name = tpl.Name
				}
			}
			if err := s.itemRepo.Delete(ctx, fresh.ID); err != nil {
				if s.logger != nil {
					s.logger.Warn("PurgeExpiredPetEquipment: delete failed, will retry",
						zap.Int64("character_id", charID),
						zap.Int64("pet_id", p.ID),
						zap.Int("pet_slot", slot),
						zap.Int64("item_id", fresh.ID),
						zap.Int("template_id", fresh.TemplateID),
						zap.Error(err))
				}
				continue
			}
			if s.logger != nil {
				s.logger.Info("Purged expired pet equipped item",
					zap.Int64("character_id", charID),
					zap.Int64("pet_id", p.ID),
					zap.Int("pet_slot", slot),
					zap.Int64("item_id", fresh.ID),
					zap.Int("template_id", fresh.TemplateID),
					zap.Any("t", fresh.Properties["t"]),
					zap.Any("properties", fresh.Properties))
			}
			p.SetEquipmentItemID(slot, 0)
			changed = true
			purged = append(purged, PurgedPetEquipment{
				Pet:  p,
				Item: fresh.Clone(),
				SID:  sid,
				Slot: slot,
				Name: name,
			})
		}
		if changed {
			s.enrichPetPreservingVitals(ctx, p)
			if err := s.petRepo.Save(ctx, p); err != nil && s.logger != nil {
				s.logger.Error("PurgeExpiredPetEquipment: failed to clear pet equ slot",
					zap.Int64("character_id", charID),
					zap.Int64("pet_id", p.ID),
					zap.Error(err))
			}
		}
	}
	return purged, nil
}
