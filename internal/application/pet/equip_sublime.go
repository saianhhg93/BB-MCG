// Pet equipment Sublimation (sublimePetEquip/onValidateSublimePet) and Restrain (restrainPetEquip/onValidateRestrainPet):
// the pet side of the shared steps in application/item, plus the stats a sublimed piece gives its pet.
package pet

import (
	"context"
	"encoding/json"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

func isPetAttackEquipPos(pos int) bool {
	switch pos {
	case 50, 51, 52, 56:
		return true
	default:
		return false
	}
}

func parsePetFlagMap(raw interface{}) map[string]interface{} {
	out := make(map[string]interface{})
	str, ok := raw.(string)
	if !ok || str == "" {
		return out
	}
	_ = json.Unmarshal([]byte(str), &out)
	return out
}

func (s *Service) SublimePetEquip(ctx context.Context, charID, equID, dustID int64, autoBuy bool) (*appitem.SublimeResult, error) {
	bench, equ, tpl, err := s.openPetBench(ctx, charID, equID)
	if err != nil {
		return nil, err
	}
	defer bench.Close()
	if petEquDisplayColor(equ) < 3 {
		return nil, appitem.Refusal("Đặt trang bị đủ điều kiện")
	}
	res, err := bench.SublimeStep(ctx, equ, dustID, func(level int) (int, float64) {
		row := s.gameDataManager.GetSublimationPet(level)
		if row == nil {
			return 0, 0
		}
		if isPetAttackEquipPos(int(tpl.Position)) {
			return max(int(row.ItemNum1), 1), float64(row.Rate)
		}
		return max(int(row.ItemNum2), 1), float64(row.Rate)
	}, autoBuy)
	return s.finishPetSublime(ctx, charID, res, err)
}

func (s *Service) RestrainPetEquip(ctx context.Context, charID, equID, dustID int64, element int, autoBuy bool) (*appitem.SublimeResult, error) {
	bench, equ, _, err := s.openPetBench(ctx, charID, equID)
	if err != nil {
		return nil, err
	}
	defer bench.Close()
	res, err := bench.RestrainStep(ctx, equ, dustID, element, autoBuy)
	return s.finishPetSublime(ctx, charID, res, err)
}

func (s *Service) finishPetSublime(ctx context.Context, charID int64, res *appitem.SublimeResult, err error) (*appitem.SublimeResult, error) {
	if err == nil && res.Equip != nil && res.Equip.SlotType == domainitem.SlotTypePetEquipped {
		s.syncPetByEquippedItem(ctx, charID, res.Equip.ID)
	}
	return res, err
}

func (s *Service) addPetSublimationBonus(bonuses *domainpet.EquipmentStatBonuses, item *domainitem.Item, template *models.EquiptTemplateTemplate) {
	if bonuses == nil || item == nil || template == nil || s.gameDataManager == nil {
		return
	}
	flagMap := parsePetFlagMap(item.Properties["flag"])
	subID := petEquipPropInt(flagMap, "sublimeId")
	if subID <= 0 {
		return
	}
	tier := s.gameDataManager.GetSublimationPet(subID)
	if tier == nil {
		return
	}
	if isPetAttackEquipPos(int(template.Position)) {
		addPetEquipmentPropBonus(bonuses, int(tier.Prop1), int(tier.PropNum1))
		addPetEquipmentPropBonus(bonuses, int(tier.Prop2), int(tier.PropNum2))
		return
	}
	addPetEquipmentPropBonus(bonuses, int(tier.Prop3), int(tier.PropNum3))
	addPetEquipmentPropBonus(bonuses, int(tier.Prop4), int(tier.PropNum4))
}
