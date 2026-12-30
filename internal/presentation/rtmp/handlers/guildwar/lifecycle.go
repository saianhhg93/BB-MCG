// The war as the server drives it: pairs drawn after midnight, winners decided, chests put out and taken away. A war that nobody watched
// because the server was down is drawn (with every fee given back) or settled from the stored points on the next start.
package guildwar

import (
	"context"
	"fmt"
	"strconv"
	"time"

	appguildwar "mcgame-server/internal/application/guildwar"
	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const tickInterval = 5 * time.Second

func (h *Handler) Run(ctx context.Context) {
	guard.Every(ctx, h.Logger, "guild war event", tickInterval, func() { h.Tick(ctx) })
}

func (h *Handler) Tick(ctx context.Context) {
	h.gate.Lock()
	defer h.gate.Unlock()
	now := h.War.Now()
	war, active := domain.WarOf(now), domain.Latest(now)
	h.drawPairs(ctx, active)
	h.drawPairs(ctx, war)
	if war.FieldOpen(now) {
		active = war
	}
	present := h.present()
	if h.done == active.Key() && len(present) == 0 {
		h.forget()
		return
	}
	rows, err := h.War.Matches(ctx, active)
	if err != nil {
		h.Logger.Error("guild war matches not read", zap.Error(err))
		return
	}
	fighters, err := h.War.Fighters(ctx, active)
	if err != nil {
		h.Logger.Error("guild war fighters not read", zap.Error(err))
		return
	}
	h.announce(active, now, rows)
	h.sweep(ctx, active, now, bySlot(rows), fighters, present)
	pending := h.settle(ctx, active, rows)
	h.refreshChests(active, now, rows)
	if !pending && !now.Before(active.Close()) {
		h.done = active.Key()
	}
}

func (h *Handler) forget() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.fights, h.parcels, h.guarded = map[string]map[int64]int{}, map[int64]parcel{}, map[int64]time.Time{}
}

func (h *Handler) drawPairs(ctx context.Context, war domain.War) {
	pairs, err := h.War.Draw(ctx, war)
	if err != nil {
		h.Logger.Error("guild war not drawn", zap.String("war", war.Key()), zap.Error(err))
		return
	}
	if pairs == 0 {
		return
	}
	h.Logger.Info("guild war drawn", zap.String("war", war.Key()), zap.Int("pairs", pairs))
	matches, err := h.War.Matches(ctx, war)
	if err != nil {
		h.Logger.Error("guild war matches not read", zap.Error(err))
		return
	}
	for _, m := range matches {
		for side, id := range m.Guilds {
			h.tellGuild(ctx, id, fmt.Sprintf(activitytime.Text(activitytime.GuildWar, "Bang Hội Chiến: đối thủ tuần này là %s, giao chiến ở %s. 19:45 tối nay hãy gặp Quản Lý Bang Hội Chiến ở Đông Huyền Thành."),
				m.Names[1-side], h.lineName(m.ChannelID)))
		}
	}
}

func (h *Handler) once(key string) bool {
	if h.said[key] {
		return false
	}
	h.said[key] = true
	return true
}

func (h *Handler) announce(war domain.War, now time.Time, matches []appguildwar.Match) {
	switch {
	case !war.FieldOpen(now):
		h.said = map[string]bool{}
	case len(matches) == 0:
	case war.Gathering(now):
		if h.once("gather") {
			h.Server.BroadcastToAll("onSystemMidMsg", activitytime.Text(activitytime.GuildWar, "Chiến Trường Bang Hội đã mở! Thành viên các bang có trận hãy gặp Quản Lý Bang Hội Chiến ở Đông Huyền Thành trước 20:00."))
		}
	case war.Fighting(now):
		if h.once("fight") {
			h.toField(matches, "onSystemMidMsg", "Bang Hội Chiến bắt đầu! Hãy đánh bại thành viên bang đối địch.")
		}
	case h.once("truce"):
		h.toField(matches, "onSystemMidMsg", activitytime.Text(activitytime.GuildWar, "Đã hết giờ giao chiến. Kết quả sẽ có lúc 20:55."))
	}
}

func (h *Handler) toField(matches []appguildwar.Match, method string, arg interface{}) {
	for _, m := range matches {
		if m.State == appguildwar.MatchOpen {
			h.Server.GetSceneManager().BroadcastToScene(m.ChannelID, domain.MapID, 0, method, arg)
		}
	}
}

func (h *Handler) settle(ctx context.Context, war domain.War, matches []appguildwar.Match) (pending bool) {
	fighters, err := h.War.Fighters(ctx, war)
	if err != nil {
		h.Logger.Error("guild war fighters not read", zap.Error(err))
		return true
	}
	for i := range matches {
		m := &matches[i]
		winner, decided := h.War.Verdict(war, *m, fighters)
		if !decided {
			pending = pending || m.State == appguildwar.MatchOpen
			continue
		}
		done, err := h.War.Settle(ctx, war, *m, winner)
		if err != nil || !done {
			h.Logger.Error("guild war not settled", zap.String("war", war.Key()), zap.Int("slot", m.Slot), zap.Error(err))
			pending = true
			continue
		}
		m.Winner, m.State = winner, appguildwar.MatchWon
		if winner == 0 {
			m.State = appguildwar.MatchCancelled
		}
		h.Logger.Info("guild war settled", zap.String("war", war.Key()), zap.Int("slot", m.Slot), zap.Int64("winner", winner))
		h.proclaim(ctx, *m)
	}
	return pending
}

func (h *Handler) proclaim(ctx context.Context, m appguildwar.Match) {
	side := m.Side(m.Winner)
	if side < 0 {
		for _, id := range m.Guilds {
			h.tellGuild(ctx, id, "Hai bang đều không còn ai trên chiến trường, trận Bang Hội Chiến bị hủy.")
		}
		return
	}
	h.Server.BroadcastToAll("onSystemMidMsg", fmt.Sprintf("Chúc mừng bang %s đã đánh bại bang %s trong Bang Hội Chiến!", m.Names[side], m.Names[1-side]))
	h.tellGuild(ctx, m.Guilds[side], activitytime.Text(activitytime.GuildWar, "Bang ta đã thắng! Người còn ở lại chiến trường hãy mở Bảo Rương Bang Hội Chiến trước 21:00, mỗi người 2 lần."))
	h.tellGuild(ctx, m.Guilds[1-side], "Bang ta đã thua. Người tham chiến hãy gặp Quản Lý Bang Hội Chiến để nhận thưởng trong 3 ngày.")
}

func (h *Handler) refreshChests(war domain.War, now time.Time, matches []appguildwar.Match) {
	want := map[int]bool{}
	for _, m := range matches {
		if m.State == appguildwar.MatchWon && war.FieldOpen(now) {
			want[m.ChannelID] = true
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	scenes := h.Server.GetSceneManager()
	for channel := range h.chests {
		if !want[channel] {
			for _, sp := range appguildwar.Chests() {
				scenes.BroadcastToScene(channel, domain.MapID, 0, "onNpcOff", sp.ID)
			}
		}
	}
	for channel := range want {
		if !h.chests[channel] {
			for _, sp := range appguildwar.Chests() {
				scenes.BroadcastToScene(channel, domain.MapID, 0, "onNpcOn", h.arrival(sp))
			}
		}
	}
	h.chests = want
}

func (h *Handler) payload(sp appguildwar.Spawn) map[string]interface{} {
	entry := map[string]interface{}{"nid": domain.ChestNPC, "x": sp.X, "y": sp.Y, "name": h.npcName(domain.ChestNPC), "resCode": int64(0), "type": 1}
	if tpl := h.Data.GetNPC(domain.ChestNPC); tpl != nil {
		entry["resCode"], entry["type"] = int64(tpl.ResCode), int(tpl.Type)
	}
	return entry
}

func (h *Handler) arrival(sp appguildwar.Spawn) map[string]interface{} {
	on := h.payload(sp)
	on["id"], on["map"] = sp.ID, strconv.Itoa(domain.MapID)
	return on
}

func (h *Handler) AddTo(list map[string]interface{}, mapID, channelID int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if mapID != domain.MapID || !h.chests[channelID] {
		return
	}
	for _, sp := range appguildwar.Chests() {
		list[strconv.Itoa(sp.ID)] = h.payload(sp)
	}
}

func (h *Handler) showChests(conn *rtmp.Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.chests[conn.GetChannelID()] {
		return
	}
	for _, sp := range appguildwar.Chests() {
		_ = conn.SendCallback("onNpcOff", sp.ID)
		_ = conn.SendCallback("onNpcOn", h.arrival(sp))
	}
}
