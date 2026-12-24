// Wing instances created or recoloured by the item service: fixed stats are rolled for the final
// colour and no quality key is stored, so Flash and H5 print one number instead of a range.
package item

import (
	"context"
	"fmt"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

func isWingTemplate(tpl *models.EquiptTemplateTemplate) bool {
	return tpl != nil && int(tpl.Kind) == domainitem.WingKind
}

func WingBaseStatsFromTemplate(tpl *models.EquiptTemplateTemplate) domainitem.WingBaseStats {
	if tpl == nil {
		return domainitem.WingBaseStats{}
	}
	return domainitem.WingBaseStats{
		MainProp1: int(tpl.MainProp1), MainPropNum1: int(tpl.MainPropNum1),
		MainProp2: int(tpl.MainProp2), MainPropNum2: int(tpl.MainPropNum2),
		Prop1: int(tpl.Prop1), PropNum1: int(tpl.PropNum1),
		Prop2: int(tpl.Prop2), PropNum2: int(tpl.PropNum2),
		BindPropNum: int(tpl.BindPropNum),
	}
}

func (s *Service) rollWingInstance(it *domainitem.Item, tpl *models.EquiptTemplateTemplate, color int) {
	it.ColorCode = domainitem.ClampWingColor(color)
	if it.Properties == nil {
		it.Properties = make(map[string]interface{})
	}
	rolled := domainitem.RollWingStats(WingBaseStatsFromTemplate(tpl), it.ColorCode, 1, func(n int) int {
		return s.randomIntInclusive(0, n-1)
	})
	for key, value := range rolled {
		it.Properties[key] = value
	}
	it.Properties["color"] = fmt.Sprintf("%d", it.ColorCode)
	domainitem.StripWingQualityKeys(it.Properties)
}

func (s *Service) updateWingQuality(ctx context.Context, it *domainitem.Item, tpl *models.EquiptTemplateTemplate, quality int, prefixType int) (*domainitem.Item, error) {
	if color := domainitem.WingColorFromQuality(quality); color != it.ColorCode {
		s.rollWingInstance(it, tpl, color)
	}
	if it.Properties == nil {
		it.Properties = make(map[string]interface{})
	}
	domainitem.StripWingQualityKeys(it.Properties)
	if prefixType = domainitem.NormalizeEquipmentPrefixType(prefixType); prefixType > 0 {
		it.Properties["preNameType"] = prefixType
	}
	if err := s.itemRepo.Update(ctx, it); err != nil {
		return nil, err
	}
	return it, nil
}
