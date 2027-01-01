// Atomic reward debt settlement for Sào Huyệt Cương Thi: owed rewards stay in Progress.Ext until paid once.
package zombielair

import (
	"context"
	"errors"
	"fmt"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	appzombielair "mcgame-server/internal/application/zombielair"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) setNotice(charID int64, text string) {
	h.mu.Lock()
	h.notices[charID] = text
	h.mu.Unlock()
}

func (h *Handler) takeNotice(charID int64) string {
	h.mu.Lock()
	text := h.notices[charID]
	delete(h.notices, charID)
	h.mu.Unlock()
	return text
}

func (h *Handler) clearNotice(charID int64) {
	h.mu.Lock()
	delete(h.notices, charID)
	h.mu.Unlock()
}

func (h *Handler) OnStageBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	if len(ev.PlayerIDs) == 0 {
		return
	}
	charID := ev.PlayerIDs[0]
	_, applied, err := h.Lair.BattleEnded(ctx, ev)
	if err != nil {
		if !errors.Is(err, dungeonrun.ErrRunNotFound) {
			h.Logger.Error("zombie lair battle result not saved", zap.Int64("run_id", ev.InstanceRunID), zap.Error(err))
		}
		return
	}
	if !ev.Won && !applied {
		h.setNotice(charID, "Bạn đã thua trận, cương thi vẫn còn ở đó.")
	}
}

func (h *Handler) AfterBattle(ctx context.Context, charID int64) {
	conn := h.conn(charID)
	if conn == nil || conn.IsInBattle() {
		return
	}
	if notice := h.takeNotice(charID); notice != "" {
		midMsg(conn, notice)
	}
	if run, _, ok := h.Lair.RunOf(charID); ok {
		h.flushOwed(ctx, run.ID, charID, true, nil)
	}
}

func (h *Handler) OnPreLogin(ctx *rtmp.RPCContext, char *domainchar.Character) {
	if ctx == nil || char == nil {
		return
	}
	run, _, ok := h.Lair.RunOf(char.ID)
	if !ok {
		return
	}
	h.flushOwed(ctx.Context, run.ID, char.ID, false, char)
}

func (h *Handler) OnLogin(charID int64) {
	h.clearNotice(charID)
	if run, _, ok := h.Lair.RunOf(charID); ok {
		h.flushOwed(context.Background(), run.ID, charID, true, nil)
	}
}

func (h *Handler) OnPreLoginClose(ctx context.Context, run *dungeonrun.Run, charID int64) {
	if run == nil || run.Dungeon != appzombielair.DungeonKey {
		return
	}
	h.handOffUnpaid(ctx, run.ID, charID)
}

func (h *Handler) OnLeave(run *dungeonrun.Run, charID int64) {
	if run == nil || run.Dungeon != appzombielair.DungeonKey {
		return
	}
	ctx := context.Background()
	h.clearNotice(charID)
	h.flushOwed(ctx, run.ID, charID, true, nil)
	h.handOffUnpaid(ctx, run.ID, charID)
}

func (h *Handler) handOffUnpaid(ctx context.Context, runID, charID int64) {
	unlock := h.lockPay(charID)
	defer unlock()
	run, ok := h.Runs.GetRun(runID)
	if !ok {
		return
	}
	l := appzombielair.LairOf(&run.Progress)
	if l == nil || len(l.Pending) == 0 {
		return
	}
	var merged dungeonrun.PendingReward
	var ids []int
	for _, out := range l.Pending {
		if out.Kind == appzombielair.OutcomeWrong {
			continue
		}
		merged.Exp += out.Exp
		merged.MoneyBind += out.MoneyBind
		if out.Coins > 0 {
			merged.Items = append(merged.Items, dungeonrun.RewardItem{TemplateID: appzombielair.CoinItemID, Qty: out.Coins, IsBound: true})
		}
		if out.ItemID > 0 && out.ItemQty > 0 {
			merged.Items = append(merged.Items, dungeonrun.RewardItem{TemplateID: out.ItemID, Qty: out.ItemQty, IsBound: true})
		}
		ids = append(ids, out.ID)
	}
	if len(ids) == 0 {
		return
	}
	ok, err := h.Runs.SetPendingReward(ctx, runID, charID, merged)
	if err != nil || !ok {
		h.Logger.Error("zombie lair handOffUnpaid failed", zap.Int64("run_id", runID), zap.Bool("ok", ok), zap.Error(err))
		return
	}
	for _, id := range ids {
		_, _ = h.Lair.ClearPending(ctx, runID, id)
	}
}

func (h *Handler) flushOwed(ctx context.Context, runID, charID int64, sendCallbacks bool, charOut *domainchar.Character) (bool, bool) {
	unlockPay := h.lockPay(charID)
	defer unlockPay()

	run, ok := h.Runs.GetRun(runID)
	if !ok {
		return true, false
	}
	l := appzombielair.LairOf(&run.Progress)
	if l == nil || len(l.Pending) == 0 {
		return true, false
	}
	conn := h.conn(charID)
	allPaid := true
	bagFull := false
	for _, out := range l.Pending {
		if out.Kind == appzombielair.OutcomeWrong {
			if !h.settleWrong(ctx, runID, charID, conn, out, sendCallbacks) {
				allPaid = false
			}
			continue
		}
		paid, full := h.settleGain(ctx, runID, charID, conn, out, sendCallbacks, charOut)
		if !paid {
			allPaid = false
		}
		if full {
			bagFull = true
		}
	}
	return allPaid, bagFull
}

func (h *Handler) settleWrong(ctx context.Context, runID, charID int64, conn *rtmp.Connection, out appzombielair.PendingOutcome, sendCallbacks bool) bool {
	ledger, err := h.Lair.TakeCoins(ctx, charID, out.CoinPenalty)
	if errors.Is(err, appzombielair.ErrNoCoins) {
		if _, cErr := h.Lair.ClearPending(ctx, runID, out.ID); cErr != nil {
			h.Logger.Error("zombie lair clear wrong outcome failed", zap.Int64("run_id", runID), zap.Error(cErr))
			return false
		}
		if sendCallbacks {
			midMsg(conn, "Bạn đánh sai cương thi! Hiện bạn không còn Cổ Đồng để trừ.")
		}
		return true
	}
	if err != nil {
		h.Logger.Error("zombie lair coin penalty failed", zap.Int64("run_id", runID), zap.Error(err))
		return false
	}
	if _, cErr := h.Lair.ClearPending(ctx, runID, out.ID); cErr != nil {
		h.Lair.UndoLedger(ctx, charID, ledger)
		h.Logger.Error("zombie lair clear wrong outcome after take failed", zap.Int64("run_id", runID), zap.Error(cErr))
		return false
	}
	if sendCallbacks && conn != nil {
		rtmputils.SendLedger(conn, ledger, h.Items.BuildClientItemDTO)
		midMsg(conn, fmt.Sprintf("Bạn đánh sai cương thi! Bị trừ %d Cổ Đồng.", out.CoinPenalty))
	}
	return true
}

func (h *Handler) settleGain(ctx context.Context, runID, charID int64, conn *rtmp.Connection, out appzombielair.PendingOutcome, sendCallbacks bool, charOut *domainchar.Character) (bool, bool) {
	unlockChar := h.Items.LockCharacter(charID)
	defer unlockChar()

	grants := make([]appitem.BagGrant, 0, 2)
	if out.Coins > 0 {
		grants = append(grants, appitem.BagGrant{TemplateID: appzombielair.CoinItemID, ItemType: domainitem.ItemTypeConsumable, Count: out.Coins, IsBound: true})
	}
	if out.ItemID > 0 && out.ItemQty > 0 {
		grants = append(grants, appitem.BagGrant{TemplateID: out.ItemID, ItemType: domainitem.ItemTypeConsumable, Count: out.ItemQty, IsBound: true})
	}
	ledger := h.Items.OpenLedger(charID)
	if len(grants) > 0 {
		if err := ledger.Room(ctx, grants...); err != nil {
			if sendCallbacks {
				midMsg(conn, "Túi đồ đầy, phần thưởng đang được giữ lại. Hãy dọn túi để nhận.")
			}
			return false, true
		}
		for _, g := range grants {
			if _, err := ledger.Give(ctx, g); err != nil {
				_ = ledger.Undo(ctx)
				h.Logger.Error("zombie lair grant failed", zap.Int64("char_id", charID), zap.Int("tid", g.TemplateID), zap.Error(err))
				return false, false
			}
		}
	}
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		_ = ledger.Undo(ctx)
		return false, false
	}
	prev := char.Clone()
	next := char.Clone()
	next.MoneyBind += out.MoneyBind
	leveled := false
	if out.Exp > 0 {
		leveled = next.GainExperience(out.Exp)
	}
	if err := h.Chars.Update(ctx, next); err != nil {
		_ = ledger.Undo(ctx)
		h.Logger.Error("zombie lair char update failed", zap.Int64("char_id", charID), zap.Error(err))
		return false, false
	}
	if _, err := h.Lair.ClearPending(ctx, runID, out.ID); err != nil {
		_ = ledger.Undo(ctx)
		if rErr := h.Chars.Update(ctx, prev); rErr != nil {
			h.Logger.Error("zombie lair char rollback failed", zap.Int64("char_id", charID), zap.Error(rErr))
		}
		return false, false
	}
	if charOut != nil {
		*charOut = *next
	}
	if sendCallbacks && conn != nil {
		rtmputils.SendLedger(conn, ledger, h.Items.BuildClientItemDTO)
		if out.MoneyBind > 0 {
			_ = conn.SendCallback("onAddMoney", float64(charID), "moneyBind", float64(out.MoneyBind), float64(next.MoneyBind))
		}
		if out.Exp > 0 || leveled {
			rtmputils.SendExpAndLevelUpWithRefresh(ctx, conn, h.Items, next, out.Exp, leveled)
		}
		midMsg(conn, outcomeMessage(out))
	}
	return true, false
}

func outcomeMessage(out appzombielair.PendingOutcome) string {
	if out.Kind == appzombielair.OutcomeBoss {
		return fmt.Sprintf("Hạ gục Vua Cương Thi! Nhận %d EXP, %d bạc khoá và Túi Quà Tết Trung Nguyên Kinh Hỷ.", out.Exp, out.MoneyBind)
	}
	extra := ""
	if out.ItemID == appzombielair.Floor3GiftItemID && out.ItemQty > 0 {
		extra = fmt.Sprintf(" và %d Túi Quà Tết Trung Nguyên", out.ItemQty)
	}
	if out.FloorCleared {
		return fmt.Sprintf("Tìm đúng! Đã đủ %d/%d ở tầng %d, nhận %d EXP, %d bạc khoá, 1 Cổ Đồng%s.", out.Found, appzombielair.RequiredCorrectPerFloor, out.Floor, out.Exp, out.MoneyBind, extra)
	}
	return fmt.Sprintf("Tìm đúng (%d/%d)! Nhận %d EXP, %d bạc khoá, 1 Cổ Đồng%s.", out.Found, appzombielair.RequiredCorrectPerFloor, out.Exp, out.MoneyBind, extra)
}
