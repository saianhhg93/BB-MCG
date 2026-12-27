// NPCs that only some characters see, such as an instance portal that opens after its guards are beaten.
//
// onCreateNpcs means different things on the two clients: H5 replaces every NPC on the map with the list, Flash only adds
// the ones in it. So H5 gets the whole list again and Flash gets just the NPCs that appeared; a beaten monster leaves the
// Flash map at the next scene load.
package scene

import (
	"context"
	"maps"
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type characterNPCFilter interface {
	HiddenNPCs(charID int64, mapID int) map[int]struct{}
}

func (h *Handler) SetCharacterNPCFilter(filters ...characterNPCFilter) {
	h.npcFilters = filters
}

func (h *Handler) privateNPCs(charID int64, mapID int) map[int]struct{} {
	hidden := make(map[int]struct{})
	for _, filter := range h.npcFilters {
		maps.Copy(hidden, filter.HiddenNPCs(charID, mapID))
	}
	return hidden
}

func (h *Handler) PushNPCList(ctx context.Context, conn *rtmp.Connection, charID int64, mapID int, revealed map[int]struct{}) {
	if conn == nil {
		return
	}
	list, err := h.buildNPCList(ctx, charID, mapID, conn.GetChannelID())
	if err != nil {
		h.logger.Warn("npc list not refreshed", zap.Int64("character_id", charID), zap.Error(err))
		return
	}
	if !conn.IsWebSocket() {
		list = onlyRevealed(list, revealed)
		if len(list) == 0 {
			return
		}
	}
	_ = h.sendCallback(conn, "onCreateNpcs", list)
}

func onlyRevealed(list map[string]interface{}, revealed map[int]struct{}) map[string]interface{} {
	out := make(map[string]interface{}, len(revealed))
	for key, value := range list {
		id, _ := strconv.Atoi(key)
		if row, ok := value.(map[string]interface{}); ok {
			if nid, ok := row["nid"].(int); ok {
				id = nid
			}
		}
		if _, found := revealed[id]; found {
			out[key] = value
		}
	}
	return out
}
