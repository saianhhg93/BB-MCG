// Combat-side application of FIX_63(E/F/R1) class passive effects without bloating encounter.go or pvp.go.
package combat

import (
	"context"

	domainpassive "mcgame-server/internal/domain/classpassive"
	domaincombat "mcgame-server/internal/domain/combat"
)

type ClassPassiveProvider interface {
	CombatEffects(ctx context.Context, charID int64) domainpassive.CombatEffects
}

type GuildPassiveProvider interface {
	PetCatchRateBonus(ctx context.Context, charID int64) int
}

func (s *Service) SetClassPassiveProvider(p ClassPassiveProvider) {
	s.classPassives = p
}

func (s *Service) SetGuildPassiveProvider(p GuildPassiveProvider) {
	s.guildPassives = p
}

func (s *Service) guildCatchRateBonus(ctx context.Context, charID int64) int {
	if s == nil || s.guildPassives == nil || charID <= 0 {
		return 0
	}
	return s.guildPassives.PetCatchRateBonus(ctx, charID)
}

func (s *Service) applyPlayerClassPassives(ctx context.Context, player *domaincombat.Participant, charID int64) {
	if s == nil || s.classPassives == nil || player == nil || charID <= 0 {
		return
	}
	eff := s.classPassives.CombatEffects(ctx, charID)
	player.ElementChainDamageMult = eff.ElementChainDamageMult
	player.BattlePetPairPct = eff.BattlePetPairPct
}

func (s *Service) applyPetClassPassives(ctx context.Context, pet *domaincombat.Participant, ownerID int64) {
	if s == nil || s.classPassives == nil || pet == nil || ownerID <= 0 {
		return
	}
	if res := s.classPassives.CombatEffects(ctx, ownerID).PetDebuffResist; res > 0 {
		pet.DebuffResistPct += res
	}
}

func (s *Service) petCatchPoints(ctx context.Context, charID int64) int {
	if s == nil || s.classPassives == nil || charID <= 0 {
		return 0
	}
	return s.classPassives.CombatEffects(ctx, charID).PetCatchPoints
}

func (s *Service) applyBattleClassPassives(ctx context.Context, battle *domaincombat.Battle) {
	if s == nil || s.classPassives == nil || battle == nil {
		return
	}
	hasOwnPet := make(map[int64]bool)
	for _, pp := range battle.Participants {
		if pp != nil && pp.EntityType == domaincombat.ParticipantTypePet && pp.OwnerID > 0 {
			if pp.IsAlive {
				hasOwnPet[pp.OwnerID] = true
			}
			s.applyPetClassPassives(ctx, pp, pp.OwnerID)
		}
	}
	for _, p := range battle.Participants {
		if p == nil || p.EntityType != domaincombat.ParticipantTypeCharacter || p.EntityID <= 0 {
			continue
		}
		if hasOwnPet[p.EntityID] {
			p.ApplyPetPairPassive()
		}
	}
}
