// Wing feather stat aggregation for equipped wings (odd slots t1,t3,t5,t7,t9 for character).
package item

import (
	"strconv"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
)

const wingItemKind = 13

func (s *Service) isWingItem(eq *domainitem.Item) bool {
	if eq == nil {
		return false
	}
	if tpl := s.GetEquipmentTemplate(eq.TemplateID); tpl != nil && int(tpl.Kind) == wingItemKind {
		return true
	}
	return eq.SlotIndex == 22
}

func (s *Service) aggregateWingFeatherStats(eq *domainitem.Item, bonuses *character.EquipmentStatBonuses) {
	if eq == nil || bonuses == nil || eq.Properties == nil || s.gameDataRec == nil || !s.isWingItem(eq) {
		return
	}
	for hole := 1; hole <= 9; hole += 2 {
		tid := equipPropertyInt(eq.Properties, "t"+strconv.Itoa(hole))
		if tid <= 0 {
			continue
		}
		tpl := s.gameDataRec.GetItem(tid)
		if tpl == nil {
			continue
		}
		applyFeatherStatPairToChar(bonuses, int(tpl.I1), int(tpl.N1))
		applyFeatherStatPairToChar(bonuses, int(tpl.I2), int(tpl.N2))
		applyFeatherStatPairToChar(bonuses, int(tpl.I3), int(tpl.N3))
	}
}

func applyFeatherStatPairToChar(bonuses *character.EquipmentStatBonuses, propID, val int) {
	if bonuses == nil || propID <= 0 || val <= 0 {
		return
	}
	switch propID {
	case 1:
		bonuses.AddFlat(character.PropAttack, val)
	case 2:
		bonuses.AddFlat(character.PropMagicAttack, val)
	case 3:
		bonuses.AddFlat(character.PropHit, val)
	case 4:
		bonuses.AddFinal(13, float64(val))
	case 5:
		bonuses.AddFlat(character.PropDefense, val)
		bonuses.AddFlat(character.PropMagicDef, val)
	case 6:
		bonuses.AddFloat(character.PropResiCritical, float64(val))
	case 7:
		bonuses.AddFlat(character.PropMaxHP, val)
	case 8:
		bonuses.AddFlat(character.PropMaxMP, val)
	case 9:
		bonuses.AddFlat(character.PropSpeed, val)
	case 10:
		bonuses.AddFloat(character.PropRebornRate, float64(val))
	case 11:
		bonuses.AddFloat(character.PropConfusion, float64(val))
	case 12:
		bonuses.AddFloat(character.PropDizzy, float64(val))
	case 13:
		bonuses.AddFloat(character.PropPoison, float64(val))
	case 14:
		bonuses.AddFloat(character.PropRage, float64(val))
	case 15:
		bonuses.AddFloat(character.PropSleep, float64(val))
	case 16:
		bonuses.AddFloat(character.PropLight, float64(val))
	case 17:
		bonuses.AddFloat(character.PropResiConfusion, float64(val))
	case 18:
		bonuses.AddFloat(character.PropResiDizzy, float64(val))
	case 19:
		bonuses.AddFloat(character.PropResiPoison, float64(val))
	case 20:
		bonuses.AddFloat(character.PropResiRage, float64(val))
	case 21:
		bonuses.AddFloat(character.PropResiSleep, float64(val))
	case 22:
		bonuses.AddFloat(character.PropResiLight, float64(val))
	}
}
