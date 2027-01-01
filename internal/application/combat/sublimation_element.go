// Combat encounter helpers for parsing character element IDs and attaching sublimation element modifiers.
package combat

import (
	"context"
	"strconv"
	"strings"

	"mcgame-server/internal/domain/combat"
	domainelement "mcgame-server/internal/domain/element"
	domainpet "mcgame-server/internal/domain/pet"
)

type characterSublimationElementProvider interface {
	AggregateSublimationElementMods(ctx context.Context, charID int64) ([7]float64, [7]float64)
}

type petSublimationElementProvider interface {
	AggregatePetSublimationElementMods(ctx context.Context, p *domainpet.Pet) ([7]float64, [7]float64)
}

func parseCharacterElementID(ee string) int {
	trimmed := strings.TrimSpace(ee)
	if trimmed == "" {
		return 0
	}
	parsed, err := strconv.Atoi(trimmed)
	if err != nil {
		return 0
	}
	return domainelement.NormalizeClientElementID(parsed)
}

func (s *Service) applyCharacterSublimationElementMods(ctx context.Context, p *combat.Participant, charID int64) {
	if s == nil || p == nil || charID <= 0 {
		return
	}
	if prov, ok := s.equipStatsProvider.(characterSublimationElementProvider); ok {
		p.SublimeElemBonus, p.SublimeElemReduce = prov.AggregateSublimationElementMods(ctx, charID)
		return
	}
	if s.itemService != nil {
		p.SublimeElemBonus, p.SublimeElemReduce = s.itemService.AggregateSublimationElementMods(ctx, charID)
	}
}

func (s *Service) applyPetSublimationElementMods(ctx context.Context, p *combat.Participant, battlePet *domainpet.Pet) {
	if s == nil || p == nil || battlePet == nil {
		return
	}
	if prov, ok := s.battlePetProvider.(petSublimationElementProvider); ok {
		p.SublimeElemBonus, p.SublimeElemReduce = prov.AggregatePetSublimationElementMods(ctx, battlePet)
		return
	}
	if s.petService != nil {
		p.SublimeElemBonus, p.SublimeElemReduce = s.petService.AggregatePetSublimationElementMods(ctx, battlePet)
	}
}
