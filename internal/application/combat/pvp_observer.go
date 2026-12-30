// Tells one listener how every battle between players ended, once nobody counts as fighting in it any more.
package combat

import (
	"context"

	"mcgame-server/internal/domain/combat"
)

type PVPEndObserver func(ctx context.Context, battle *combat.Battle, winner combat.Side)

func (s *Service) SetPVPEndObserver(observer PVPEndObserver) {
	s.pvpObserver = observer
}

func (s *Service) observePVPEnd(ctx context.Context, battle *combat.Battle, winner combat.Side) {
	if s.pvpObserver != nil && battle.BattleType == combat.BattleTypePVP {
		s.pvpObserver(ctx, battle, winner)
	}
}
