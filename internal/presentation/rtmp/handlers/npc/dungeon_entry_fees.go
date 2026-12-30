// Dungeon entry fee helpers: open window, daily quota and per-member sequential gold charging with rollback, shared run creation/teleport, and scroll entry.
package npc

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/domain/activitytime"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type entryMember struct {
	id   int64
	char *domainchar.Character
	conn *rtmp.Connection
}

type goldPayment struct {
	charID   int64
	conn     *rtmp.Connection
	gold     int64
	goldBind int64
	wallet   map[string]interface{}
}

func dungeonOpenWindowMessage(spec dungeonrun.DungeonSpec, now time.Time) string {
	if !activitytime.Enabled(spec.Activity) {
		return spec.Name + " đang tạm đóng."
	}
	start, end := activitytime.Today(spec.Activity, now)
	return fmt.Sprintf("%s chỉ mở từ %s đến %s hằng ngày.", spec.Name, start.Format("15:04"), end.Format("15:04"))
}

func charHasEntryGold(char *domainchar.Character, cost int64) bool {
	if char == nil {
		return false
	}
	if char.SelectedGoldType == 4 {
		return char.Gold >= cost
	}
	return char.GoldBind >= cost
}

func (h *Handler) refundGoldPayment(ctx context.Context, p goldPayment) {
	if h.itemService == nil || (p.gold <= 0 && p.goldBind <= 0) {
		return
	}
	bench, err := h.itemService.OpenBench(ctx, p.charID)
	if err != nil {
		h.logger.Error("dungeon gold refund open bench failed", zap.Int64("char_id", p.charID), zap.Error(err))
		return
	}
	defer bench.Close()
	if err := bench.Charge(ctx, func(c *domainchar.Character) error {
		c.Gold += p.gold
		c.GoldBind += p.goldBind
		return nil
	}); err != nil {
		h.logger.Error("dungeon gold refund failed", zap.Int64("char_id", p.charID), zap.Error(err))
	}
}

func (h *Handler) chargeDungeonDailyAndGold(ctx context.Context, spec dungeonrun.DungeonSpec, now time.Time, members []entryMember) ([]goldPayment, func(), string) {
	var dailyTaken []int64
	var payments []goldPayment
	day := gametime.StartOfDay(now)
	counterKey := spec.DailyCounterKey()

	rollback := func() {
		for i := len(payments) - 1; i >= 0; i-- {
			h.refundGoldPayment(ctx, payments[i])
		}
		if h.dailyUseLimiter != nil {
			for i := len(dailyTaken) - 1; i >= 0; i-- {
				if err := h.dailyUseLimiter.RefundDailyUse(ctx, dailyTaken[i], counterKey, day, 1); err != nil {
					h.logger.Error("dungeon daily quota refund failed", zap.Int64("char_id", dailyTaken[i]), zap.Int("key", counterKey), zap.Error(err))
				}
			}
		}
		payments = nil
		dailyTaken = nil
	}

	if spec.DailyEntryLimit > 0 {
		if h.dailyUseLimiter == nil {
			return nil, func() {}, "Hệ thống giới hạn lượt chưa sẵn sàng."
		}
		for _, m := range members {
			ok, err := h.dailyUseLimiter.ConsumeDailyUse(ctx, m.id, counterKey, day, spec.DailyEntryLimit)
			if err != nil {
				rollback()
				return nil, func() {}, fmt.Sprintf("Không thể kiểm tra lượt vào %s của %s.", spec.Name, m.char.Name)
			}
			if !ok {
				rollback()
				return nil, func() {}, fmt.Sprintf("Không thể vào %s:\n- %s: đã hết lượt vào hôm nay", spec.Name, m.char.Name)
			}
			dailyTaken = append(dailyTaken, m.id)
		}
	}

	if spec.EntryGold > 0 {
		if h.itemService == nil {
			rollback()
			return nil, func() {}, "Hệ thống thanh toán vàng chưa sẵn sàng."
		}
		for _, m := range members {
			bench, err := h.itemService.OpenBench(ctx, m.id)
			if err != nil {
				rollback()
				return nil, func() {}, fmt.Sprintf("Không thể trừ vàng của %s.", m.char.Name)
			}
			beforeGold, beforeGoldBind := bench.Char.Gold, bench.Char.GoldBind
			payErr := bench.PayGold(ctx, spec.EntryGold)
			wallet := bench.Wallet()
			afterGold, afterGoldBind := bench.Char.Gold, bench.Char.GoldBind
			bench.Close()
			if payErr != nil {
				rollback()
				return nil, func() {}, fmt.Sprintf("Không thể vào %s:\n- %s: không đủ %d vàng", spec.Name, m.char.Name, spec.EntryGold)
			}
			payments = append(payments, goldPayment{
				charID:   m.id,
				conn:     m.conn,
				gold:     beforeGold - afterGold,
				goldBind: beforeGoldBind - afterGoldBind,
				wallet:   wallet,
			})
		}
	}

	return payments, rollback, ""
}

func sendGoldWalletUpdates(payments []goldPayment) {
	for _, p := range payments {
		if p.conn != nil && len(p.wallet) > 0 {
			_ = p.conn.SendCallback("onUPP", p.wallet)
		}
	}
}

func (h *Handler) createRunAndTeleportMembers(ctx *rtmp.RPCContext, callerID int64, callerChannel int, spec dungeonrun.DungeonSpec, difficulty int, members []entryMember) (*dungeonrun.Run, error) {
	memberIDs := make([]int64, 0, len(members))
	for _, m := range members {
		memberIDs = append(memberIDs, m.id)
	}
	run, err := h.dungeonRuns.CreateRun(ctx.Context, spec, callerID, callerChannel, difficulty, memberIDs)
	if err != nil {
		return nil, err
	}

	safeX, safeY := h.sceneService.GetSafePoint(spec.EntryMap)
	for _, m := range members {
		oldRoomID, _ := m.conn.GetSceneInfo()
		if oldRoomID > 0 {
			h.sceneManager.BroadcastToScene(callerChannel, oldRoomID, m.conn.ID, "onCharLeaveScene", m.id)
		}
		m.conn.SetInstanceRunID(run.ID)
		m.conn.SetSceneInfo(spec.EntryMap, m.id)
		if oldRoomID > 0 {
			h.sceneManager.MoveToScene(callerChannel, oldRoomID, spec.EntryMap, m.conn)
		} else {
			h.sceneManager.AddToScene(callerChannel, spec.EntryMap, m.conn)
		}
		if err := h.charService.UpdatePosition(ctx.Context, m.id, domainchar.Position{MapID: spec.EntryMap, X: safeX, Y: safeY}); err != nil {
			h.logger.Error("dungeon entry update pos failed", zap.Int64("char_id", m.id), zap.Error(err))
		}
		_ = rtmputils.UpsertSocialPresence(ctx.Context, h.presenceStore, m.id, m.char.Name, spec.EntryMap, safeX, safeY, callerChannel)
		_ = h.sendSceneResetCallbacks(m.conn)
		m.conn.ResetSceneEntryRateLimits()
		_ = m.conn.SendCallback("onSceneEnter", spec.EntryMap, safeX, safeY, -1)
	}

	for _, m := range members {
		h.scenePopulationDeps().PushOnCreateChars(ctx.Context, m.conn, callerChannel, spec.EntryMap, m.id)
		m.char.MapID = spec.EntryMap
		m.char.PosX = safeX
		m.char.PosY = safeY
		playerData := h.sceneService.GetCharacterForClient(m.char)
		h.sceneManager.BroadcastToScene(callerChannel, spec.EntryMap, m.conn.ID, "onScenePlayerEntered", playerData)
	}
	return run, nil
}

func (h *Handler) HasActiveRun(charID int64) bool {
	if h == nil || h.dungeonRuns == nil {
		return false
	}
	_, ok := h.dungeonRuns.ActiveRunForChar(charID)
	return ok
}

func (h *Handler) EnterMatDaoByScroll(ctx *rtmp.RPCContext, charID int64, duration time.Duration) error {
	if h == nil || h.dungeonRuns == nil {
		return dungeonrun.ErrRunNotFound
	}
	spec, ok := dungeonrun.SpecByKey(dungeonrun.MatDaoKey)
	if !ok {
		return dungeonrun.ErrRunNotFound
	}
	spec.Duration = duration
	memberIDs := []int64{charID}
	if !h.dungeonRuns.TryBeginEntry(memberIDs) {
		return fmt.Errorf("entry already in progress for %s", strconv.FormatInt(charID, 10))
	}
	defer h.dungeonRuns.EndEntry(memberIDs)
	if _, inRun := h.dungeonRuns.ActiveRunForChar(charID); inRun {
		return dungeonrun.ErrAlreadyInRun
	}
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return fmt.Errorf("character %d unavailable: %w", charID, err)
	}
	_, err = h.createRunAndTeleportMembers(ctx, charID, ctx.Connection.GetChannelID(), spec, 1, []entryMember{{
		id:   charID,
		char: char,
		conn: ctx.Connection,
	}})
	return err
}
