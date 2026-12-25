// Battle effects of the worn divine artifacts: SP every turn (Nộ Mục), blocked hits (Ảo Linh, Chiến Phách), more
// experience (Tu Hành) and silver (Tụ Tài, Thần Phúc) for the wearer only. The percentage is taken of the reward before the
// experience books, so the two bonuses add up.
package combat

import (
	"context"

	"mcgame-server/internal/domain/combat"
	domainmw "mcgame-server/internal/domain/magicweapon"
)

type ArtifactEffectProvider interface {
	BattleEffects(ctx context.Context, characterID int64) domainmw.BattleEffects
}

func (s *Service) SetArtifactEffectProvider(p ArtifactEffectProvider) {
	s.artifactEffects = p
}

func (s *Service) artifactEffectsOf(ctx context.Context, charID int64) domainmw.BattleEffects {
	if s.artifactEffects == nil {
		return domainmw.BattleEffects{}
	}
	return s.artifactEffects.BattleEffects(ctx, charID)
}

func (s *Service) applyArtifactEffects(ctx context.Context, player *combat.Participant, charID int64) {
	effects := s.artifactEffectsOf(ctx, charID)
	player.TurnSP = effects.TurnSP
	player.BlockPhysicalPct, player.BlockMagicPct = effects.BlockPhysicalPct, effects.BlockMagicPct
}

func percentOf(amount int64, pct float64) int64 {
	if amount <= 0 || pct <= 0 {
		return 0
	}
	return int64(float64(amount)*pct/100 + 1e-9)
}
