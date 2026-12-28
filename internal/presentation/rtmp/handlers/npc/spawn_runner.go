// Hand-over of clicks and script choices to dungeons that run their own NPCs by code.
package npc

import (
	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/infrastructure/rtmp"
)

type SpawnRunner interface {
	ClickSpawn(ctx *rtmp.RPCContext, charID int64, spawn dungeonrun.Spawn) interface{}
	RunScript(ctx *rtmp.RPCContext, charID int64, funcID string) bool
}

func (h *Handler) SetSpawnRunner(r SpawnRunner) {
	h.spawnRunner = r
}

func (h *Handler) ownsSpawn(spawn *dungeonrun.Spawn) bool {
	if h.spawnRunner == nil || spawn == nil {
		return false
	}
	spec, ok := dungeonrun.SpecByMap(spawn.MapID)
	return ok && spec.Rejoin
}
