// What the scene shows: Ma Chiến and its gate on the first channel, the paid door at Quyến Cố Thành and the way out on every channel.
// The door carries a schedule in the game data that never matches, so the scene leaves it out and this source adds it.
package warspace

import (
	"context"
	"strconv"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appwarspace "mcgame-server/internal/application/warspace"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const tickInterval = 5 * time.Second

type spawn struct{ npcID, mapID, x, y int }

func (h *Handler) Run(ctx context.Context) {
	tick := func() { h.Tick(ctx) }
	guard.Do(h.Logger, "war space event", tick)
	guard.Every(ctx, h.Logger, "war space event", tickInterval, tick)
}

func (h *Handler) Tick(ctx context.Context) {
	if h.Space == nil {
		return
	}
	h.sync.Lock()
	defer h.sync.Unlock()
	if err := h.Space.Sync(ctx); err != nil {
		h.Logger.Error("ma chien state not read", zap.Error(err))
		return
	}
	h.refresh()
}

func (h *Handler) OnBossKilled(ctx context.Context, npcID, channelID int, killerID int64) {
	if h.Space == nil || npcID != appwarspace.BossNPC || channelID != h.Space.Channel() {
		return
	}
	h.sync.Lock()
	defer h.sync.Unlock()
	first, err := h.Space.Killed(ctx, killerID)
	if err != nil {
		h.Logger.Error("ma chien death not saved", zap.Error(err))
		return
	}
	if !first {
		return
	}
	h.refresh()
	if gate := h.Space.State().Gate; gate != nil {
		place := "một nơi trên Đại Lục Vô Ưu"
		if m := h.Data.GetMap(gate.MapID); m != nil && m.Name != "" {
			place = m.Name
		}
		h.Server.BroadcastToAll("onSystemMidMsg", "Ma Chiến đã bị đánh bại! "+h.npcName(dungeonrun.WarSpaceGateNPCID)+" xuất hiện tại "+place+" (Kênh 1) trong 1 giờ.")
	}
}

func (h *Handler) wanted() map[int]spawn {
	out := map[int]spawn{}
	state := h.Space.State()
	if state.BossAlive {
		out[appwarspace.BossNPC] = spawn{appwarspace.BossNPC, appwarspace.BossMap, appwarspace.BossX, appwarspace.BossY}
	}
	if g := state.Gate; g != nil {
		out[dungeonrun.WarSpaceGateNPCID] = spawn{dungeonrun.WarSpaceGateNPCID, g.MapID, g.X, g.Y}
	}
	return out
}

func (h *Handler) refresh() {
	h.mu.Lock()
	defer h.mu.Unlock()
	want, scenes := h.wanted(), h.Server.GetSceneManager()
	for id, old := range h.shown {
		if want[id] != old {
			delete(h.shown, id)
			scenes.BroadcastToScene(h.Space.Channel(), old.mapID, 0, "onNpcOff", id)
		}
	}
	for id, sp := range want {
		if _, known := h.shown[id]; !known {
			h.shown[id] = sp
			on := h.payload(sp)
			on["id"], on["map"] = id, strconv.Itoa(sp.mapID)
			scenes.BroadcastToScene(h.Space.Channel(), sp.mapID, 0, "onNpcOn", on)
		}
	}
}

func (h *Handler) payload(sp spawn) map[string]interface{} {
	entry := map[string]interface{}{"nid": sp.npcID, "x": sp.x, "y": sp.y, "name": h.npcName(sp.npcID), "resCode": int64(0), "type": 1}
	if tpl := h.Data.GetNPC(sp.npcID); tpl != nil {
		entry["resCode"], entry["type"] = int64(tpl.ResCode), int(tpl.Type)
	}
	return entry
}

func (h *Handler) AddTo(list map[string]interface{}, mapID, channelID int) {
	switch mapID {
	case dungeonrun.WarSpaceExitMapID:
		if tpl := h.Data.GetNPC(dungeonrun.WarSpacePaidNPCID); tpl != nil {
			list[strconv.Itoa(dungeonrun.WarSpacePaidNPCID)] = h.payload(spawn{dungeonrun.WarSpacePaidNPCID, mapID, int(tpl.PosX), int(tpl.PosY)})
		}
	case dungeonrun.WarSpaceMapID:
		list[strconv.Itoa(dungeonrun.WarSpaceGateNPCID)] = h.payload(spawn{dungeonrun.WarSpaceGateNPCID, mapID, dungeonrun.WarSpaceExitX, dungeonrun.WarSpaceExitY})
	}
	if h.Space == nil || channelID != h.Space.Channel() {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, sp := range h.shown {
		if sp.mapID == mapID {
			list[strconv.Itoa(id)] = h.payload(sp)
		}
	}
}
