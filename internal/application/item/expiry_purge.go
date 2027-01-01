// Hard-deletes expired equipped character gear under character lock after re-reading and verifying real expiry.
package item

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"

	"go.uber.org/zap"
)

const flyerEquipPosition = 14

type PurgedEquipment struct {
	Item       *domainitem.Item
	SID        int
	SlotIndex  int
	Name       string
	IsFlyer    bool
	IsArtifact bool
}

func (s *Service) PurgeExpiredEquipped(ctx context.Context, charID int64) ([]PurgedEquipment, error) {
	if s == nil || s.itemRepo == nil || charID <= 0 {
		return nil, nil
	}
	defer s.LockCharacter(charID)()
	candidates, err := s.itemRepo.FindEquipped(ctx, charID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	nowMs := now.UnixMilli()
	var purged []PurgedEquipment
	for _, cand := range candidates {
		if cand == nil || !domainitem.IsExpiredAt(cand, nowMs) {
			continue
		}
		fresh, err := s.itemRepo.FindByID(ctx, cand.ID)
		if err != nil || fresh == nil {
			continue
		}
		if fresh.CharacterID != charID || fresh.SlotType != domainitem.SlotTypeEquipped || !domainitem.IsExpiredAt(fresh, nowMs) {
			continue
		}
		sid := fresh.CalculateSID()
		slotIndex := fresh.SlotIndex
		name := "Trang bị"
		isFlyer := slotIndex == flyerEquipPosition-1
		isArtifact := domainmw.IsAnyMWPosition(slotIndex + 1)
		if tpl := s.GetEquipmentTemplate(fresh.TemplateID); tpl != nil {
			if tpl.Name != "" {
				name = tpl.Name
			}
			if int(tpl.Position) == flyerEquipPosition {
				isFlyer = true
			}
			if domainmw.IsMWTemplate(tpl) {
				isArtifact = true
			}
		}
		if err := s.itemRepo.Delete(ctx, fresh.ID); err != nil {
			if s.logger != nil {
				s.logger.Warn("PurgeExpiredEquipped: delete failed, will retry",
					zap.Int64("character_id", charID),
					zap.Int64("item_id", fresh.ID),
					zap.Int("template_id", fresh.TemplateID),
					zap.Int("slot_index", slotIndex),
					zap.Error(err))
			}
			continue
		}
		if s.logger != nil {
			s.logger.Info("Purged expired equipped item",
				zap.Int64("character_id", charID),
				zap.Int64("item_id", fresh.ID),
				zap.Int("template_id", fresh.TemplateID),
				zap.Int("slot_index", slotIndex),
				zap.Any("t", fresh.Properties["t"]),
				zap.Any("properties", fresh.Properties))
		}
		purged = append(purged, PurgedEquipment{
			Item:       fresh.Clone(),
			SID:        sid,
			SlotIndex:  slotIndex,
			Name:       name,
			IsFlyer:    isFlyer,
			IsArtifact: isArtifact,
		})
	}
	return purged, nil
}
