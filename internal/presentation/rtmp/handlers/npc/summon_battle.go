// Battles started by an item instead of an NPC click (Triệu Hồn Thạch). It follows the quest battle path,
// so the start callbacks, level scaling and turn watchdog are the same for Flash and H5.
package npc

import (
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	appcombat "mcgame-server/internal/application/combat"
)

func (h *Handler) StartSummonBattle(ctx *rtmp.RPCContext, characterID int64, creatureID int) error {
	battle, err := h.createSummonBattle(ctx, characterID, creatureID)
	if err != nil {
		return err
	}
	h.notifyQuestBattleStarted(ctx, battle)
	return nil
}

func (h *Handler) createSummonBattle(ctx *rtmp.RPCContext, characterID int64, creatureID int) (*combatdomain.Battle, error) {
	if h.combatService == nil || ctx == nil || ctx.Connection == nil {
		return nil, pkgerrors.ErrSystemError
	}
	enemy, err := h.combatService.BuildCreatureTemplateForCharacter(ctx.Context, characterID, creatureID)
	if err != nil {
		return nil, err
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	return h.combatService.StartPVEBattleWithMultipleEnemies(ctx.Context, characterID, mapID,
		ctx.Connection.GetChannelID(), []appcombat.NPCTemplateData{enemy}, ctx.Connection.IsPlayerInFront())
}
