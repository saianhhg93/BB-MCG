// Who may stand in the arena, and the board at the right of the screen. Players come in through NPC 1522 only and pay every time. The sweep
// revives the fallen for free and sends everybody home when the arena closes. A client hides the board while it loads a map, so it is shown
// one tick after the player was first seen inside.
package achilles

import (
	"context"
	"strconv"
	"time"

	appachilles "mcgame-server/internal/application/achilles"
	domain "mcgame-server/internal/domain/achilles"
	"mcgame-server/internal/domain/activitytime"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const (
	tickInterval = 5 * time.Second
	lastChannel  = 50
	boardStyle   = 1
)

func (h *Handler) admit(ctx *rtmp.RPCContext, charID int64) string {
	conn := ctx.Connection
	if mapID, _ := conn.GetSceneInfo(); mapID != domain.HomeMapID {
		return "Hãy đến gặp Quản Lý Liên Đấu Server ở Quyến Cố Thành."
	}
	if h.fighting(charID, conn) {
		return noteBusy
	}
	if !h.Arena.Contest().Open(h.Arena.Now()) {
		return activitytime.Text(activitytime.Achilles, noteClosed)
	}
	line, ok := h.line()
	if !ok {
		return noteFailed
	}
	if conn.GetChannelID() != line.ID {
		return "Chiến Trường Achilles chỉ mở ở kênh " + line.Name + ", hãy chuyển sang kênh đó."
	}
	char, err := h.Chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return noteFailed
	}
	if char.Level < domain.MinLevel {
		return "Cần đạt cấp 50 trở lên mới có thể vào Chiến Trường Achilles."
	}
	group, err := h.Groups.GetGroupByMember(ctx.Context, charID)
	if err != nil {
		h.Logger.Error("achilles group not read", zap.Int64("char_id", charID), zap.Error(err))
		return noteFailed
	}
	if group != nil {
		return "Trong chiến trường không thể lập nhóm, hãy rời nhóm trước."
	}
	return ""
}

func (h *Handler) enter(ctx *rtmp.RPCContext, charID int64) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	if refusal := h.admit(ctx, charID); refusal != "" {
		return refusal
	}
	char, err := h.Arena.Charge(ctx.Context, charID)
	if err != nil {
		return reason(err)
	}
	x, y := h.Places.GetSafePoint(domain.MapID)
	if !h.Scenes.TransportPlayer(charID, domain.MapID, x, y) {
		if _, err := h.Arena.Refund(ctx.Context, charID); err != nil {
			h.Logger.Error("achilles fee not given back", zap.Int64("char_id", charID), zap.Error(err))
		}
		return noteFailed
	}
	_ = ctx.Connection.SendCallback("onAddMoney", float64(charID), "money", float64(-domain.Fee), float64(char.Money))
	note(ctx.Connection, "Chào mừng đến Chiến Trường Achilles! Cứ 2 phút hệ thống sẽ ghép cặp một lần, hoặc bấm nút PK để truy sát bằng Gai Achilles.")
	return ""
}

func (h *Handler) sendHome(charID int64, conn *rtmp.Connection) {
	x, y := h.Places.GetSafePoint(domain.HomeMapID)
	h.Scenes.TransportPlayer(charID, domain.HomeMapID, x, y)
	_ = conn.SendCallback("DFUpdate", map[string]interface{}{"visible": false})
}

func (h *Handler) leave(ctx *rtmp.RPCContext, charID int64) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	if !inside(ctx.Connection) {
		return ""
	}
	if h.fighting(charID, ctx.Connection) {
		return noteBusy
	}
	h.sendHome(charID, ctx.Connection)
	return ""
}

func (h *Handler) heal(ctx *rtmp.RPCContext, charID int64) string {
	if !inside(ctx.Connection) || h.fighting(charID, ctx.Connection) {
		return noteBusy
	}
	if err := h.Healer.HealFree(ctx.Context, ctx.Connection, domain.GateNPC); err != nil {
		h.Logger.Error("achilles player not healed", zap.Int64("char_id", charID), zap.Error(err))
		return noteFailed
	}
	return "Đã trị thương xong!"
}

func (h *Handler) revive(ctx context.Context, charID int64, conn *rtmp.Connection) {
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil || char.CurrentHP > 0 {
		return
	}
	if err := h.Healer.HealFree(ctx, conn, domain.GateNPC); err != nil {
		h.Logger.Error("achilles fallen not healed", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (h *Handler) present() []*rtmp.Connection {
	var out []*rtmp.Connection
	for channel := 0; channel <= lastChannel; channel++ {
		out = append(out, h.Server.GetSceneManager().GetSceneConnections(channel, domain.MapID, 0)...)
	}
	return out
}

func (h *Handler) Run(ctx context.Context) {
	guard.Every(ctx, h.Logger, "achilles event", tickInterval, func() { h.Tick(ctx) })
}

func (h *Handler) Tick(ctx context.Context) {
	h.gate.Lock()
	defer h.gate.Unlock()
	contest, now := h.Arena.Contest(), h.Arena.Now()
	open, present := contest.Open(now), h.present()
	h.announce(contest, now)
	stay := h.sweep(ctx, open, present)
	if !open {
		h.round = 0
		if len(stay) == 0 {
			h.rest()
		}
		return
	}
	if round := contest.Round(now); round != h.round {
		h.round = round
		h.pair(ctx, contest, stay)
		h.tellRound(contest, now, stay)
	}
	h.showBoards(ctx, contest, stay)
}

func (h *Handler) rest() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.boarded, h.parcels = map[uint32]bool{}, map[int64][]parcel{}
	h.tired, h.guarded = map[int64]time.Time{}, map[int64]time.Time{}
}

func (h *Handler) announce(contest domain.Contest, now time.Time) {
	if contest.Round(now) > 0 || h.said == contest.Key() {
		return
	}
	h.said = contest.Key()
	h.Server.BroadcastToAll("onSystemMidMsg", activitytime.Text(activitytime.Achilles, "Chiến Trường Achilles đã mở đến 22:00! Dũng sĩ từ cấp 50 hãy gặp Quản Lý Liên Đấu Server ở Quyến Cố Thành."))
}

func (h *Handler) sweep(ctx context.Context, open bool, present []*rtmp.Connection) []*rtmp.Connection {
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
		h.revive(ctx, charID, conn)
		if open && h.inArena(conn) {
			stay = append(stay, conn)
			continue
		}
		note(conn, "Chiến Trường Achilles đã đóng cửa hoặc không mở ở kênh này, bạn được đưa về Quyến Cố Thành.")
		h.sendHome(charID, conn)
	}
	return stay
}

func (h *Handler) tellRound(contest domain.Contest, now time.Time, stay []*rtmp.Connection) {
	if wait := contest.NextRound(now); wait > 0 {
		for _, conn := range stay {
			_ = conn.SendCallback("DFUpdate", map[string]interface{}{"nextRound": float64(wait.Milliseconds())})
		}
	}
}

func (h *Handler) boardState(contest domain.Contest, now time.Time, wins int) map[string]interface{} {
	state := map[string]interface{}{"visible": true, "style": boardStyle, "score": wins}
	if wait := contest.NextRound(now); wait > 0 {
		state["nextRound"] = float64(wait.Milliseconds())
	}
	return state
}

func (h *Handler) showBoards(ctx context.Context, contest domain.Contest, stay []*rtmp.Connection) {
	seen, fresh := make(map[uint32]bool, len(stay)), []*rtmp.Connection(nil)
	for _, conn := range stay {
		shown, known := h.boarded[conn.ID]
		seen[conn.ID] = shown
		if known && !shown && !conn.IsInBattle() {
			fresh = append(fresh, conn)
		}
	}
	h.boarded = seen
	if len(fresh) == 0 {
		return
	}
	board, err := h.Arena.Board(ctx)
	if err != nil {
		h.Logger.Error("achilles board not read", zap.Error(err))
		return
	}
	wins := make(map[int64]int, len(board))
	for _, f := range board {
		wins[f.CharacterID] = f.Total
	}
	for _, conn := range fresh {
		state := h.boardState(contest, h.Arena.Now(), wins[conn.GetCharacterID()])
		state["rankReset"] = true
		_ = conn.SendCallback("DFUpdate", state)
		for _, f := range board[:min(len(board), domain.BoardSize)] {
			_ = conn.SendCallback("onUpdateCrossDFRank", record(f))
		}
		seen[conn.ID] = true
	}
}

func record(f appachilles.Fighter) map[string]interface{} {
	return map[string]interface{}{"cid": f.CharacterID, "name": f.Name, "level": f.Level, "assasi": f.SpikeWins, "total": f.Total, "serverId": 1}
}

func (h *Handler) HeroBoard(ctx context.Context) map[string]interface{} {
	out := map[string]interface{}{}
	board, err := h.Arena.Board(ctx)
	if err != nil {
		h.Logger.Error("achilles board not read", zap.Error(err))
		return out
	}
	for i, f := range board[:min(len(board), domain.BoardSize)] {
		out[strconv.Itoa(i+1)] = record(f)
	}
	return out
}
