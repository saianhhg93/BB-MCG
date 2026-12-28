// What members see and receive after a step: messages, HUD, stage results, beans and titles.
//
// A member still watching a battle gets everything once that battle has been played to the end.
package sunken

import (
	"context"
	"errors"
	"fmt"

	"mcgame-server/internal/application/dungeonrun"
	appsunken "mcgame-server/internal/application/sunken"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type parcel struct {
	runID  int64
	say    []string
	result map[string]interface{}
	exit   bool
}

func (h *Handler) deliver(charID int64, p parcel) {
	conn := h.conn(charID)
	if conn == nil {
		return
	}
	if conn.IsInBattle() {
		h.mu.Lock()
		old, waiting := h.parcels[charID]
		if waiting && old.runID == p.runID {
			p.say = append(append([]string(nil), old.say...), p.say...)
			p.exit = p.exit || old.exit
			if p.result == nil {
				p.result = old.result
			}
		}
		h.parcels[charID] = p
		h.mu.Unlock()
		return
	}
	h.hand(charID, conn, p)
}

func (h *Handler) hand(charID int64, conn *rtmp.Connection, p parcel) {
	for _, text := range p.say {
		_ = conn.SendCallback("onSystemMidMsg", text)
	}
	if !p.exit {
		if run, _, ok := h.City.RunOf(charID); ok && conn.GetInstanceRunID() == run.ID {
			_ = conn.SendCallback("onSunkenState", h.City.HUD(run))
		}
	}
	if p.result != nil {
		_ = conn.SendCallback("onSunkenResult", p.result)
	}
	if !p.exit {
		return
	}
	if p.result == nil {
		_ = conn.SendCallback("onSunkenState", nil)
	}
	if mapID, _ := conn.GetSceneInfo(); dungeonrun.IsDungeonMap(mapID) {
		h.sendToPort(charID)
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
	if ok && (p.runID == conn.GetInstanceRunID() || p.exit) {
		h.hand(charID, conn, p)
	}
}

func (h *Handler) OnLogin(ctx *rtmp.RPCContext, charID int64) {
	h.mu.Lock()
	delete(h.parcels, charID)
	h.mu.Unlock()
	if run, _, ok := h.City.RunOf(charID); ok && ctx.Connection.GetInstanceRunID() == run.ID {
		_ = ctx.Connection.SendCallback("onSunkenState", h.City.HUD(run))
	}
}

func (h *Handler) settle(ctx context.Context, res appsunken.Result) {
	if res.Why != appsunken.WhyNone {
		h.endRun(ctx, res.Run, res.City, res.Why, res.Say...)
		return
	}
	if res.JustCleared {
		h.record(ctx, res.Run)
	}
	for _, id := range res.Run.ActiveMemberIDs() {
		conn := h.conn(id)
		if conn == nil || conn.GetInstanceRunID() != res.Run.ID {
			continue
		}
		p := parcel{runID: res.Run.ID, say: res.Say}
		if res.JustCleared {
			p.result = h.clearedResult(ctx, res.Run, res.City, id)
		}
		h.deliver(id, p)
	}
}

func (h *Handler) spent(run *dungeonrun.Run, city *appsunken.City) float64 {
	if city.ClearMs > 0 && city.Cleared {
		return float64(city.ClearMs - run.StartedAt.UnixMilli())
	}
	return float64(h.Runs.Now().Sub(run.StartedAt).Milliseconds())
}

func (h *Handler) clearedResult(ctx context.Context, run *dungeonrun.Run, city *appsunken.City, charID int64) map[string]interface{} {
	out := map[string]interface{}{
		"type": "stage", "stage": city.Stage, "beans": city.Beans(city.Stage), "time": h.spent(run, city),
		"lives": city.Lives, "rank": 0, "why": appsunken.WhyNone,
	}
	if city.Finished() {
		out["type"], out["why"] = "clear", appsunken.WhyBoss
		out["rank"] = h.City.RankThisRun(ctx, city, charID)
	}
	return out
}

func (h *Handler) record(ctx context.Context, run *dungeonrun.Run) {
	if !h.City.RecordStage(ctx, run) {
		return
	}
	city := appsunken.CityOf(&run.Progress)
	for _, id := range run.ActiveMemberIDs() {
		h.giveTitle(ctx, id, appsunken.TitleDiver)
		if city.Perfect() {
			h.giveTitle(ctx, id, appsunken.TitleConqueror)
		}
	}
}

func (h *Handler) endRun(ctx context.Context, run *dungeonrun.Run, city *appsunken.City, why int, say ...string) {
	if city != nil && city.Cleared {
		h.record(ctx, run)
		h.payEveryone(ctx, run, city)
	}
	ended, err := h.Runs.EndRun(ctx, run.ID)
	if err != nil || !ended {
		h.Logger.Error("sunken run not ended", zap.Int64("run_id", run.ID), zap.Error(err))
		return
	}
	for _, id := range run.ActiveMemberIDs() {
		p := parcel{runID: run.ID, say: say, exit: true}
		if city != nil && !city.Finished() {
			p.result = map[string]interface{}{
				"type": "fail", "stage": city.Stage, "beans": 0, "time": h.spent(run, city), "lives": max(city.Lives, 0), "rank": 0, "why": why,
			}
		}
		h.deliver(id, p)
	}
}

func (h *Handler) openChest(ctx *rtmp.RPCContext, run *dungeonrun.Run, city *appsunken.City, charID int64) {
	if city.PaidTo(city.Stage, charID) {
		note(ctx, "Bạn đã mở rương của chặng này.")
		return
	}
	h.payBeans(ctx.Context, run.ID, city.Stage, charID)
}

func (h *Handler) payEveryone(ctx context.Context, run *dungeonrun.Run, city *appsunken.City) {
	for _, id := range run.ActiveMemberIDs() {
		h.payBeans(ctx, run.ID, city.Stage, id)
	}
}

func (h *Handler) payBeans(ctx context.Context, runID int64, stage int, charID int64) {
	beans, err := h.City.SetPaid(ctx, runID, stage, charID, true)
	if errors.Is(err, appsunken.ErrGone) {
		return
	}
	total := 0
	if err == nil {
		if total, err = h.addBeans(ctx, charID, beans); err != nil {
			if _, undoErr := h.City.SetPaid(ctx, runID, stage, charID, false); undoErr != nil {
				err = errors.Join(err, undoErr)
			}
		}
	}
	conn := h.conn(charID)
	if err != nil {
		h.Logger.Error("sunken beans not paid", zap.Int64("char_id", charID), zap.Int("stage", stage), zap.Error(err))
		if conn != nil {
			_ = conn.SendCallback("onSystemMidMsg", "Chưa mở được rương, vui lòng thử lại.")
		}
		return
	}
	if conn != nil {
		_ = conn.SendCallback("onUPP", map[string]interface{}{"mcbeans": total})
		_ = conn.SendCallback("onSystemMidMsg", fmt.Sprintf("Bạn nhận được %d Đậu Ma Lực.", beans))
	}
}

func (h *Handler) addBeans(ctx context.Context, charID int64, beans int) (int, error) {
	unlock := h.Items.LockCharacter(charID)
	defer unlock()
	ch, err := h.Chars.GetByID(ctx, charID)
	if err != nil || ch == nil {
		return 0, errors.Join(errors.New("character not loaded"), err)
	}
	ch = ch.Clone()
	if err := ch.AddCurrency(domainchar.CurrencyMCBeans, beans); err != nil {
		return 0, err
	}
	if err := h.Chars.Update(ctx, ch); err != nil {
		return 0, err
	}
	return ch.MCBeans, nil
}
