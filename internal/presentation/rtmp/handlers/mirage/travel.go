// Moving between the city, the waiting rooms and the floors. A leader brings the members who follow on the same floor; the way up opens to
// those who have won a fight on the floor since they arrived. The gate keeps the sweep away from players who are on their way.
package mirage

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"mcgame-server/internal/domain/activitytime"
	domaingroup "mcgame-server/internal/domain/group"
	domain "mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	maxTeam   = 5
	topRanks  = 3
	noteEarly = "Hãy đánh bại quái vật ở tầng này trước khi lên tầng trên"
)

func (h *Handler) within(conn *rtmp.Connection) bool {
	return conn != nil && domain.Sealed(placeOf(conn)) && conn.GetChannelID() == h.line().ID
}

func (h *Handler) enter(ctx *rtmp.RPCContext, charID int64, room int) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	conn := ctx.Connection
	if placeOf(conn) != domain.HomeMapID {
		return "Hãy đến gặp Sứ Giả Ảo Cảnh ở Đông Huyền Thành."
	}
	if room < 1 || room > domain.Rooms {
		return noteFailed
	}
	if h.fighting(charID, conn) {
		return noteBusy
	}
	if !h.Maze.Event().Entering(h.Maze.Now()) {
		return activitytime.Text(activitytime.Mirage, "Chỉ có thể vào phòng chờ từ 15:00 đến 15:30 chủ nhật, lần kế tiếp là ") + h.nextDay() + "."
	}
	char, err := h.Chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return noteFailed
	}
	if char.Level < domain.MinLevel {
		return "Cần đạt cấp 50 trở lên mới có thể tham gia Ảo Cảnh Tầm Bảo."
	}
	if line := h.line(); conn.GetChannelID() != line.ID {
		return "Ảo Cảnh Tầm Bảo chỉ mở ở kênh " + line.Name + ", hãy chuyển sang kênh đó."
	}
	if err := h.Maze.Enter(ctx.Context, charID); err != nil {
		return reason(err)
	}
	if !h.move(charID, domain.FirstRoom+room-1) {
		h.Maze.Leave(ctx.Context, charID)
		return noteFailed
	}
	note(conn, fmt.Sprintf(activitytime.Text(activitytime.Mirage, "Bạn đã vào phòng chờ %d. 15:30 hãy nói chuyện với sứ giả trong phòng để vào Ảo Cảnh."), room))
	return ""
}

func (h *Handler) move(charID int64, mapID int) bool {
	x, y := h.Places.GetSafePoint(mapID)
	return h.Scenes.TransportPlayer(charID, mapID, x, y)
}

func (h *Handler) team(ctx context.Context, charID int64) ([]int64, string) {
	conn := h.conn(charID)
	if !h.within(conn) {
		return nil, noteOutside
	}
	if h.fighting(charID, conn) {
		return nil, noteBusy
	}
	entries, err := h.Maze.Entries(ctx)
	if err != nil {
		h.Logger.Error("mirage entries not read", zap.Error(err))
		return nil, noteFailed
	}
	if !entries[charID].In {
		return nil, noteOutside
	}
	group, err := h.Groups.GetGroupByMember(ctx, charID)
	if err != nil {
		h.Logger.Error("mirage group not read", zap.Int64("char_id", charID), zap.Error(err))
		return nil, noteFailed
	}
	ids := []int64{charID}
	if group == nil || slices.ContainsFunc(group.Members, func(m domaingroup.Member) bool { return m.CharID == charID && m.AFK }) {
		return ids, ""
	}
	for _, m := range group.Members {
		other := h.conn(m.CharID)
		if m.CharID == charID || m.AFK || !entries[m.CharID].In || !h.within(other) || placeOf(other) != placeOf(conn) {
			continue
		}
		if m.CharID == group.LeaderID {
			return nil, noteLeader
		}
		if !h.fighting(m.CharID, other) && len(ids) < maxTeam {
			ids = append(ids, m.CharID)
		}
	}
	if group.LeaderID != charID {
		return []int64{charID}, ""
	}
	return ids, ""
}

func (h *Handler) climbers(ctx *rtmp.RPCContext, charID int64) (ids []int64, floor int, refusal string) {
	ids, refusal = h.team(ctx.Context, charID)
	if refusal == "" && !h.Maze.Event().Climbing(h.Maze.Now()) {
		refusal = activitytime.Text(activitytime.Mirage, noteNotYet)
	}
	return ids, domain.FloorOf(placeOf(ctx.Connection)), refusal
}

func (h *Handler) arrive(ids []int64, floor int, text string) {
	for _, id := range ids {
		if !h.move(id, domain.MapOf(floor)) {
			h.Logger.Warn("mirage traveller not moved", zap.Int64("char_id", id), zap.Int("floor", floor))
			continue
		}
		note(h.conn(id), text)
	}
}

func (h *Handler) start(ctx *rtmp.RPCContext, charID int64) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	ids, _, refusal := h.climbers(ctx, charID)
	if refusal != "" {
		return refusal
	}
	if !domain.IsRoom(placeOf(ctx.Connection)) {
		return ""
	}
	h.Maze.Moved(ids)
	h.arrive(ids, 1, "Bạn đã vào tầng 1 của Ảo Cảnh. Hãy đánh bại quái vật rồi tìm sứ giả để lên tầng trên.")
	return ""
}

func (h *Handler) up(ctx *rtmp.RPCContext, charID int64) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	ids, floor, refusal := h.climbers(ctx, charID)
	if refusal != "" {
		return refusal
	}
	if floor < 1 || floor >= domain.Floors {
		return ""
	}
	var behind []string
	for _, id := range ids {
		if !h.Maze.MayClimb(id, domain.MapOf(floor)) {
			behind = append(behind, h.nameOf(ctx.Context, id))
		}
	}
	if len(behind) > 0 {
		return noteEarly + ": " + strings.Join(behind, ", ") + "."
	}
	next := h.Maze.Climb(ctx.Context, ids, floor)
	text := fmt.Sprintf("Bạn đã lên tầng %d.", next)
	if next < floor {
		text = fmt.Sprintf("Sứ giả nhầm đường, bạn bị đưa xuống tầng %d.", next)
	}
	h.arrive(ids, next, text)
	if next == domain.Floors {
		h.finish(ctx.Context, ids)
	}
	return ""
}

func (h *Handler) nameOf(ctx context.Context, charID int64) string {
	if char, err := h.Chars.GetByID(ctx, charID); err == nil && char != nil {
		return char.Name
	}
	return "?"
}

func (h *Handler) finish(ctx context.Context, ids []int64) {
	done, err := h.Maze.Finish(ctx, ids)
	if err != nil {
		h.Logger.Error("mirage arrival not saved", zap.Int64s("char_ids", ids), zap.Error(err))
		for _, id := range ids {
			note(h.conn(id), "Chưa ghi nhận được thời gian lên tầng 20, hãy xuống rồi lên lại.")
		}
		return
	}
	for _, f := range done {
		note(h.conn(f.CharacterID), fmt.Sprintf(activitytime.Text(activitytime.Mirage, "Bạn là người thứ %d lên tới tầng 20! Sau 17:00 hãy gặp Sứ Giả Ảo Cảnh ở Đông Huyền Thành để nhận phần thưởng."), f.Rank))
		if f.Rank <= topRanks {
			h.Server.BroadcastToAll("onSystemMidMsg", fmt.Sprintf("%s là người thứ %d lên tới tầng 20 của Ảo Cảnh Tầm Bảo!", f.Name, f.Rank))
		}
	}
}

func (h *Handler) down(ctx *rtmp.RPCContext, charID int64) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	ids, floor, refusal := h.climbers(ctx, charID)
	if refusal != "" {
		return refusal
	}
	if floor <= 1 {
		return "Đây là tầng thấp nhất, chỉ có thể rời Ảo Cảnh."
	}
	next := h.Maze.Descend(ids, floor)
	h.arrive(ids, next, fmt.Sprintf("Bạn đã xuống tầng %d.", next))
	return ""
}

func (h *Handler) leave(ctx *rtmp.RPCContext, charID int64) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	if !domain.Sealed(placeOf(ctx.Connection)) {
		return ""
	}
	if h.fighting(charID, ctx.Connection) {
		return noteBusy
	}
	h.quit(ctx.Context, charID, ctx.Connection)
	h.move(charID, domain.HomeMapID)
	return ""
}

func (h *Handler) quit(ctx context.Context, charID int64, conn *rtmp.Connection) {
	h.Maze.Leave(ctx, charID)
	removed, err := h.Buffs.RemoveOf(ctx, charID, domain.PowerBuff, domain.ExpBuff, domain.VigourBuff)
	if err != nil {
		h.Logger.Error("mirage charms not taken off", zap.Int64("char_id", charID), zap.Error(err))
	}
	if conn == nil || len(removed) == 0 {
		return
	}
	for _, id := range removed {
		_ = conn.SendCallback("delBuff", id)
	}
	h.refreshStats(ctx, charID, conn)
}
