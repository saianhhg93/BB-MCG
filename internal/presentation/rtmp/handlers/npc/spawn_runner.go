// Hand-over of clicks and script choices to dungeons that run their own NPCs by code, and to the keepers of Ảo Ma Tháp.
package npc

import (
	"strconv"
	"strings"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/infrastructure/rtmp"
)

type SpawnRunner interface {
	ClickSpawn(ctx *rtmp.RPCContext, charID int64, spawn dungeonrun.Spawn) interface{}
	RunScript(ctx *rtmp.RPCContext, charID int64, funcID string) bool
}

type TowerDesk interface {
	ClickNPC(ctx *rtmp.RPCContext, npcID int) bool
	RunScript(ctx *rtmp.RPCContext, charID int64, funcID string) bool
	Enter(ctx *rtmp.RPCContext, charID int64, npcID int, challenge bool)
}

func (h *Handler) AddSpawnRunner(dungeonKey string, r SpawnRunner) {
	if h.spawnRunners == nil {
		h.spawnRunners = make(map[string]SpawnRunner)
	}
	h.spawnRunners[dungeonKey] = r
}

func (h *Handler) runnerOf(spawn *dungeonrun.Spawn) SpawnRunner {
	if spawn == nil {
		return nil
	}
	spec, _ := dungeonrun.SpecByMap(spawn.MapID)
	return h.spawnRunners[spec.Key]
}

func (h *Handler) SetTowerDesk(d TowerDesk) {
	h.towerDesk = d
}

func (h *Handler) runTowerScript(ctx *rtmp.RPCContext, charID int64, funcID string) error {
	if h.towerDesk != nil {
		h.towerDesk.RunScript(ctx, charID, funcID)
		return nil
	}
	npcID, _ := strconv.Atoi(funcID[strings.LastIndex(funcID, "_")+1:])
	return ctx.Connection.SendCallback("onNpcMsg", npcID, "Tính năng này chưa mở.")
}
