// The maze as the server drives it: announcements, envoys, monsters and chests put out and taken away, and only entrants of the right
// channel on its maps. Everybody is sent home when it closes; the disconnected may come back until then.
package mirage

import (
	"context"
	"strconv"
	"time"

	appmirage "mcgame-server/internal/application/mirage"
	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const tickInterval = 5 * time.Second

func (h *Handler) Run(ctx context.Context) {
	guard.Every(ctx, h.Logger, "mirage event", tickInterval, func() { h.Tick(ctx) })
}

func (h *Handler) Tick(ctx context.Context) {
	h.gate.Lock()
	defer h.gate.Unlock()
	event, now, present := h.Maze.Event(), h.Maze.Now(), h.present()
	if event.Closed(now) && len(present) == 0 {
		h.rest()
		return
	}
	h.announce(event, now)
	h.sweep(ctx, event.Open(now), present)
	h.Maze.ReleaseStale(h.Battles.IsCharacterInBattle)
	h.refresh()
}

func (h *Handler) rest() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.said, h.lured = map[string]bool{}, map[int64]time.Time{}
	h.parcels, h.shown = map[int64]parcel{}, map[int]map[int]appmirage.Spawn{}
}

func (h *Handler) announce(event domain.Event, now time.Time) {
	phase, text := "", ""
	_, chests := event.Wave(now)
	switch {
	case event.Entering(now):
		phase, text = "enter", "Phòng chờ Ảo Cảnh Tầm Bảo đã mở! Người chơi cấp 50 trở lên hãy đến kênh "+h.line().Name+activitytime.Text(activitytime.Mirage, ", gặp Sứ Giả Ảo Cảnh ở Đông Huyền Thành trước 15:30.")
	case chests:
		phase, text = "chests", "Bảo rương đã xuất hiện trong Ảo Cảnh!"
	case event.Climbing(now):
		phase, text = "start", "Lối vào Ảo Cảnh đã mở! Hãy nói chuyện với sứ giả trong phòng chờ để vào tầng 1."
	}
	if phase == "" || h.said[phase] {
		return
	}
	h.said[phase] = true
	if phase == "enter" {
		h.Server.BroadcastToAll("onSystemMidMsg", text)
		return
	}
	for _, conn := range h.present() {
		_ = conn.SendCallback("onSystemMidMsg", text)
	}
}

func (h *Handler) present() (out []*rtmp.Connection) {
	for _, line := range h.Lines() {
		for mapID := domain.FirstRoom; domain.Sealed(mapID); mapID++ {
			out = append(out, h.Server.GetSceneManager().GetSceneConnections(line.ID, mapID, 0)...)
		}
	}
	return out
}

func (h *Handler) sweep(ctx context.Context, open bool, present []*rtmp.Connection) {
	entries, err := h.Maze.Entries(ctx)
	if err != nil {
		h.Logger.Error("mirage entries not read", zap.Error(err))
		return
	}
	for _, conn := range present {
		charID := conn.GetCharacterID()
		if charID <= 0 || h.fighting(charID, conn) {
			continue
		}
		h.AfterBattle(ctx, charID)
		h.revive(ctx, charID, conn)
		if open && entries[charID].In && h.within(conn) {
			continue
		}
		note(conn, farewell(open, entries[charID].In))
		h.quit(ctx, charID, conn)
		h.move(charID, domain.HomeMapID)
	}
	for charID, e := range entries {
		conn := h.conn(charID)
		if e.In && conn != nil && placeOf(conn) > 0 && !domain.Sealed(placeOf(conn)) {
			h.quit(ctx, charID, conn)
		}
	}
}

func farewell(open, in bool) string {
	switch {
	case !open:
		return "Ảo Cảnh Tầm Bảo đã đóng cửa, bạn được đưa về Đông Huyền Thành."
	case !in:
		return "Bạn không tham gia Ảo Cảnh Tầm Bảo và được đưa về Đông Huyền Thành."
	}
	return "Bạn đã đổi kênh và bị đưa ra khỏi Ảo Cảnh Tầm Bảo."
}

func (h *Handler) revive(ctx context.Context, charID int64, conn *rtmp.Connection) {
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil || char.CurrentHP > 0 {
		return
	}
	if err := h.Healer.HealFree(ctx, conn, domain.CityEnvoy); err != nil {
		h.Logger.Error("mirage fallen not healed", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (h *Handler) refresh() {
	for floor := 1; floor <= domain.Floors; floor++ {
		h.refreshFloor(floor)
	}
}

func (h *Handler) refreshFloor(floor int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	want, scenes, channel := map[int]appmirage.Spawn{}, h.Server.GetSceneManager(), h.line().ID
	for _, sp := range h.Maze.Spawns(floor) {
		want[sp.ID] = sp
	}
	for id := range h.shown[floor] {
		if _, stays := want[id]; !stays {
			scenes.BroadcastToScene(channel, domain.MapOf(floor), 0, "onNpcOff", id)
		}
	}
	for id, sp := range want {
		if _, known := h.shown[floor][id]; !known {
			on := h.payload(sp)
			on["id"], on["map"] = id, strconv.Itoa(domain.MapOf(floor))
			scenes.BroadcastToScene(channel, domain.MapOf(floor), 0, "onNpcOn", on)
		}
	}
	h.shown[floor] = want
}

func (h *Handler) payload(sp appmirage.Spawn) map[string]interface{} {
	entry := map[string]interface{}{"nid": sp.NPCID, "x": sp.X, "y": sp.Y, "name": h.npcName(sp.NPCID), "resCode": int64(0), "type": 1}
	if tpl := h.Data.GetNPC(sp.NPCID); tpl != nil {
		entry["resCode"] = int64(tpl.ResCode)
	}
	return entry
}

func (h *Handler) AddTo(list map[string]interface{}, mapID, channelID int) {
	floor := domain.FloorOf(mapID)
	if floor == 0 || channelID != h.line().ID {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, sp := range h.shown[floor] {
		list[strconv.Itoa(id)] = h.payload(sp)
	}
}
