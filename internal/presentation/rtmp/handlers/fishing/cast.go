// One cast: the client plays the gathering bar, the catch is drawn on the server when the time is up. Moving or a new cast
// cancels it, and so does leaving the contest map.
package fishing

import (
	"context"
	"fmt"
	"time"

	appfishing "mcgame-server/internal/application/fishing"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const (
	stateIdle    = 1
	stateFishing = 26
	catchTimeout = 10 * time.Second
)

func setState(conn *rtmp.Connection, state int) {
	_ = conn.SendCallback("onSetCharState", map[string]interface{}{"cid": conn.GetCharacterID(), "state": state})
}

func (h *Handler) startCast(ctx *rtmp.RPCContext, charID int64, npcID int) {
	conn := ctx.Connection
	if conn.IsInBattle() {
		note(conn, noteBusy)
		return
	}
	cast, err := h.Contest.PlanCast(ctx.Context, charID, npcID)
	if err != nil {
		note(conn, reason(err))
		return
	}
	h.Cancel(conn)
	stop := make(chan struct{})
	h.mu.Lock()
	h.casts[conn.ID] = stop
	h.mu.Unlock()
	setState(conn, stateFishing)
	_ = conn.SendCallback("onGathering", map[string]interface{}{"hint": " Đang câu cá", "delay": int(cast.Time / time.Millisecond), "prop": map[string]interface{}{}})
	guard.Go(h.Logger, "fishing cast", func() { h.wait(conn, charID, cast, stop) })
}

func (h *Handler) wait(conn *rtmp.Connection, charID int64, cast appfishing.Cast, stop chan struct{}) {
	timer := time.NewTimer(cast.Time)
	defer timer.Stop()
	select {
	case <-stop:
		return
	case <-timer.C:
	}
	if h.take(conn.ID, stop) {
		h.finish(conn, charID, cast)
	}
}

func (h *Handler) take(connID uint32, stop chan struct{}) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.casts[connID] != stop {
		return false
	}
	delete(h.casts, connID)
	return true
}

func (h *Handler) Cancel(conn *rtmp.Connection) bool {
	if conn == nil {
		return false
	}
	h.mu.Lock()
	stop := h.casts[conn.ID]
	delete(h.casts, conn.ID)
	h.mu.Unlock()
	if stop == nil {
		return false
	}
	close(stop)
	h.rest(conn)
	return true
}

func (h *Handler) rest(conn *rtmp.Connection) {
	_ = conn.SendCallback("quitGathering", nil)
	setState(conn, stateIdle)
}

func (h *Handler) finish(conn *rtmp.Connection, charID int64, cast appfishing.Cast) {
	h.rest(conn)
	if h.conn(charID) != conn || conn.IsInBattle() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), catchTimeout)
	defer cancel()
	out, err := h.Contest.FinishCast(ctx, charID, cast)
	h.push(conn, out)
	switch {
	case err != nil:
		note(conn, reason(err))
	case out.TemplateID == 0:
		note(conn, "Cá đã vuột mất, hãy thử lại!")
	default:
		note(conn, fmt.Sprintf("Câu được %s!", h.itemName(out.TemplateID)))
	}
	if cast.Golden {
		h.refreshSpawns()
	}
}

func (h *Handler) itemName(id int) string {
	if tpl := h.Data.GetItem(id); tpl != nil && tpl.Name != "" {
		return tpl.Name
	}
	return fmt.Sprintf("vật phẩm %d", id)
}

func (h *Handler) openChest(ctx *rtmp.RPCContext, charID int64, chestID int) {
	out, err := h.Contest.OpenChest(ctx.Context, charID, chestID)
	h.push(ctx.Connection, out)
	if err != nil {
		note(ctx.Connection, reason(err))
	} else {
		note(ctx.Connection, fmt.Sprintf("Mở Bảo Rương Thần Kỳ tốn %d điểm, nhận được %s!", -out.Points, h.itemName(out.TemplateID)))
		h.Logger.Info("fishing chest opened", zap.Int64("char_id", charID), zap.Int("chest", chestID))
	}
	h.refreshSpawns()
}
