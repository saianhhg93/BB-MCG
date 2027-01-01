// Chests, moving on and leaving. Tickets are added first to the saved week, then to the character, and every step is undone when a
// later one fails, so a chest is never paid twice and never lost to an error.
package skypark

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"mcgame-server/internal/application/dungeonrun"
	app "mcgame-server/internal/application/skypark"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/skypark"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) openChest(ctx *rtmp.RPCContext, run *dungeonrun.Run, park *app.Park, slot int, charID int64) {
	if slot < 0 || slot >= len(park.Owners) {
		return
	}
	owner := park.Owners[slot]
	_, leader := h.group(ctx.Context, charID)
	mates := h.grouped(ctx.Context, charID, run.ActiveMemberIDs())
	if owner.ID != charID && !(leader == charID && slices.Contains(mates, owner.ID)) {
		say(ctx.Connection, fmt.Sprintf("Đây là rương của %s.", owner.Name))
		return
	}
	targets := []int64{owner.ID}
	if owner.ID == charID && leader == charID {
		targets = mates
	}
	for _, id := range targets {
		h.pay(ctx.Context, run.ID, id)
	}
}

func (h *Handler) pay(ctx context.Context, runID, charID int64) {
	week, stage, err := h.Park.SetTaken(ctx, runID, charID, true)
	if errors.Is(err, app.ErrGone) {
		return
	}
	conn := h.conn(charID)
	if err != nil {
		h.failed(conn, runID, err)
		return
	}
	amount := domain.DefaultTickets[stage-1]
	if setting, open := domain.Open(h.Runs.Now()); open {
		amount = setting.Tickets[stage-1]
	}
	fresh, err := h.Park.SetChest(ctx, week, charID, stage, true)
	if err == nil && !fresh {
		say(conn, "Tuần này bạn đã nhận rương của màn này.")
		return
	}
	total := 0
	if err == nil {
		if total, err = h.addTickets(ctx, charID, amount); err != nil {
			_, undoErr := h.Park.SetChest(ctx, week, charID, stage, false)
			err = errors.Join(err, undoErr)
		}
	}
	if err != nil {
		_, _, undoErr := h.Park.SetTaken(ctx, runID, charID, false)
		h.Logger.Error("sky park chest not paid", zap.Int64("char_id", charID), zap.Int("stage", stage), zap.Error(errors.Join(err, undoErr)))
		say(conn, "Chưa mở được rương, vui lòng thử lại.")
		return
	}
	if conn != nil {
		_ = conn.SendCallback("onUPP", map[string]interface{}{"tkyyhpointV2": total})
		say(conn, fmt.Sprintf("Bạn nhận được %d Vé Hội Vui Chơi.", amount))
	}
}

func (h *Handler) addTickets(ctx context.Context, charID int64, amount int) (int, error) {
	unlock := h.Items.LockCharacter(charID)
	defer unlock()
	ch, err := h.Chars.GetByID(ctx, charID)
	if err != nil || ch == nil {
		return 0, errors.Join(errors.New("character not loaded"), err)
	}
	ch = ch.Clone()
	if err := ch.AddCurrency(domainchar.CurrencySkyPark, amount); err != nil {
		return 0, err
	}
	if err := h.Chars.Update(ctx, ch); err != nil {
		return 0, err
	}
	return ch.SkyParkTickets, nil
}

func (h *Handler) confirm(conn *rtmp.Connection, park *app.Park, unclaimed int, label, script string) {
	h.list(conn, park.Host(), fmt.Sprintf("Còn %d rương chưa mở. Rời màn bây giờ thì sẽ mất rương, vẫn muốn đi chứ?", unclaimed),
		choice{label, script}, choice{"Ở lại mở rương", "stay"})
}

func (h *Handler) next(ctx *rtmp.RPCContext, run *dungeonrun.Run, park *app.Park, team crew, sure bool) {
	if !park.Cleared || park.Stage >= app.StageCount {
		say(ctx.Connection, noteGone)
		return
	}
	if left := park.Unclaimed(run.ActiveMemberIDs()...); left > 0 && !sure {
		h.confirm(ctx.Connection, park, left, "Bỏ rương, sang màn tiếp", "next_yes")
		return
	}
	res, err := h.Park.Next(ctx.Context, run.ID, park.Stage)
	if h.failed(ctx.Connection, run.ID, err) {
		return
	}
	for _, id := range team.present {
		h.bringIn(res.Run, id)
	}
}

func (h *Handler) exit(ctx *rtmp.RPCContext, run *dungeonrun.Run, park *app.Park, team crew, charID int64, sure bool) {
	going := []int64{charID}
	if run.LeaderID == charID {
		if team.fighting {
			say(ctx.Connection, noteBusy)
			return
		}
		going = run.ActiveMemberIDs()
	}
	if left := park.Unclaimed(going...); left > 0 && !sure {
		h.confirm(ctx.Connection, park, left, "Bỏ rương, rời công viên", "exit_yes")
		return
	}
	if run.LeaderID != charID {
		if _, err := h.Runs.MarkLeft(ctx.Context, run.ID, charID); h.failed(ctx.Connection, run.ID, err) {
			return
		}
		h.sendToTown(charID)
		return
	}
	if _, err := h.Runs.EndRun(ctx.Context, run.ID); h.failed(ctx.Connection, run.ID, err) {
		return
	}
	for _, id := range going {
		if conn := h.conn(id); conn != nil && conn.GetInstanceRunID() == run.ID {
			h.sendToTown(id)
		}
	}
}
