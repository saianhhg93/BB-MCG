// Combat-side application of FIX_63(E/F) class passive effects without bloating encounter.go or pvp.go.
package combat

import (
	"context"

	domainpassive "mcgame-server/internal/domain/classpassive"
	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/domain/stats"
)

type ClassPassiveProvider interface {
	CombatEffects(ctx context.Context, charID int64) domainpassive.CombatEffects
}

func (s *Service) SetClassPassiveProvider(p ClassPassiveProvider) {
	s.classPassives = p
}

func (s *Service) applyPlayerClassPassives(ctx context.Context, player *domaincombat.Participant, charID int64) {
	if s == nil || s.classPassives == nil || player == nil || charID <= 0 {
		return
	}
	eff := s.classPassives.CombatEffects(ctx, charID)
	player.ElementChainDamageMult = eff.ElementChainDamageMult
}

func (s *Service) petCatchRateBonus(ctx context.Context, charID int64) int {
	if s == nil || s.classPassives == nil || charID <= 0 {
		return 0
	}
	return s.classPassives.CombatEffects(ctx, charID).PetCatchRateBonus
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
			if res := s.classPassives.CombatEffects(ctx, pp.OwnerID).PetDebuffResist; res > 0 {
				pp.DebuffResistPct += res
			}
		}
	}
	for _, p := range battle.Participants {
		if p == nil || p.EntityType != domaincombat.ParticipantTypeCharacter || p.EntityID <= 0 {
			continue
		}
		if !hasOwnPet[p.EntityID] {
			continue
		}
		pct := s.classPassives.CombatEffects(ctx, p.EntityID).BattlePetPairPct
		if pct <= 0 {
			continue
		}
		p.Attack += p.Attack * pct / 100
		p.MagicAttack += p.MagicAttack * pct / 100
		p.Speed += p.Speed * pct / 100
		p.EffStats.Set(stats.PropPhysAtk, int64(p.Attack))
		p.EffStats.Set(stats.PropMagAtk, int64(p.MagicAttack))
		p.EffStats.Set(stats.PropSpeed, int64(p.Speed))
	}
}
