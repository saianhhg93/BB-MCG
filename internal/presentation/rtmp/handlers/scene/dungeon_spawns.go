// Per-run dungeon NPCs in the NPC list of a map, and the payload used when one appears while players are on the map.
package scene

import (
	"strconv"

	"mcgame-server/internal/application/dungeonrun"
)

type dungeonSpawnSource interface {
	SpawnsFor(charID int64, mapID int) []dungeonrun.Spawn
}

func (h *Handler) SetDungeonSpawns(src dungeonSpawnSource) {
	h.dungeonSpawns = src
}

func (h *Handler) SpawnPayload(spawn dungeonrun.Spawn) map[string]interface{} {
	entry := map[string]interface{}{
		"nid":     spawn.NPCID,
		"x":       spawn.X,
		"y":       spawn.Y,
		"name":    spawn.Name,
		"resCode": int64(0),
		"type":    1,
	}
	if h.gameData == nil {
		return entry
	}
	if tpl := h.gameData.GetNPC(spawn.NPCID); tpl != nil {
		entry["resCode"] = int64(tpl.ResCode)
		entry["type"] = int(tpl.Type)
		if spawn.Name == "" {
			entry["name"] = tpl.Name
		}
	}
	return entry
}

func (h *Handler) addDungeonSpawns(list map[string]interface{}, charID int64, mapID int) {
	if h.dungeonSpawns == nil {
		return
	}
	for _, spawn := range h.dungeonSpawns.SpawnsFor(charID, mapID) {
		list[strconv.Itoa(spawn.ID)] = h.SpawnPayload(spawn)
	}
}
