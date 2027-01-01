// Divine artifact numbers on the item side: the skills of a new piece (domain/magicweapon/skills.go), the quality roll of a
// new main artifact, its tier ("Vòng") and its stats when worn. The client shows main property x MW_GROW_MAP[level], refined
// lines x (1 + SUB_MW grow %) and gives nothing at durability 0 (EQUIPTFUNCPANEL_S[92]).
package item

import (
	"context"
	"math"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/gamedata/models"
)

func (s *Service) fillArtifactSkills(it *domainitem.Item, tpl *models.EquiptTemplateTemplate) bool {
	return domainmw.FillSkills(it, tpl, func(n int) int { return s.randomIntInclusive(0, n-1) })
}

func (s *Service) WornArtifacts(ctx context.Context, charID int64) ([]*domainitem.Item, error) {
	equipment, err := s.GetActiveEquipment(ctx, charID)
	if err != nil {
		return nil, err
	}
	worn := make([]*domainitem.Item, 0, domainmw.SlotPositionLast-domainmw.SlotPositionFirst+1)
	for _, it := range equipment {
		if domainmw.IsEquipped(it) && domainmw.IsMWTemplate(s.GetEquipmentTemplate(it.TemplateID)) {
			worn = append(worn, it)
		}
	}
	return worn, nil
}

func (s *Service) EnsureWornArtifactSkills(ctx context.Context, charID int64) error {
	worn, err := s.WornArtifacts(ctx, charID)
	if err != nil {
		return err
	}
	for _, it := range worn {
		tpl := s.GetEquipmentTemplate(it.TemplateID)
		if !s.fillArtifactSkills(it, tpl) {
			continue
		}
		if err := s.itemRepo.Update(ctx, it); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) rollMagicWeapon(it *domainitem.Item, tpl *models.EquiptTemplateTemplate, quality int) {
	s.fillArtifactSkills(it, tpl)
	if !domainmw.IsMainTemplate(tpl) {
		return
	}
	low, high := domainmw.QualityRatioRange(quality)
	roll := func(value float64) int {
		return s.randomIntInclusive(domainmw.ScaledMainProp(value, low), domainmw.ScaledMainProp(value, high))
	}
	it.Properties["mainProp1"], it.Properties["mainPropNum1"] = int(tpl.MainProp1), roll(tpl.MainPropNum1)
	it.Properties["mainProp2"], it.Properties["mainPropNum2"] = int(tpl.MainProp2), roll(tpl.MainPropNum2)
}

func magicWeaponTier(properties map[string]interface{}, templateValue float64) int {
	return domainmw.Tier(float64(equipPropertyInt(properties, "mainPropNum1")), templateValue)
}

func aggregateMagicWeaponStats(eq *domainitem.Item, tpl *models.EquiptTemplateTemplate, bonuses *character.EquipmentStatBonuses) {
	if domainmw.IsBroken(eq) {
		return
	}
	for _, keys := range [][2]string{{"mainProp1", "mainPropNum1"}, {"mainProp2", "mainPropNum2"}} {
		prop, value := equipPropertyInt(eq.Properties, keys[0]), equipPropertyInt(eq.Properties, keys[1])
		grown := float64(value) * domainmw.MainGrowMultiplier(prop, eq.StarLevel)
		addEquipmentPropBonus(bonuses, prop, int(grown+1e-9))
	}
	for _, keys := range [][2]string{{"prop1", "propNum1"}, {"prop2", "propNum2"}} {
		addEquipmentPropBonus(bonuses, equipPropertyInt(eq.Properties, keys[0]), equipPropertyInt(eq.Properties, keys[1]))
	}
	if !domainmw.IsSubTemplate(tpl) {
		return
	}
	flag := domainmw.ParseSubFlag(domainmw.PropString(eq, domainmw.PropKeyFlag))
	grow := 1 + domainmw.SubGrowPercent(eq.StarLevel)/100
	for i := 0; i < domainmw.SuccinctSlots; i++ {
		if slot := flag.Get(i); slot != nil {
			addRefinedLine(bonuses, slot.PropType, slot.PropVal*grow)
		}
	}
}

func addRefinedLine(bonuses *character.EquipmentStatBonuses, prop int, value float64) {
	stat := character.EquipmentPropToStat(prop)
	if stat != 0 && character.UsesFloatBonus(stat) && !character.EquipmentPropUsesPercent(prop) {
		bonuses.AddFloat(stat, math.Round(value*10)/10)
		return
	}
	addEquipmentPropBonus(bonuses, prop, int(value+1e-9))
}
