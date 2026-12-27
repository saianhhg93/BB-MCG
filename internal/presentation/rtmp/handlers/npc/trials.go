// Trials Trainer NPC (2098..2102) menu and fight/leave script delegates.
package npc

import (
	"fmt"
	"strconv"
	"strings"

	"mcgame-server/internal/application/stagerun"
	"mcgame-server/internal/infrastructure/rtmp"
)

type TrialsTrainerHandler interface {
	HandleTrialsTrainerFight(ctx *rtmp.RPCContext, charID int64, floor int)
	HandleTrialsTrainerLeave(ctx *rtmp.RPCContext, charID int64)
}

func (h *Handler) SetTrialsTrainerHandler(t TrialsTrainerHandler) {
	h.trialsTrainer = t
}

func (h *Handler) tryHandleTrialsTrainerClick(ctx *rtmp.RPCContext, _ int64, npcID int) bool {
	spec, ok := stagerun.TrialsFloorByNPC(npcID)
	if !ok {
		return false
	}
	npcName := "Huấn Luyện Viên"
	if h.gameData != nil {
		if npc := h.gameData.GetNPC(npcID); npc != nil && npc.Name != "" {
			npcName = npc.Name
		}
	}
	content := fmt.Sprintf("Boss ải %d: %s\nHãy chuẩn bị kỹ trước khi khiêu chiến!", spec.Floor, spec.Name)
	options := []map[string]interface{}{
		{"label": "Khiêu chiến", "func": fmt.Sprintf("trials_fight_%d", spec.Floor)},
		{"label": "Rời khỏi", "func": "trials_leave"},
	}
	_ = ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options)
	return true
}

func (h *Handler) handleTrialsTrainerScript(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error) {
	if funcID == "trials_leave" {
		if h.trialsTrainer != nil {
			h.trialsTrainer.HandleTrialsTrainerLeave(ctx, characterID)
		}
		return true, nil
	}
	if strings.HasPrefix(funcID, "trials_fight_") {
		floor, _ := strconv.Atoi(strings.TrimPrefix(funcID, "trials_fight_"))
		if h.trialsTrainer != nil {
			h.trialsTrainer.HandleTrialsTrainerFight(ctx, characterID, floor)
		}
		return true, nil
	}
	return false, nil
}
