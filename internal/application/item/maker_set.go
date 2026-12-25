// Open-sourced by BaoLT

// Gear sets over the twelve ordinary gear positions: the signature set ("Bộ trang bị chữ ký", makerActive / qualityType)
// and the shining set ("Bộ trang bị lấp lánh", starType). Wings, dress, mount, gather gloves and artifacts never count.
// Quality rank = (colour code - 2) * 5 + prefix with green 2, blue 3, purple 4, orange 5 and prefix 5 = Trác Việt. That is the
// scale of qualityType in both clients: 10 excellent blue, 11 mixed purple, 15 excellent purple, 16 mixed orange, 20
// excellent orange. The prefix is the one the item tooltip shows. The set takes the lowest rank worn. Both sets add
// percentages that are summed before they apply.
package item

import (
	"context"

	"mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
)

const gearSetSlots = 12

var makerSetTiers = [...]int{20, 16, 15, 11, 10}

type MakerSetResult struct {
	Active      bool
	QualityType int
}

func (s *Service) CalculateMakerSet(ctx context.Context, charID int64) MakerSetResult {
	if s == nil || s.itemRepo == nil {
		return MakerSetResult{}
	}
	equipment, err := s.GetEquipment(ctx, charID)
	if err != nil {
		return MakerSetResult{}
	}
	return s.calculateMakerSetFromEquipment(equipment)
}

func fullGearSet(equipment []*domainitem.Item) []*domainitem.Item {
	gear := make([]*domainitem.Item, gearSetSlots)
	filled := 0
	for _, eq := range equipment {
		if eq == nil || eq.SlotIndex < 0 || eq.SlotIndex >= gearSetSlots {
			continue
		}
		if gear[eq.SlotIndex] == nil {
			filled++
		}
		gear[eq.SlotIndex] = eq
	}
	if filled < gearSetSlots {
		return nil
	}
	return gear
}

func (s *Service) gearQualityRank(eq *domainitem.Item) int {
	color := s.equipmentMakerColorCode(eq)
	if color <= 0 {
		return 0
	}
	return (color-2)*5 + equipmentContractPrefixType(eq.Properties, color)
}

func (s *Service) calculateMakerSetFromEquipment(equipment []*domainitem.Item) MakerSetResult {
	gear := fullGearSet(equipment)
	if gear == nil {
		return MakerSetResult{}
	}
	maker := equipPropertyString(gear[0].Properties, "maker")
	if maker == "" {
		return MakerSetResult{}
	}
	lowest := s.gearQualityRank(gear[0])
	for _, eq := range gear[1:] {
		if equipPropertyString(eq.Properties, "maker") != maker {
			return MakerSetResult{}
		}
		lowest = min(lowest, s.gearQualityRank(eq))
	}
	for _, tier := range makerSetTiers {
		if lowest >= tier {
			return MakerSetResult{Active: true, QualityType: tier}
		}
	}
	return MakerSetResult{}
}

func starSetType(equipment []*domainitem.Item) int {
	gear := fullGearSet(equipment)
	if gear == nil {
		return 0
	}
	lowest := gear[0].StarLevel
	for _, eq := range gear[1:] {
		lowest = min(lowest, eq.StarLevel)
	}
	if lowest < character.StarSetMin {
		return 0
	}
	return min(lowest, character.StarSetMax)
}

func (s *Service) aggregateGearSetStats(equipment []*domainitem.Item, bonuses *character.EquipmentStatBonuses) {
	add := func(hp, attack, magicAttack int) {
		bonuses.AddPercent(character.PropMaxHP, hp)
		bonuses.AddPercent(character.PropAttack, attack)
		bonuses.AddPercent(character.PropMagicAttack, magicAttack)
	}
	add(character.MakerSetBonuses(s.calculateMakerSetFromEquipment(equipment).QualityType))
	add(character.StarSetBonuses(starSetType(equipment)))
}

func (s *Service) ApplyCharacterMakerSetState(ctx context.Context, char *character.Character) {
	if char == nil {
		return
	}
	char.MakerActive, char.QualityType, char.StarType = false, 0, 0
	if s == nil || s.itemRepo == nil {
		return
	}
	equipment, err := s.GetEquipment(ctx, char.ID)
	if err != nil {
		return
	}
	signature := s.calculateMakerSetFromEquipment(equipment)
	char.MakerActive, char.QualityType = signature.Active, signature.QualityType
	char.StarType = starSetType(equipment)
}

func equipPropertyString(props map[string]interface{}, key string) string {
	if props == nil {
		return ""
	}
	val, ok := props[key]
	if !ok {
		return ""
	}
	str, ok := val.(string)
	if !ok {
		return ""
	}
	return str
}
