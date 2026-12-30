// Who may stand on the field. Fighters come in through the registrar only; the sweep sends everybody else home, takes note of fighters
// who walked out, and gives the disconnected three minutes to return to the right channel. The gate keeps the sweep, entries and attacks
// apart, so a fighter on the way in or into a battle is never taken for one who left.
package guildwar

import (
	"context"
	"time"

	appguildwar "mcgame-server/internal/application/guildwar"
	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const lastChannel = 50

func (h *Handler) enter(ctx *rtmp.RPCContext, charID int64) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	conn, war := ctx.Connection, h.War.War()
	if mapID, _ := conn.GetSceneInfo(); mapID != domain.HomeMapID {
		return "Hãy đến gặp Quản Lý Bang Hội Chiến ở Đông Huyền Thành."
	}
	if h.fighting(charID, conn) {
		return noteBusy
	}
	guild, err := h.Guilds.GetGuildByMember(ctx.Context, charID)
	if err != nil {
		h.Logger.Error("guild war member not read", zap.Int64("char_id", charID), zap.Error(err))
		return noteFailed
	}
	if guild == nil {
		return "Bạn chưa gia nhập bang hội nào."
	}
	m, side, err := h.matchOf(ctx.Context, war, guild.ID)
	if err != nil {
		h.Logger.Error("guild war matches not read", zap.Error(err))
		return noteFailed
	}
	if side < 0 {
		return "Bang hội của bạn không có trận Bang Hội Chiến tuần này."
	}
	if conn.GetChannelID() != m.ChannelID {
		return "Trận của bang bạn diễn ra ở " + h.lineName(m.ChannelID) + ", hãy chuyển sang kênh đó."
	}
	if err := h.War.Enter(ctx.Context, charID); err != nil {
		return reason(err)
	}
	if !h.toBase(charID, side) {
		h.War.Quit(ctx.Context, charID, appguildwar.StateLeft)
		return noteFailed
	}
	delete(h.away, charID)
	note(conn, activitytime.Text(activitytime.GuildWar, "Đã vào Chiến Trường Bang Hội. Giao chiến bắt đầu lúc 20:00, bạn có 100 điểm hành động."))
	return ""
}

func (h *Handler) matchOf(ctx context.Context, war domain.War, guildID int64) (appguildwar.Match, int, error) {
	matches, err := h.War.Matches(ctx, war)
	for _, m := range matches {
		if side := m.Side(guildID); side >= 0 {
			return m, side, err
		}
	}
	return appguildwar.Match{}, -1, err
}

func (h *Handler) AtWar(ctx context.Context, guildID int64) (bool, error) {
	war := h.War.War()
	if !war.FieldOpen(h.War.Now()) {
		return false, nil
	}
	_, side, err := h.matchOf(ctx, war, guildID)
	return side >= 0, err
}

func (h *Handler) toBase(charID int64, side int) bool {
	at := appguildwar.Bases[side]
	return h.Scenes.TransportPlayer(charID, domain.MapID, at[0], at[1])
}

func (h *Handler) sendHome(charID int64) {
	x, y := h.Places.GetSafePoint(domain.HomeMapID)
	h.Scenes.TransportPlayer(charID, domain.HomeMapID, x, y)
}

func (h *Handler) leave(ctx *rtmp.RPCContext, charID int64) {
	h.gate.Lock()
	defer h.gate.Unlock()
	if !onField(ctx.Connection) {
		return
	}
	if h.fighting(charID, ctx.Connection) {
		say(ctx, domain.HealerNPC, noteBusy)
		return
	}
	h.War.Quit(ctx.Context, charID, appguildwar.StateLeft)
	h.sendHome(charID)
}

func (h *Handler) heal(ctx *rtmp.RPCContext, charID int64) {
	if !onField(ctx.Connection) || h.fighting(charID, ctx.Connection) {
		note(ctx.Connection, noteBusy)
		return
	}
	if err := h.Healer.HealFree(ctx.Context, ctx.Connection, domain.HealerNPC); err != nil {
		h.Logger.Error("guild war fighter not healed", zap.Int64("char_id", charID), zap.Error(err))
		say(ctx, domain.HealerNPC, noteFailed)
		return
	}
	say(ctx, domain.HealerNPC, "Đã trị thương xong, hãy tiếp tục chiến đấu!")
}

func (h *Handler) present() []*rtmp.Connection {
	var out []*rtmp.Connection
	for channel := 0; channel <= lastChannel; channel++ {
		out = append(out, h.Server.GetSceneManager().GetSceneConnections(channel, domain.MapID, 0)...)
	}
	return out
}

func bySlot(matches []appguildwar.Match) map[int]appguildwar.Match {
	out := make(map[int]appguildwar.Match, len(matches))
	for _, m := range matches {
		out[m.Slot] = m
	}
	return out
}

func mayStay(f appguildwar.Fighter, m appguildwar.Match) bool {
	return f.State == appguildwar.StateIn && (m.State == appguildwar.MatchOpen || m.State == appguildwar.MatchWon && m.Winner == f.GuildID)
}

func (h *Handler) sweep(ctx context.Context, war domain.War, now time.Time, matches map[int]appguildwar.Match, fighters map[int64]appguildwar.Fighter, present []*rtmp.Connection) {
	open := war.FieldOpen(now)
	for _, conn := range present {
		charID := conn.GetCharacterID()
		if charID <= 0 || h.fighting(charID, conn) {
			continue
		}
		h.AfterBattle(ctx, charID)
		f, entered := fighters[charID]
		if !open || !entered || !mayStay(f, matches[f.Slot]) {
			note(conn, farewell(open, entered, f))
			h.sendHome(charID)
		}
	}
	if !open {
		h.away = map[int64]time.Time{}
		return
	}
	for id, f := range fighters {
		if m := matches[f.Slot]; mayStay(f, m) && m.State == appguildwar.MatchOpen {
			h.track(ctx, war, now, id, m)
		}
	}
}

func farewell(open, entered bool, f appguildwar.Fighter) string {
	switch {
	case !open || !entered:
		return "Chiến Trường Bang Hội không mở cho bạn, bạn được đưa về Đông Huyền Thành."
	case f.State == appguildwar.StateOut && f.Points <= 0:
		return "Bạn đã hết điểm hành động và được đưa về Đông Huyền Thành."
	case f.State != appguildwar.StateIn:
		return "Bạn đã mất tư cách tham chiến và được đưa về Đông Huyền Thành."
	}
	return "Bang Hội Chiến đã kết thúc. Hãy gặp Quản Lý Bang Hội Chiến để nhận thưởng trong 3 ngày."
}

func (h *Handler) track(ctx context.Context, war domain.War, now time.Time, charID int64, m appguildwar.Match) {
	conn, mapID := h.conn(charID), 0
	if conn != nil {
		mapID, _ = conn.GetSceneInfo()
	}
	since, gone := h.away[charID]
	switch {
	case mapID == domain.MapID && conn.GetChannelID() == m.ChannelID:
		if gone {
			delete(h.away, charID)
			h.showChests(conn)
		}
	case mapID > 0 && mapID != domain.MapID:
		delete(h.away, charID)
		h.War.Quit(ctx, charID, appguildwar.StateLeft)
	case !gone:
		h.away[charID] = now
		if mapID == domain.MapID {
			note(conn, "Hãy chuyển về "+h.lineName(m.ChannelID)+" trong 3 phút để tiếp tục Bang Hội Chiến.")
		}
	case now.Sub(since) >= domain.AwayGrace:
		delete(h.away, charID)
		state := appguildwar.StateOut
		if war.Gathering(now) {
			state = appguildwar.StateLeft
		}
		h.War.Quit(ctx, charID, state)
	}
}
