// Starts a Tinh Cung battle for a whole party and announces it to every member.
package combat

import (
	"context"

	appcombat "mcgame-server/internal/application/combat"
	combatdomain "mcgame-server/internal/domain/combat"
	pkgerrors "mcgame-server/pkg/errors"
)

func (h *Handler) StartStarBattle(ctx context.Context, roster []int64, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, sid, level int) (*combatdomain.Battle, error) {
	if h.combatService == nil {
		return nil, pkgerrors.ErrInvalidInput
	}
	battle, err := h.combatService.StartStageBattle(ctx, roster, 0, channelID, enemies, playerInFront, nil)
	if err != nil {
		return nil, err
	}
	battle.BattleType = combatdomain.BattleTypeStarInstance
	battle.WarMapSid, battle.WarMapLevel = sid, level
	h.notifyBattleStarted(battle)
	return battle, nil
}
