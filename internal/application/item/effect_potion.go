// Open-sourced by BaoLT

// Potion effect handler heals HP or MP for characters and pets based on template I1/I2 fields
// or the hardcoded potion lookup table.
package item

import (
	"context"
	"fmt"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	potionTargetPet    = 2
	itemVitalitySource = 214
	itemVitalityPill   = 5374
)

func (s *Service) SetDailyActPointGranter(g DailyActPointGranter) {
	s.dailyActGranter = g
}

func vitalityItemPoints(itemID int) (int, bool) {
	switch itemID {
	case itemVitalitySource:
		return 100, true
	case itemVitalityPill:
		return 10, true
	default:
		return 0, false
	}
}

type potionEffectHandler struct {
	itemService *Service
}

func (h *potionEffectHandler) CanHandle(tpl *models.ItemTemplateTemplate) bool {
	if _, ok := vitalityItemPoints(int(tpl.ID)); ok {
		return true
	}
	if int(tpl.UseType) == 3 {
		return true
	}
	_, _, ok := GetPotionHealAmount(int(tpl.ID))
	return ok
}

func (h *potionEffectHandler) Apply(ctx context.Context, uctx *UseContext, char *character.Character, it *domainitem.Item, tpl *models.ItemTemplateTemplate) (*ItemEffectResult, error) {
	if pts, ok := vitalityItemPoints(int(tpl.ID)); ok {
		if h.itemService == nil || h.itemService.dailyActGranter == nil {
			return nil, pkgerrors.ErrCannotUseItem
		}
		if _, err := h.itemService.dailyActGranter.AddActivityPoints(ctx, char.ID, pts); err != nil {
			return nil, err
		}
		res := NewEffectResult()
		res.ConsumeItem = true
		res.Message = fmt.Sprintf("Nhận được %d điểm năng nổ.", pts)
		return res, nil
	}
	if uctx.targetsPet() {
		return h.itemService.applyPetConsumable(ctx, uctx, char, tpl)
	}
	if int(tpl.UseType) == 2 {
		return nil, refusePetItem("Vật phẩm này chỉ dùng cho pet, hãy chọn pet cần dùng!")
	}

	result := NewEffectResult()
	maxHPForAmount, maxMPForAmount := char.MaxHP, char.MaxMP
	if uctx != nil {
		maxHPForAmount = max(maxHPForAmount, uctx.EffectiveMaxHP)
		maxMPForAmount = max(maxMPForAmount, uctx.EffectiveMaxMP)
	}
	hpAmount, mpAmount, known := PotionAmounts(int(tpl.ID), char.Level, maxHPForAmount, maxMPForAmount)
	if !known {
		hpAmount, mpAmount = int(tpl.I1), int(tpl.I2)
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
