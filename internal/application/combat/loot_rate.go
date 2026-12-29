// Optional per-map drop rate of a creature loot row, for items that a creature only drops in one place.
package combat

func (s *Service) SetLootRateRule(fn func(mapID, creatureID, itemID, rate int) int) {
	s.lootRateRule = fn
}

func (s *Service) lootRate(mapID, creatureID, itemID, rate int) int {
	if s.lootRateRule == nil {
		return rate
	}
	return s.lootRateRule(mapID, creatureID, itemID, rate)
}
