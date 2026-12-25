// Open-sourced by BaoLT

package npc

import (
	"strconv"
	"strings"

	"mcgame-server/internal/infrastructure/rtmp"
)

const npcTypeGuildBuild = 18

type guildBuildingBridge interface {
	BuildNPCMenu(ctx *rtmp.RPCContext, characterID int64, npcID int, extID int) (string, []map[string]interface{}, error)
	ExecBuildNPCScript(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error)
}

func (h *Handler) tryHandleGuildBuildingNPCClick(ctx *rtmp.RPCContext, characterID int64, npcID int) (bool, error) {
	if h.gameData == nil || h.guildBuilding == nil {
		return false, nil
	}
	npcTpl := h.gameData.GetNPC(npcID)
	if npcTpl == nil || int(npcTpl.Type) != npcTypeGuildBuild {
		return false, nil
	}
	extID, err := strconv.Atoi(strings.TrimSpace(npcTpl.Qid))
	if err != nil || extID <= 0 {
		return false, nil
	}
	content, options, err := h.guildBuilding.BuildNPCMenu(ctx, characterID, npcID, extID)
	if err != nil {
		return true, err
	}
	if len(options) > 0 {
		if err := ctx.Connection.SendCallbackSync("onList", npcID, npcTpl.Name, content, options); err != nil {
			return true, err
		}
		return true, nil
	}
	if err := ctx.Connection.SendCallback("onNpcMsg", npcID, content); err != nil {
		return true, err
	}
	return true, nil
}
