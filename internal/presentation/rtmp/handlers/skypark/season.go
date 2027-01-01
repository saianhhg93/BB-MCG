// Messages kept until a battle has been watched to the end, and the end of a season: runs close and unspent tickets are taken back.
// A player who logs in hears about lost tickets a little later, because the client drops messages until its screen is built.
package skypark

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	app "mcgame-server/internal/application/skypark"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/skypark"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const (
	tickInterval = 5 * time.Second
	loginWait    = 12 * time.Second
)

type parcel struct {
	runID int64
	say   []string
}

func (h *Handler) deliver(charID int64, p parcel) {
	conn := h.conn(charID)
	if conn == nil {
		return
	}
	if conn.IsInBattle() {
		h.mu.Lock()
		if old, waiting := h.parcels[charID]; waiting && old.runID == p.runID {
			p.say = append(append([]string(nil), old.say...), p.say...)
		}
		h.parcels[charID] = p
		h.mu.Unlock()
		return
	}
	for _, text := range p.say {
		say(conn, text)
	}
}

func (h *Handler) AfterBattle(_ context.Context, charID int64) {
	conn := h.conn(charID)
	if conn == nil || conn.IsInBattle() {
		return
	}
	h.mu.Lock()
	p, ok := h.parcels[charID]
	delete(h.parcels, charID)
	h.mu.Unlock()
	if ok && p.runID == conn.GetInstanceRunID() {
		h.deliver(charID, p)
	}
}

func (h *Handler) OnLogin(ctx *rtmp.RPCContext, charID int64) {
	h.mu.Lock()
	delete(h.parcels, charID)
	h.mu.Unlock()
	if domain.BetweenSeasons(h.Runs.Now()) {
		h.takeBack(ctx.Context, charID, loginWait)
	}
}

func (h *Handler) takeBack(ctx context.Context, charID int64, wait time.Duration) {
	unlock := h.Items.LockCharacter(charID)
	defer unlock()
	ch, err := h.Chars.GetByID(ctx, charID)
	if err != nil || ch == nil || ch.SkyParkTickets <= 0 {
		return
	}
	ch = ch.Clone()
	lost := ch.SkyParkTickets
	if err = ch.DeductCurrency(domainchar.CurrencySkyPark, lost); err == nil {
		err = h.Chars.Update(ctx, ch)
	}
	if err != nil {
		h.Logger.Error("sky park tickets not taken back", zap.Int64("char_id", charID), zap.Error(err))
		return
	}
	h.Logger.Info("sky park tickets taken back", zap.Int64("char_id", charID), zap.Int("tickets", lost))
	if conn := h.conn(charID); conn != nil {
		_ = conn.SendCallback("onUPP", map[string]interface{}{"tkyyhpointV2": 0})
	}
	text := fmt.Sprintf("Lễ hội Công Viên Trên Không đã kết thúc, %d Vé Hội Vui Chơi còn lại đã hết hạn.", lost)
	if wait <= 0 {
		say(h.conn(charID), text)
		return
	}
	time.AfterFunc(wait, func() { say(h.conn(charID), text) })
}

func (h *Handler) Run(ctx context.Context) {
	guard.Every(ctx, h.Logger, "sky park event", tickInterval, func() { h.Tick(ctx) })
}

func (h *Handler) Tick(ctx context.Context) {
	now := h.Runs.Now()
	if domain.IsOpen(now) {
		h.cleared = time.Time{}
		return
	}
	for _, run := range h.Runs.ListCachedActiveRuns() {
		if run.Dungeon == app.DungeonKey {
			h.closeRun(ctx, run)
		}
	}
	if !domain.BetweenSeasons(now) || !h.cleared.IsZero() || h.Server == nil {
		return
	}
	h.cleared = now
	for _, raw := range h.Server.GetOnlineCharacterIDs() {
		if charID, err := strconv.ParseInt(raw, 10, 64); err == nil {
			h.takeBack(ctx, charID, 0)
		}
	}
}

func (h *Handler) closeRun(ctx context.Context, run *dungeonrun.Run) {
	park := app.ParkOf(&run.Progress)
	if park == nil || h.crewOf(run, park).fighting || !h.hold(run.ID) {
		return
	}
	defer h.release(run.ID)
	members := run.ActiveMemberIDs()
	for _, id := range members {
		h.pay(ctx, run.ID, id)
	}
	if ended, err := h.Runs.EndRun(ctx, run.ID); err != nil || !ended {
		h.Logger.Error("sky park run not closed", zap.Int64("run_id", run.ID), zap.Error(err))
		return
	}
	for _, id := range members {
		if conn := h.conn(id); conn != nil && conn.GetInstanceRunID() == run.ID {
			h.sendToTown(id)
			say(conn, "Lễ hội Công Viên Trên Không đã đóng cửa, hẹn gặp lại!")
		}
	}
}
