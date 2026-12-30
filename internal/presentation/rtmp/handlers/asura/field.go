// Who may stand on the field, and the beat of the match. Before 16:00 everybody of level 80 may wait there; afterwards only those who were
// drawn into a camp, and they may leave and come back. The winners are sent home a minute after the end together with everybody else.
package asura

import (
	"context"
	"fmt"
	"time"

	appasura "mcgame-server/internal/application/asura"
	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/asura"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const (
	tickInterval = 2 * time.Second
	lastChannel  = 50
	afterglow    = time.Minute
	bathGap      = 20 * time.Second
)

func (h *Handler) admit(ctx *rtmp.RPCContext, charID int64) (appasura.Seat, string) {
	none, conn, contest, now := appasura.Seat{}, ctx.Connection, h.War.Contest(), h.War.Now()
	mapID, _ := conn.GetSceneInfo()
	switch {
	case onField(conn):
		return none, "Bạn đang ở trong Chiến Trường Tula."
	case h.Closed(mapID):
		return none, "Hãy rời khỏi nơi này trước khi vào Chiến Trường Tula."
	case h.fighting(charID, conn):
		return none, noteBusy
	}
	if err := h.War.Load(ctx.Context); err != nil {
		h.Logger.Error("asura match not loaded", zap.Error(err))
		return none, noteFailed
	}
	index := h.arenaOf(conn.GetChannelID())
	seat, seated := h.War.Seat(charID)
	switch {
	case contest.Lobby(now) && index < 0:
		return none, "Chiến Trường Tula chỉ mở ở kênh " + h.channelNames() + ", hãy chuyển kênh."
	case contest.Lobby(now) && len(h.Server.GetSceneManager().GetSceneConnections(conn.GetChannelID(), domain.MapID, 0)) >= domain.Crowd:
		return none, "Kênh này đã đủ 60 người, hãy thử kênh khác."
	case !contest.Lobby(now) && !contest.Fighting(now):
		return none, activitytime.Text(activitytime.Asura, "Chiến Trường Tula chỉ mở từ 15:30 đến 18:00 thứ bảy.")
	case contest.Fighting(now) && !seated:
		return none, activitytime.Text(activitytime.Asura, "Trận chiến đã bắt đầu, hãy vào trước 16:00 thứ bảy tuần sau.")
	case contest.Fighting(now) && index != seat.Arena:
		return none, "Hãy chuyển về kênh thi đấu của bạn để tiếp tục chiến đấu."
	}
	if winner, _, _ := h.War.State(seat.Arena); contest.Fighting(now) && winner != 0 {
		return none, "Trận chiến của bạn đã kết thúc."
	}
	char, err := h.Chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return none, noteFailed
	}
	if char.Level < domain.MinLevel {
		return none, "Cần đạt cấp 80 trở lên mới có thể vào Chiến Trường Tula."
	}
	group, err := h.Groups.GetGroupByMember(ctx.Context, charID)
	if err != nil {
		h.Logger.Error("asura group not read", zap.Int64("char_id", charID), zap.Error(err))
		return none, noteFailed
	}
	if group != nil {
		return none, "Trong chiến trường không thể lập nhóm, hãy rời nhóm trước."
	}
	return seat, ""
}

func (h *Handler) channelNames() string {
	out := ""
	for _, l := range h.lines() {
		if out != "" {
			out += ", "
		}
		out += l.Name
	}
	return out
}

func (h *Handler) enter(ctx *rtmp.RPCContext, charID int64) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	seat, refusal := h.admit(ctx, charID)
	if refusal != "" {
		return refusal
	}
	x, y := h.Places.GetSafePoint(domain.MapID)
	text := activitytime.Text(activitytime.Asura, "Hãy chờ đến 16:00, hệ thống sẽ chia hai phe và trận chiến bắt đầu.")
	if seat.Side != 0 {
		x, y = domain.Base(seat.Side, int(charID%2))
		text = "Bạn trở lại chiến trường, phe " + campNames[seat.Side] + "."
	}
	if !h.Scenes.TransportPlayer(charID, domain.MapID, x, y) {
		return noteFailed
	}
	delete(h.seen, ctx.Connection.ID)
	delete(h.shown, ctx.Connection.ID)
	note(ctx.Connection, text)
	return ""
}

func (h *Handler) sendHome(charID int64) {
	x, y := h.Places.GetSafePoint(domain.HomeMapID)
	h.Scenes.TransportPlayer(charID, domain.HomeMapID, x, y)
}

func (h *Handler) leave(ctx *rtmp.RPCContext, charID int64) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	if !onField(ctx.Connection) {
		return ""
	}
	if h.fighting(charID, ctx.Connection) {
		return noteBusy
	}
	h.sendHome(charID)
	return ""
}

func (h *Handler) heal(ctx *rtmp.RPCContext, charID int64) string {
	if !onField(ctx.Connection) || h.fighting(charID, ctx.Connection) {
		return noteBusy
	}
	if err := h.Healer.HealFree(ctx.Context, ctx.Connection, domain.WestGate); err != nil {
		h.Logger.Error("asura player not healed", zap.Int64("char_id", charID), zap.Error(err))
		return noteFailed
	}
	return "Đã trị thương xong!"
}

func (h *Handler) Run(ctx context.Context) {
	guard.Every(ctx, h.Logger, "asura event", tickInterval, func() { h.Tick(ctx) })
}

func (h *Handler) present() []*rtmp.Connection {
	var out []*rtmp.Connection
	for channel := 0; channel <= lastChannel; channel++ {
		out = append(out, h.Server.GetSceneManager().GetSceneConnections(channel, domain.MapID, 0)...)
	}
	return out
}

func (h *Handler) Tick(ctx context.Context) {
	h.gate.Lock()
	defer h.gate.Unlock()
	if err := h.War.Load(ctx); err != nil {
		h.Logger.Error("asura match not loaded", zap.Error(err))
		return
	}
	contest, now, present := h.War.Contest(), h.War.Now(), h.present()
	if contest.Lobby(now) && h.said != contest.Key() {
		h.said = contest.Key()
		h.Server.BroadcastToAll("onSystemMidMsg", "Chiến Trường Tula đã mở ở kênh "+h.channelNames()+activitytime.Text(activitytime.Asura, "! Người chơi cấp 80 trở lên hãy vào trước 16:00."))
	}
	if contest.Drawing(now) {
		for index, line := range h.lines() {
			h.draw(ctx, contest, index, line, present)
		}
	}
	reports := h.War.Step(ctx)
	stay := h.sweep(ctx, contest, now, present)
	for _, r := range reports {
		h.publish(r, now, stay)
	}
	h.showField(now, stay)
	h.War.ReleaseStale(h.Battles.IsCharacterInBattle)
	h.tend(ctx, now, stay)
	if contest.Over(now) && len(present) == 0 {
		h.rest()
	}
}

func (h *Handler) rest() {
	h.empty, h.seen, h.shown, h.bathed = map[string]bool{}, map[uint32]time.Time{}, map[uint32]bool{}, map[int64]time.Time{}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.duels, h.parcels, h.guarded = map[string]domain.Contest{}, map[int64][]string{}, map[int64]time.Time{}
}

func (h *Handler) draw(ctx context.Context, contest domain.Contest, index int, line Line, present []*rtmp.Connection) {
	key := fmt.Sprint(contest.Key(), "/", index)
	if _, _, drawn := h.War.State(index); drawn || h.empty[key] {
		return
	}
	var players []appasura.Player
	for _, conn := range present {
		if conn.GetChannelID() != line.ID {
			continue
		}
		if char, err := h.Chars.GetByID(ctx, conn.GetCharacterID()); err == nil && char != nil && char.Level >= domain.MinLevel {
			players = append(players, appasura.Player{ID: char.ID, Level: char.Level})
		}
	}
	sides, err := h.War.Draw(ctx, index, players)
	if err != nil {
		h.Logger.Error("asura camps not drawn", zap.Int("arena", index), zap.Error(err))
		return
	}
	if sides == nil {
		h.empty[key] = true
		for _, conn := range present {
			if conn.GetChannelID() == line.ID {
				note(conn, "Không đủ người tham gia, trận Tu La tuần này bị hủy.")
			}
		}
		return
	}
	turn := [3]int{}
	for _, p := range players {
		side, chosen := sides[p.ID]
		if !chosen {
			continue
		}
		x, y := domain.Base(side, turn[side])
		turn[side]++
		h.Scenes.TransportPlayer(p.ID, domain.MapID, x, y)
		_ = h.Daily.RecordTask(ctx, p.ID, dailyTask, 1)
		note(h.conn(p.ID), "Trận chiến bắt đầu! Bạn thuộc phe "+campNames[side]+". Hãy phá thành của phe "+campNames[domain.Foe(side)]+".")
	}
	h.Logger.Info("asura camps drawn", zap.String("contest", contest.Key()), zap.Int("arena", index), zap.Int("players", len(sides)))
}

func (h *Handler) allowed(contest domain.Contest, now time.Time, conn *rtmp.Connection) bool {
	index := h.arenaOf(conn.GetChannelID())
	if index < 0 {
		return false
	}
	if contest.Lobby(now) {
		return true
	}
	winner, ended, drawn := h.War.State(index)
	if !drawn {
		return contest.Drawing(now) && !h.empty[fmt.Sprint(contest.Key(), "/", index)]
	}
	seat, seated := h.War.Seat(conn.GetCharacterID())
	return seated && seat.Arena == index && (winner == 0 || now.Sub(ended) < afterglow)
}

func (h *Handler) sweep(ctx context.Context, contest domain.Contest, now time.Time, present []*rtmp.Connection) []*rtmp.Connection {
	var stay []*rtmp.Connection
	for _, conn := range present {
		charID := conn.GetCharacterID()
		if charID <= 0 {
			continue
		}
		if h.fighting(charID, conn) {
			stay = append(stay, conn)
			continue
		}
		h.AfterBattle(ctx, charID)
		if h.allowed(contest, now, conn) {
			h.revive(ctx, charID, conn)
			stay = append(stay, conn)
			continue
		}
		note(conn, "Bạn được đưa từ Chiến Trường Tula về Đông Huyền Thành.")
		h.revive(ctx, charID, conn)
		h.sendHome(charID)
	}
	return stay
}

func (h *Handler) revive(ctx context.Context, charID int64, conn *rtmp.Connection) {
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil || char.CurrentHP > 0 {
		return
	}
	if err := h.Healer.HealFree(ctx, conn, domain.WestGate); err != nil {
		h.Logger.Error("asura fallen not healed", zap.Int64("char_id", charID), zap.Error(err))
	}
	if seat, seated := h.War.Seat(charID); seated {
		x, y := domain.Base(seat.Side, int(charID%2))
		h.Scenes.TransportPlayer(charID, domain.MapID, x, y)
	}
}

func (h *Handler) tend(ctx context.Context, now time.Time, stay []*rtmp.Connection) {
	for _, conn := range stay {
		charID := conn.GetCharacterID()
		seat, seated := h.War.Seat(charID)
		if winner, _, _ := h.War.State(seat.Arena); !seated || winner != 0 || h.fighting(charID, conn) {
			continue
		}
		char, err := h.Chars.GetByID(ctx, charID)
		if err != nil || char == nil {
			continue
		}
		if domain.AtSpring(seat.Side, char.PosX, char.PosY) {
			if (char.CurrentHP < char.MaxHP || char.CurrentMP < char.MaxMP) && now.Sub(h.bathed[charID]) >= bathGap {
				h.bathed[charID] = now
				if err := h.Healer.HealFree(ctx, conn, domain.WestGate); err != nil {
					h.Logger.Error("asura spring did not heal", zap.Int64("char_id", charID), zap.Error(err))
				}
			}
			continue
		}
		if h.guard(charID, now) {
			continue
		}
		if id := h.War.Alarm(charID, char.PosX, char.PosY); id != 0 {
			h.strike(ctx, charID, conn, id)
		}
	}
}
