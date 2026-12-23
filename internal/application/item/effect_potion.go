// Open-sourced by BaoLT

// Potion effect handler heals HP or MP for characters and pets based on template I1/I2 fields
// or the hardcoded potion lookup table.
package item

import (
	"context"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

const potionTargetPet = 2

type petPotionHealService interface {
	GetPetDetail(ctx context.Context, charID int64, petID int64) (*domainpet.Pet, error)
	GetActivePetForRecovery(ctx context.Context, charID int64) (*domainpet.Pet, error)
	Save(ctx context.Context, pet *domainpet.Pet) error
}

type potionEffectHandler struct {
	itemService *Service
}

func (h *potionEffectHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	if int(tpl.UseType) == 3 {
		return true
	}
	_, _, ok := GetPotionHealAmount(int(tpl.ID))
	return ok
}

func (h *potionEffectHandler) Apply(ctx context.Context, uctx *UseContext, char *character.Character, it *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	result := NewEffectResult()

	hpAmount := int(tpl.I1)
	mpAmount := int(tpl.I2)

	if hpAmount == 0 && mpAmount == 0 {
		if amount, kind, ok := GetPotionHealAmount(int(tpl.ID)); ok {
			switch kind {
			case PotionHealHP:
				hpAmount = amount
			case PotionHealMP:
				mpAmount = amount
			}
		}
	}

	if uctx != nil && uctx.TargetType == potionTargetPet {
		if pet, ok := h.resolveTargetPet(ctx, char.ID, uctx); ok && pet != nil {
			if pet.CurrentHP < 1 && pet.MaxHP > 0 {
				pet.CurrentHP = 1
			}
			if hpAmount > 0 && pet.MaxHP > 0 {
				missing := pet.MaxHP - pet.CurrentHP
				if hpAmount > missing {
					hpAmount = missing
				}
				if hpAmount > 0 {
					pet.CurrentHP += hpAmount
					result.HPHealed = hpAmount
				}
			}
			if mpAmount > 0 && pet.MaxMP > 0 {
				missing := pet.MaxMP - pet.CurrentMP
				if mpAmount > missing {
					mpAmount = missing
				}
				if mpAmount > 0 {
					pet.CurrentMP += mpAmount
					result.MPRestored = mpAmount
				}
			}
			if healer := h.petHealer(); healer != nil {
				if err := healer.Save(ctx, pet); err != nil {
					return nil, err
				}
			}
			result.UpdatedPets = []*domainpet.Pet{pet}
			return result, nil
		}
	}

	if hpAmount > 0 {
		maxHP := char.MaxHP
		if uctx != nil && uctx.EffectiveMaxHP > maxHP {
			maxHP = uctx.EffectiveMaxHP
		}
		missing := maxHP - char.CurrentHP
		if hpAmount > missing {
			hpAmount = missing
		}
		if hpAmount > 0 {
			char.CurrentHP += hpAmount
			result.HPHealed = hpAmount
		}
	}

	if mpAmount > 0 {
		maxMP := char.MaxMP
		if uctx != nil && uctx.EffectiveMaxMP > maxMP {
			maxMP = uctx.EffectiveMaxMP
		}
		missing := maxMP - char.CurrentMP
		if mpAmount > missing {
			mpAmount = missing
		}
		if mpAmount > 0 {
			char.CurrentMP += mpAmount
			result.MPRestored = mpAmount
		}
	}

	return result, nil
}

func (h *potionEffectHandler) petHealer() petPotionHealService {
	if h == nil || h.itemService == nil || h.itemService.petService == nil {
		return nil
	}
	healer, _ := h.itemService.petService.(petPotionHealService)
	return healer
}

func (h *potionEffectHandler) resolveTargetPet(ctx context.Context, charID int64, uctx *UseContext) (*domainpet.Pet, bool) {
	healer := h.petHealer()
	if healer == nil {
		return nil, false
	}
	petID := uctx.PetID
	if petID <= 0 {
		petID = uctx.TargetID
	}
	if petID > 0 {
		if pet, err := healer.GetPetDetail(ctx, charID, petID); err == nil && pet != nil {
			return pet, true
		}
	}
	if pet, err := healer.GetActivePetForRecovery(ctx, charID); err == nil && pet != nil {
		return pet, true
	}
	return nil, false
}
