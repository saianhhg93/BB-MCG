// Gear remodelling rules shared by "Thăng cấp" and "Đổi chất lượng" (EQUIPTFUNCPANEL_S[48] and [73] of the client):
// level 4 materials give a purple piece, level 5 an excellent purple one (an orange piece keeps its quality), level 6 an
// orange one (an excellent orange piece stays excellent). Holes, gems, signature and awakening flags are never lost.
// Functions here change a clone only; SaveEquipment is the single write.
package item

import (
	"context"
	"strconv"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	qualityExcellentPurple = 20
	qualityExcellentOrange = 25
	kindMagicWeapon        = 8
	kindPetGear            = 9
	kindMount              = 10
	kindFashion            = 11
)

func IsRemodelGear(tpl *models.EquiptTemplateTemplate) bool {
	if tpl == nil {
		return false
	}
	switch int(tpl.Kind) {
	case kindMagicWeapon, kindPetGear, kindMount, kindFashion, domainitem.WingKind:
		return false
	}
	return true
}

func IsStarGear(tpl *models.EquiptTemplateTemplate) bool {
	return tpl != nil && (int(tpl.Kind) == kindPetGear || IsRemodelGear(tpl))
}

func RemodelQuality(materialLevel, currentQuality int, rollPrefix func() int) (int, bool) {
	orange := domainitem.EquipmentColorCodeFromQuality(currentQuality) == 5
	switch materialLevel {
	case 4:
		return 15 + rollPrefix(), !orange
	case 5:
		if orange {
			return currentQuality, true
		}
		return qualityExcellentPurple, true
	case 6:
		if currentQuality >= qualityExcellentOrange {
			return qualityExcellentOrange, true
		}
		return 20 + rollPrefix(), true
	default:
		return 0, false
	}
}

func SetGearBound(gear *domainitem.Item) {
	gear.IsBound = true
	if gear.Properties == nil {
		gear.Properties = make(map[string]interface{})
	}
	gear.Properties["binded"] = "1"
}

func SetGearStar(gear *domainitem.Item, star int) {
	if star < 0 {
		star = 0
	}
	if gear.Properties == nil {
		gear.Properties = make(map[string]interface{})
	}
	gear.StarLevel = star
	gear.Properties["upgradeNum"] = star
}

func (s *Service) RefitEquipment(gear *domainitem.Item, tpl *models.EquiptTemplateTemplate, quality int) {
	if gear.Properties == nil {
		gear.Properties = make(map[string]interface{})
	}
	gear.ColorCode = domainitem.EquipmentColorCodeFromQuality(quality)
	gear.Properties["q"] = quality
	gear.Properties["quality"] = quality
	gear.Properties["color"] = strconv.Itoa(domainitem.EquipmentDisplayColorFromColorCode(gear.ColorCode))
	gear.Properties["preNameType"] = domainitem.EquipmentPrefixTypeFromQuality(quality)
	gear.Properties["element"] = s.randomEquipmentElementID()
	s.ApplyRandomizedEquipmentPropertyRolls(gear, tpl, quality)
}

func (s *Service) RaiseEquipment(gear *domainitem.Item, next *models.EquiptTemplateTemplate) {
	fresh := gear.Clone()
	fresh.TemplateID = int(next.ID)
	fresh.Durability, fresh.MaxDurability = nil, nil
	s.populateEquipmentProperties(fresh, next)
	if gear.Properties == nil {
		gear.Properties = make(map[string]interface{})
	}
	for key, value := range fresh.Properties {
		switch key {
		case "maker", "flag", "flag2", "flag3", "upgradeNum", "binded", "timeStamp":
			if _, kept := gear.Properties[key]; kept {
				continue
			}
		}
		gear.Properties[key] = value
	}
	gear.TemplateID = fresh.TemplateID
	gear.Durability, gear.MaxDurability = fresh.Durability, fresh.MaxDurability
}

func (s *Service) SaveEquipment(ctx context.Context, charID int64, gear *domainitem.Item) error {
	if gear == nil {
		return pkgerrors.ErrInvalidInput
	}
	current, err := s.GetItemByID(ctx, charID, gear.ID)
	if err != nil {
		return err
	}
	if !current.IsEquipment() || current.SlotType != gear.SlotType || current.SlotIndex != gear.SlotIndex {
		return pkgerrors.ErrInvalidInput
	}
	upgraded := current.TemplateID != gear.TemplateID
	if err := s.itemRepo.Update(ctx, gear.Clone()); err != nil {
		return err
	}
	if upgraded && s.questService != nil {
		_, _ = s.questService.OnItemCollected(ctx, charID, gear.TemplateID, 1)
	}
	return nil
}
