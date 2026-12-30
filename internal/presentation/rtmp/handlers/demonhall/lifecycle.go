// The hall as the server drives it: monsters and chests come and go, idle teams are ambushed, and only entrants stay on the map.
// An entrant who logged in on another channel gets time to switch back to the hall channel before being sent home.
package demonhall

import (
	"context"
	"math/rand"
	"strconv"
	"time"

	appdemonhall "mcgame-server/internal/application/demonhall"
	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/demonhall"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const (
	tickInterval = 5 * time.Second
	strayGrace   = 90 * time.Second
	lastChannel  = 50
)

func (h *Handler) Run(ctx context.Context) {
	guard.Every(ctx, h.Logger, "demon hall event", tickInterval, func() { h.Tick(ctx, h.Hall.Now()) })
}

func (h *Handler) Tick(ctx context.Context, now time.Time) {
	if err := h.Hall.Sync(ctx); err != nil {
		h.Logger.Error("demon hall state not synced", zap.Error(err))
	}
	h.Hall.ReleaseStale(h.Battles.IsCharacterInBattle)
	h.announce(now)
	h.refreshSpawns()
	h.sweep(ctx, now)
	if h.Hall.Ambushing() && now.Sub(h.lastAmbush) >= appdemonhall.AmbushEvery {
		h.lastAmbush = now
		h.ambush(ctx)
	}
}

func (h *Handler) once(key string) bool {
	if h.said[key] {
		return false
	}
	h.said[key] = true
	return true
}

func (h *Handler) announce(now time.Time) {
	day := domain.DayAt(now)
	if !day.Hunting(now) {
		h.said = map[string]bool{}
		return
	}
	if day.Registering(now) && h.once("open") {
		h.Server.BroadcastToAll("onSystemMidMsg", "Chu Ma Điện đã mở! Nhóm từ 3 người cấp 120 trở lên hãy đến "+domain.ChannelName+activitytime.Text(activitytime.DemonHall, ", gặp Sứ Giả Ma Điện tại Tử Tức Đảo trước 13:05."))
	}
}

func onHallMap(sm *rtmp.SceneManager) []*rtmp.Connection {
	var out []*rtmp.Connection
	for channel := 0; channel <= lastChannel; channel++ {
		out = append(out, sm.GetSceneConnections(channel, domain.MapID, 0)...)
	}
	return out
}

func (h *Handler) sweep(ctx context.Context, now time.Time) {
	h.gate.Lock()
	defer h.gate.Unlock()
	present, open := onHallMap(h.Server.GetSceneManager()), h.Hall.Open()
	if len(present) == 0 && !open {
		h.astray = map[int64]time.Time{}
		return
	}
	entrants, err := h.Hall.Entrants(ctx)
	if err != nil {
		h.Logger.Error("demon hall entrants not read", zap.Error(err))
		return
	}
	for _, conn := range present {
		charID := conn.GetCharacterID()
		if charID <= 0 || h.fighting(charID, conn) {
			continue
		}
		e, entered := entrants[charID]
		switch {
		case !open || !entered || e.Left:
			h.sendHome(ctx, charID)
		case conn.GetChannelID() != domain.ChannelID:
			h.warnStray(ctx, charID, conn, now)
		default:
			if _, back := h.astray[charID]; back {
				delete(h.astray, charID)
				h.showAll(conn)
			}
		}
	}
	for id, e := range entrants {
		conn := h.conn(id)
		if e.Left || conn == nil {
			continue
		}
		if mapID, _ := conn.GetSceneInfo(); mapID > 0 && mapID != domain.MapID {
			if err := h.Hall.Leave(ctx, id); err != nil {
				h.Logger.Error("demon hall leaving not saved", zap.Int64("char_id", id), zap.Error(err))
			}
		}
	}
}

func (h *Handler) warnStray(ctx context.Context, charID int64, conn *rtmp.Connection, now time.Time) {
	since, known := h.astray[charID]
	if !known {
		h.astray[charID] = now
		note(conn, "Hãy chuyển về "+domain.ChannelName+" trong 90 giây để tiếp tục Chu Ma Điện.")
		return
	}
	if now.Sub(since) >= strayGrace {
		delete(h.astray, charID)
		h.sendHome(ctx, charID)
	}
}

func (h *Handler) ambush(ctx context.Context) {
	entrants, err := h.Hall.Entrants(ctx)
	if err != nil {
		h.Logger.Error("demon hall entrants not read", zap.Error(err))
		return
	}
	for id := range entrants {
		conn := h.conn(id)
		if conn == nil || !inHall(conn) {
			continue
		}
		roster, refusal := h.roster(ctx, id, entrants)
		if refusal != "" || h.Hall.Roll(100) >= appdemonhall.AmbushPct {
			continue
		}
		free := h.Hall.FreeMonsters()
		if len(free) == 0 {
			return
		}
		spawnID := free[rand.Intn(len(free))]
		h.mu.Lock()
		npcID := h.shown[spawnID].NPCID
		h.mu.Unlock()
		if npcID == 0 {
			continue
		}
		if err := h.fight(ctx, roster, npcID, spawnID, true); err == nil {
			for _, member := range roster {
				note(h.conn(member), h.npcName(npcID)+" chủ động tập kích nhóm bạn!")
			}
		}
	}
}

func (h *Handler) payload(sp appdemonhall.Spawn) map[string]interface{} {
	entry := map[string]interface{}{"nid": sp.NPCID, "x": sp.X, "y": sp.Y, "name": h.npcName(sp.NPCID), "resCode": int64(0), "type": 1}
	if tpl := h.Data.GetNPC(sp.NPCID); tpl != nil {
		entry["resCode"], entry["type"] = int64(tpl.ResCode), int(tpl.Type)
	}
	return entry
}

func (h *Handler) AddTo(list map[string]interface{}, mapID, channelID int) {
	if mapID != domain.MapID || channelID != domain.ChannelID {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, sp := range h.shown {
		list[strconv.Itoa(id)] = h.payload(sp)
	}
}

func (h *Handler) arrival(sp appdemonhall.Spawn) map[string]interface{} {
	on := h.payload(sp)
	on["id"], on["map"] = sp.ID, strconv.Itoa(domain.MapID)
	return on
}

func (h *Handler) showAll(conn *rtmp.Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, sp := range h.shown {
		_ = conn.SendCallback("onNpcOff", id)
		_ = conn.SendCallback("onNpcOn", h.arrival(sp))
	}
}

func (h *Handler) refreshSpawns() {
	fresh := h.syncShown()
	for _, npcID := range []int{domain.LeaderNPC, domain.KingNPC, domain.ChestNPC} {
		if fresh[npcID] {
			h.toHall("onSystemMidMsg", h.npcName(npcID)+" đã xuất hiện!")
		}
	}
}

func (h *Handler) syncShown() map[int]bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	want := map[int]appdemonhall.Spawn{}
	for _, sp := range h.Hall.Spawns() {
		want[sp.ID] = sp
	}
	fresh := map[int]bool{}
	for id := range h.shown {
		if _, stays := want[id]; !stays {
			delete(h.shown, id)
			h.toHall("onNpcOff", id)
		}
	}
	for id, sp := range want {
		if _, known := h.shown[id]; !known {
			h.shown[id] = sp
			fresh[sp.NPCID] = true
			h.toHall("onNpcOn", h.arrival(sp))
		}
	}
	return fresh
}

func (h *Handler) toHall(method string, arg interface{}) {
	h.Server.GetSceneManager().BroadcastToScene(domain.ChannelID, domain.MapID, 0, method, arg)
}
