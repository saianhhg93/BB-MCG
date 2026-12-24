// useMultiItem: several units of one stack in a single call. A pet takes the whole quantity at once and reports how
// many it needed; a character uses them one by one until one is refused or not consumed, and only the units that took
// effect leave the stack.
package item

import (
	"context"

	domainbuff "mcgame-server/internal/domain/buff"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (s *Service) findStack(ctx context.Context, charID, slotID int64) (*item.Item, error) {
	it, err := s.itemRepo.FindByID(ctx, slotID)
	if err == nil && it != nil {
		return it, nil
	}
	items, err := s.itemRepo.FindByCharacterAndSlotType(ctx, charID, item.SlotTypeBag)
	if err != nil {
		return nil, err
	}
	for _, candidate := range items {
		if candidate.SlotIndex == int(slotID) {
			return candidate, nil
		}
	}
	return nil, pkgerrors.ErrItemNotFound
}

func (s *Service) UseMultiItem(ctx context.Context, char *character.Character, slotID int64, count int, targetType int, petID int64) (map[string]interface{}, error) {
	if count < 1 {
		return nil, pkgerrors.ErrInvalidInput
	}
	it, err := s.findStack(ctx, char.ID, slotID)
	if err != nil {
		return nil, err
	}
	if it.CharacterID != char.ID {
		return nil, pkgerrors.ErrItemNotOwned
	}
	if !it.IsConsumable() {
		return nil, pkgerrors.ErrCannotUseItem
	}
	if it.StackCount < count {
		return nil, pkgerrors.ErrInsufficientItems
	}

	sid := it.CalculateSID()
	total, consumed := NewEffectResult(), count
	if s.gameDataRec != nil {
		if tpl := s.gameDataRec.GetItem(it.TemplateID); tpl != nil {
			uctx := &UseContext{TargetType: targetType, TargetID: petID}
			if uctx.targetsPet() {
				uctx.PetID = petID
			}
			total, consumed, err = s.applyMany(ctx, uctx, char, it, tpl, count)
			if err != nil {
				return nil, err
			}
		}
	}

	it.StackCount -= consumed
	if it.StackCount <= 0 {
		err = s.itemRepo.Delete(ctx, it.ID)
	} else if consumed > 0 {
		err = s.itemRepo.UpdateStack(ctx, it.ID, it.StackCount)
	}
	if err != nil {
		return nil, err
	}

	s.logger.Info("Multi item used",
		zap.Int64("character_id", char.ID),
		zap.Int64("item_id", it.ID),
		zap.Int("template_id", it.TemplateID),
		zap.Int("requested", count),
		zap.Int("consumed", consumed),
		zap.Int("target_type", targetType),
		zap.Int("hp_healed", total.HPHealed),
		zap.Int("mp_restored", total.MPRestored))

	result := s.effectResultToMap(total)
	result["consumed"] = consumed
	result["remaining"] = it.StackCount
	result["item_id"] = it.ID
	result["template_id"] = it.TemplateID
	result["item"] = it
	result["sid"] = sid
	return result, nil
}

func (s *Service) applyMany(ctx context.Context, uctx *UseContext, char *character.Character, it *item.Item, tpl *models.ItemTemplateTemplate, count int) (*ItemEffectResult, int, error) {
	if uctx.targetsPet() && IsPetConsumable(tpl) {
		uctx.Quantity = count
		result, err := s.applyItemEffect(ctx, uctx, char, it, tpl)
		if err != nil {
			return nil, 0, err
		}
		return result, result.consumedUnits(), nil
	}
	if char.Level < int(tpl.ReqLevel) {
		return nil, 0, pkgerrors.ErrInsufficientLevel
	}
	uctx.EffectiveMaxHP, uctx.EffectiveMaxMP = s.computeEffectiveMax(ctx, char)

	total, consumed := NewEffectResult(), 0
	var buffs []*domainbuff.Buff
	for consumed < count {
		effect, err := s.applyItemEffect(ctx, uctx, char, it, tpl)
		if err != nil {
			if consumed == 0 {
				return nil, 0, err
			}
			break
		}
		total.merge(effect)
		if len(effect.GrantedBuffs) > 0 {
			for _, old := range buffs {
				effect.GrantedBuffs[0].Replaced = append(effect.GrantedBuffs[0].Replaced, old.Replaced...)
			}
			buffs = effect.GrantedBuffs
		}
		if !effect.ConsumeItem || effect.GiftBox != nil {
			break
		}
		consumed++
	}
	total.GrantedBuffs = buffs
	return total, consumed, nil
}

func (r *ItemEffectResult) consumedUnits() int {
	if !r.ConsumeItem {
		return 0
	}
	return max(1, r.ConsumedCount)
}

func (r *ItemEffectResult) merge(next *ItemEffectResult) {
	hp, mp := r.HPHealed+next.HPHealed, r.MPRestored+next.MPRestored
	items := append(r.GrantedItems, next.GrantedItems...)
	pets := append(r.Pets, next.Pets...)
	temp := append(r.TempBagItems, next.TempBagItems...)
	currencies := append(r.GrantedCurrencies, next.GrantedCurrencies...)
	refresh := r.RefreshCharacterView || next.RefreshCharacterView
	*r = *next
	r.HPHealed, r.MPRestored = hp, mp
	r.GrantedItems, r.Pets, r.TempBagItems, r.GrantedCurrencies = items, pets, temp, currencies
	r.RefreshCharacterView = refresh
}
