// Entering and leaving the tower: conditions, ticket and merit taken together and given back together, and the move itself.
package tower

import (
	"context"
	"errors"
	"fmt"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	apptower "mcgame-server/internal/application/tower"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type fee struct {
	merit  int
	ledger *appitem.Ledger
	level  int
}

func (h *Handler) Enter(ctx *rtmp.RPCContext, charID int64, npcID int, challenge bool) {
	if refused := h.refusal(ctx, charID); refused != "" {
		say(ctx, npcID, refused)
		return
	}
	if !h.Runs.TryBeginEntry([]int64{charID}) {
		return
	}
	defer h.Runs.EndEntry([]int64{charID})
	rec, err := h.Tower.Record(ctx.Context, charID)
	if err != nil {
		h.Logger.Error("tower record not read", zap.Int64("char_id", charID), zap.Error(err))
		say(ctx, npcID, noteFailed)
		return
	}
	if rec.Cleared >= apptower.MaxFloor {
		say(ctx, npcID, noteTop)
		return
	}
	paid, refused, err := h.takeFee(ctx.Context, charID)
	if err != nil {
		h.Logger.Error("tower fee not taken", zap.Int64("char_id", charID), zap.Error(err))
		refused = noteFailed
	}
	if refused != "" {
		say(ctx, npcID, refused)
		return
	}
	run, err := h.Tower.Start(ctx.Context, charID, ctx.Connection.GetChannelID(), paid.level, challenge, rec)
	if err != nil {
		h.returnFee(ctx.Context, charID, paid)
		if errors.Is(err, apptower.ErrTop) {
			say(ctx, npcID, "Số tầng còn lại không đủ cho dạng thử thách. Hãy chọn dạng thường.")
			return
		}
		h.Logger.Error("tower visit not opened", zap.Int64("char_id", charID), zap.Error(err))
		say(ctx, npcID, "Không thể vào tháp, vé và chiến tích đã được hoàn lại.")
		return
	}
	h.tellFee(ctx.Context, charID, paid)
	x, y := h.Places.GetSafePoint(apptower.MapID)
	ctx.Connection.SetInstanceRunID(run.ID)
	if !h.Scenes.TransportPlayer(charID, apptower.MapID, x, y) {
		ctx.Connection.SetInstanceRunID(0)
		if _, err := h.Runs.EndRun(ctx.Context, run.ID); err != nil {
			h.Logger.Error("tower visit not closed", zap.Int64("run_id", run.ID), zap.Error(err))
		}
		h.returnFee(ctx.Context, charID, paid)
		return
	}
	c := apptower.ClimbOf(&run.Progress)
	_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Đã vào %s tầng %d. Thời gian: %d phút.", apptower.Name, c.Floor, apptower.RunMinutes))
}

func (h *Handler) refusal(ctx *rtmp.RPCContext, charID int64) string {
	if ctx.Connection.IsInBattle() || h.Battles.IsCharacterInBattle(charID) {
		return noteBusy
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	if _, busy := h.Runs.ActiveRunForChar(charID); busy || dungeonrun.IsDungeonMap(mapID) {
		return "Bạn đang ở trong một phiên phó bản khác."
	}
	if h.Groups == nil {
		return ""
	}
	group, err := h.Groups.GetGroupByMember(ctx.Context, charID)
	if err != nil {
		return "Không thể kiểm tra trạng thái nhóm."
	}
	if group != nil && len(group.Members) > 1 {
		return "Ảo Ma Tháp chỉ đi một mình, hãy rời nhóm trước."
	}
	return ""
}

func (h *Handler) takeFee(ctx context.Context, charID int64) (fee, string, error) {
	defer h.Items.LockCharacter(charID)()
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return fee{}, "", errors.Join(errors.New("character not loaded"), err)
	}
	char = char.Clone()
	if char.Level < apptower.MinLevel {
		return fee{}, fmt.Sprintf("Cần đạt cấp %d trở lên để vào %s.", apptower.MinLevel, apptower.Name), nil
	}
	merit := char.Level * apptower.MeritPerLevel
	if err := char.DeductCurrency(domainchar.CurrencyExpBattle, merit); err != nil {
		return fee{}, fmt.Sprintf("Cần %d Chiến tích để vào %s.", merit, apptower.Name), nil
	}
	items, err := h.Items.GetInventory(ctx, charID)
	if err != nil {
		return fee{}, "", err
	}
	var ticket *domainitem.Item
	for _, it := range items {
		if it != nil && it.TemplateID == apptower.TicketID && it.StackCount > 0 && it.SlotType == domainitem.SlotTypeBag && !h.expired(it) {
			ticket = it
			break
		}
	}
	if ticket == nil {
		return fee{}, fmt.Sprintf("Bạn cần có [%s] còn hạn để vào %s (nhận nhiệm vụ tại Sứ Giả Mở Phụ Bản).", apptower.TicketName, apptower.Name), nil
	}
	ledger := h.Items.OpenLedger(charID)
	if err := ledger.Take(ctx, ticket.ID, 1); err != nil {
		return fee{}, "", err
	}
	if err := h.Chars.Update(ctx, char); err != nil {
		return fee{}, "", errors.Join(err, ledger.Undo(ctx))
	}
	return fee{merit: merit, ledger: ledger, level: char.Level}, "", nil
}

func (h *Handler) expired(it *domainitem.Item) bool {
	var tpl *models.ItemTemplateTemplate
	if h.Data != nil {
		tpl = h.Data.GetItem(it.TemplateID)
	}
	ms := appitem.ResolveItemExpiryMs(it, tpl)
	return ms > 0 && ms <= h.Runs.Now().UnixMilli()
}

func (h *Handler) returnFee(ctx context.Context, charID int64, paid fee) {
	unlock := h.Items.LockCharacter(charID)
	err := paid.ledger.Undo(ctx)
	char, loadErr := h.Chars.GetByID(ctx, charID)
	if loadErr == nil && char != nil {
		char = char.Clone()
		loadErr = errors.Join(char.AddCurrency(domainchar.CurrencyExpBattle, paid.merit), h.Chars.Update(ctx, char))
	}
	unlock()
	if err = errors.Join(err, loadErr); err != nil {
		h.Logger.Error("tower fee not returned", zap.Int64("char_id", charID), zap.Int("merit", paid.merit), zap.Error(err))
	}
	h.tellFee(ctx, charID, paid)
}

func (h *Handler) tellFee(ctx context.Context, charID int64, paid fee) {
	conn := h.conn(charID)
	if conn == nil {
		return
	}
	rtmputils.SendLedgerBagUpdates(ctx, conn, h.Items, charID, paid.ledger.Drain())
	if char, err := h.Chars.GetByID(ctx, charID); err == nil && char != nil {
		_ = conn.SendCallback("onUPP", map[string]interface{}{"expBattle": char.ExpBattle})
	}
}

func (h *Handler) leave(ctx *rtmp.RPCContext, charID int64, npcID int, sure bool) {
	run, c, refused := h.climb(ctx, charID)
	if refused == noteBusy {
		say(ctx, npcID, refused)
		return
	}
	if refused == "" {
		if c.Challenging() && !sure {
			h.list(ctx, npcID, h.name(npcID), fmt.Sprintf("Thử thách mới xong %d/%d tầng. Rời tháp bây giờ sẽ không nhận được EXP tầng. Vẫn rời chứ?", c.Wins, c.Goal),
				option("Vẫn rời tháp", "exit_yes", npcID), option("Ở lại", "cancel", npcID))
			return
		}
		if err := h.Tower.SaveFloor(ctx.Context, run); err != nil {
			h.Logger.Error("tower floor not saved", zap.Int64("char_id", charID), zap.Error(err))
			say(ctx, npcID, noteFailed)
			return
		}
		h.pay(ctx.Context, run.ID, charID)
		if _, err := h.Runs.MarkLeft(ctx.Context, run.ID, charID); err != nil {
			h.Logger.Error("tower visit not closed", zap.Int64("run_id", run.ID), zap.Error(err))
			say(ctx, npcID, noteFailed)
			return
		}
	}
	if mapID, _ := ctx.Connection.GetSceneInfo(); mapID != apptower.MapID {
		return
	}
	ctx.Connection.SetInstanceRunID(0)
	x, y := h.Places.GetSafePoint(apptower.ExitMapID)
	h.Scenes.TransportPlayer(charID, apptower.ExitMapID, x, y)
}
