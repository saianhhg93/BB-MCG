// Who may stand on the field. Players come in through the envoy only; the sweep sends everybody else home, revives the fallen for free, and
// gives the disconnected three minutes to return to the right channel. The gate keeps the sweep, entries and new fights apart.
package treasurehunt

import (
	"context"
	"fmt"
	"time"

	apphunt "mcgame-server/internal/application/treasurehunt"
	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/treasurehunt"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const lastChannel = 50

type day struct {
	hunt      domain.Hunt
	now       time.Time
	entries   map[int64]apphunt.Entry
	standings map[int]apphunt.Standing
}

func (h *Handler) today(ctx context.Context) (day, error) {
	d := day{hunt: h.Hunt.Hunt(), now: h.Hunt.Now()}
	var err error
	if d.entries, err = h.Hunt.Entries(ctx, d.hunt); err == nil {
		d.standings, err = h.Hunt.Standings(ctx, d.hunt)
	}
	if err != nil {
		h.Logger.Error("treasure hunt not read", zap.Error(err))
	}
	return d, err
}

func (d day) allowed(charID int64) bool {
	e, entered := d.entries[charID]
	st := d.standings[e.Bracket]
	return entered && e.In && d.hunt.Open(d.now) && (st.State == apphunt.BracketOpen || st.State == apphunt.BracketWon && st.Winner == e.Side)
}

func (h *Handler) gateCheck(ctx *rtmp.RPCContext, charID int64) (int, string) {
	conn := ctx.Connection
	if mapID, _ := conn.GetSceneInfo(); mapID != domain.HomeMapID {
		return 0, "Hãy đến gặp Sứ Giả Đoạt Bảo Kỳ Binh ở Đông Huyền Thành."
	}
	if h.fighting(charID, conn) {
		return 0, noteBusy
	}
	hunt := h.Hunt.Hunt()
	if !hunt.Entering(h.Hunt.Now()) {
		return 0, activitytime.Text(activitytime.TreasureHunt, "Chỉ có thể vào Đấu Trường Đoạt Bảo từ 19:00 đến 19:15 thứ bảy.")
	}
	char, err := h.Chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return 0, noteFailed
	}
	entries, err := h.Hunt.Entries(ctx.Context, hunt)
	if err != nil {
		h.Logger.Error("treasure hunt entries not read", zap.Error(err))
		return 0, noteFailed
	}
	bracket := domain.BracketOf(char.Level)
	if e, entered := entries[charID]; entered {
		bracket = e.Bracket
	}
	if bracket < 0 {
		return 0, "Cần đạt cấp 40 trở lên mới có thể tham gia Đoạt Bảo Kỳ Binh."
	}
	line, ok := h.line(bracket)
	if !ok {
		return 0, noteFailed
	}
	if conn.GetChannelID() != line.ID {
		return 0, fmt.Sprintf("Nhóm %s thi đấu ở kênh %s, hãy chuyển sang kênh đó.", levels(bracket), line.Name)
	}
	return bracket, ""
}

func (h *Handler) offer(ctx *rtmp.RPCContext, charID int64) string {
	bracket, refusal := h.gateCheck(ctx, charID)
	if refusal != "" {
		return refusal
	}
	h.menu(ctx, domain.EnvoyNPC, fmt.Sprintf("Phí vào nhóm %s là %d Bạc, chỉ thu một lần trong ngày. Hệ thống sẽ tự chia đội. Ngươi vào chứ?", levels(bracket), domain.Brackets[bracket].Fee),
		"Vào đấu trường", enterYes, "Để sau", closeFunc)
	return ""
}

func (h *Handler) enter(ctx *rtmp.RPCContext, charID int64) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	bracket, refusal := h.gateCheck(ctx, charID)
	if refusal != "" {
		return refusal
	}
	in, err := h.Hunt.Enter(ctx.Context, charID, bracket)
	if err != nil {
		return reason(err)
	}
	conn := ctx.Connection
	if in.Char != nil {
		_ = conn.SendCallback("onAddMoney", float64(charID), "money", float64(-in.Fee), float64(in.Char.Money))
	}
	delete(h.away, charID)
	at := apphunt.Bases[in.Side]
	if !h.Scenes.TransportPlayer(charID, domain.MapID, at[0], at[1]) {
		h.Hunt.Leave(ctx.Context, charID)
		return noteFailed
	}
	note(conn, fmt.Sprintf(activitytime.Text(activitytime.TreasureHunt, "Bạn thuộc %s, nhóm %s. Hãy lập nhóm với đồng đội cùng màu, 19:15 Thủ Hộ Thú sẽ xuất hiện."), sideNames[in.Side], levels(in.Bracket)))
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
	h.Hunt.Leave(ctx.Context, charID)
	h.sendHome(charID)
	return ""
}

func (h *Handler) heal(ctx *rtmp.RPCContext, charID int64) string {
	if !onField(ctx.Connection) || h.fighting(charID, ctx.Connection) {
		return noteBusy
	}
	if err := h.Healer.HealFree(ctx.Context, ctx.Connection, domain.EnvoyNPC); err != nil {
		h.Logger.Error("treasure hunt player not healed", zap.Int64("char_id", charID), zap.Error(err))
		return noteFailed
	}
	return "Đã trị thương xong!"
}

func (h *Handler) revive(ctx context.Context, charID int64, conn *rtmp.Connection) {
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil || char.CurrentHP > 0 {
		return
	}
	if err := h.Healer.HealFree(ctx, conn, domain.EnvoyNPC); err != nil {
		h.Logger.Error("treasure hunt fallen not healed", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (h *Handler) present() []*rtmp.Connection {
	var out []*rtmp.Connection
	for channel := 0; channel <= lastChannel; channel++ {
		out = append(out, h.Server.GetSceneManager().GetSceneConnections(channel, domain.MapID, 0)...)
	}
	return out
}

func (h *Handler) sweep(ctx context.Context, d day, present []*rtmp.Connection) {
	for _, conn := range present {
		charID := conn.GetCharacterID()
		if charID <= 0 || h.fighting(charID, conn) {
			continue
		}
		h.AfterBattle(ctx, charID)
		h.revive(ctx, charID, conn)
		if !d.allowed(charID) {
			note(conn, farewell(d, charID))
			h.sendHome(charID)
		}
	}
	for charID, e := range d.entries {
		if d.allowed(charID) {
			h.track(ctx, d, charID, e.Bracket)
		}
	}
}

func farewell(d day, charID int64) string {
	e, entered := d.entries[charID]
	switch st := d.standings[e.Bracket]; {
	case !d.hunt.Open(d.now):
		return "Đấu Trường Đoạt Bảo đã đóng cửa, bạn được đưa về Đông Huyền Thành."
	case !entered || !e.In:
		return "Bạn không có tư cách ở lại đấu trường và được đưa về Đông Huyền Thành."
	case st.State == apphunt.BracketCancelled:
		return "Nhóm cấp của bạn không đủ hai đội, trận đấu bị hủy. Phí tham gia được hoàn qua thư."
	}
	return "Đội của bạn đã thua, bạn được đưa về Đông Huyền Thành."
}

func (h *Handler) track(ctx context.Context, d day, charID int64, bracket int) {
	line, _ := h.line(bracket)
	conn, mapID := h.conn(charID), 0
	if conn != nil {
		mapID, _ = conn.GetSceneInfo()
	}
	since, gone := h.away[charID]
	switch {
	case mapID == domain.MapID && conn.GetChannelID() == line.ID:
		if gone {
			delete(h.away, charID)
			h.showAll(conn)
		}
	case mapID > 0 && mapID != domain.MapID:
		delete(h.away, charID)
		h.Hunt.Leave(ctx, charID)
	case !gone:
		h.away[charID] = d.now
		if mapID == domain.MapID {
			note(conn, "Hãy chuyển về kênh "+line.Name+" trong 3 phút để tiếp tục Đoạt Bảo Kỳ Binh.")
		}
	case d.now.Sub(since) >= domain.AwayGrace:
		delete(h.away, charID)
		h.Hunt.Leave(ctx, charID)
	}
}
