// Shared equipment level and placement validation for equipOn, useItem, and moveItem (including reverse swaps).
package item

import (
	"context"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

func (s *Service) checkEquipLevelRequirement(ctx context.Context, charID int64, char *character.Character, it *item.Item) error {
	if s == nil || s.gameDataRec == nil || it == nil || !it.IsEquipment() {
		return nil
	}
	eqTpl := s.gameDataRec.GetEquipment(it.TemplateID)
	if eqTpl == nil || int(eqTpl.ReqLevel) <= 0 {
		return nil
	}
	if char == nil && s.charRepo != nil {
		loaded, err := s.charRepo.FindByID(ctx, charID)
		if err != nil {
			return err
		}
		char = loaded
	}
	if char != nil && char.Level < int(eqTpl.ReqLevel) {
		return pkgerrors.ErrInsufficientLevel
	}
	return nil
}

func (s *Service) validateEquipPlacement(ctx context.Context, charID int64, candidate *item.Item, equipSlotIndex int) error {
	if candidate == nil || !candidate.IsEquipment() {
		return pkgerrors.ErrCannotEquip
	}
	if candidate.IsBroken() {
		return pkgerrors.ErrItemBroken
	}
	if IsEquipmentExpiredAt(candidate, s.now()) {
		return pkgerrors.ErrItemExpired
	}
	if s.isPetEquipmentItem(candidate) {
		return pkgerrors.ErrCannotEquip
	}
	if s.gameDataRec != nil {
		eqTpl := s.gameDataRec.GetEquipment(candidate.TemplateID)
		if eqTpl == nil {
			return pkgerrors.ErrCannotEquip
		}
		expectedSlot := int(eqTpl.Position) - 1
		if expectedSlot == int(item.EquipSlotRing1) {
			if equipSlotIndex != int(item.EquipSlotRing1) && equipSlotIndex != int(item.EquipSlotRing2) {
				return pkgerrors.ErrCannotEquip
			}
		} else if equipSlotIndex != expectedSlot {
			return pkgerrors.ErrCannotEquip
		}
	}
	return s.checkEquipLevelRequirement(ctx, charID, nil, candidate)
}
