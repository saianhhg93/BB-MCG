// Tells the instance scripts (steles, portals, boss chains) that a player has finished watching a won battle.
package combat

import (
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
)

type instanceVictoryRecorder interface {
	OnInstanceBattleWon(ctx *rtmp.RPCContext, charID int64, battle *combatdomain.Battle)
}

func (h *Handler) SetInstanceVictoryRecorder(r instanceVictoryRecorder) {
	h.instanceVictory = r
}
