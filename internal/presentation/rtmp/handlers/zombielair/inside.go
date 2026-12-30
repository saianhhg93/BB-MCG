// Inside Sào Huyệt Cương Thi: static guide NPCs 1938-1940, floor transitions, boss summon and zombie spawn battles.
package zombielair

import (
	"fmt"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	appzombielair "mcgame-server/internal/application/zombielair"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

const noteBagFullBattle = "Túi đồ không đủ chỗ trống, hãy dọn túi trước khi chiến đấu."

func (h *Handler) insideCaller(ctx *rtmp.RPCContext, charID int64) (*dungeonrun.Run, *appzombielair.Lair, string) {
	run, l, ok := h.Lair.RunOf(charID)
	if !ok {
		return nil, nil, appzombielair.ErrNotInLair.Error()
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	if ctx.Connection.GetInstanceRunID() != run.ID || appzombielair.FloorOfMap(mapID) != l.Floor {
		return nil, nil, appzombielair.ErrNotInLair.Error()
	}
	if h.inBattle(charID, ctx.Connection) {
		return nil, nil, noteBusy
	}
	return run, l, ""
}

func (h *Handler) clickGuide(ctx *rtmp.RPCContext, charID int64, npcID int) {
	run, _, refused := h.insideCaller(ctx, charID)
	if refused != "" {
		npcMsg(ctx.Connection, npcID, refused)
		return
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	if appzombielair.FloorOfGuideNPC(npcID) != appzombielair.FloorOfMap(mapID) {
		npcMsg(ctx.Connection, npcID, appzombielair.ErrNotInLair.Error())
		return
	}
	h.flushOwed(ctx.Context, run.ID, charID, true, nil)
	if _, l, ok := h.Lair.RunOf(charID); ok {
		h.sendGuideMenu(ctx, npcID, l)
	}
}

func (h *Handler) sendGuideMenu(ctx *rtmp.RPCContext, npcID int, l *appzombielair.Lair) {
	name := h.npcName(npcID, "Tiểu Cương Thi")
	var content string
	options := make([]map[string]interface{}, 0, 3)
	switch l.Phase {
	case appzombielair.PhaseIdle:
		content = fmt.Sprintf("Tầng %d/%d. Đã tìm đúng %d/%d con. Nhấn Bắt Đầu để gọi cương thi trong %d phút.",
			l.Floor, appzombielair.MaxFloor, l.Found[l.Floor], appzombielair.RequiredCorrectPerFloor, appzombielair.FloorMinutes)
		options = append(options, map[string]interface{}{"label": "Bắt Đầu", "func": "zl_in_start"})
	case appzombielair.PhaseHunt:
		rem := l.RemainingFloorMinutes(h.Lair.Now())
		content = fmt.Sprintf("Hãy tìm %d %s. Đã tìm: %d/%d. Thời gian còn lại: khoảng %d phút.",
			appzombielair.RequiredCorrectPerFloor-l.Found[l.Floor], l.TargetName, l.Found[l.Floor], appzombielair.RequiredCorrectPerFloor, rem)
	case appzombielair.PhaseCleared:
		if l.Floor < appzombielair.MaxFloor {
			content = fmt.Sprintf("Bạn đã hoàn thành tầng %d! Hãy chuyển tiếp lên tầng %d.", l.Floor, l.Floor+1)
			options = append(options, map[string]interface{}{"label": fmt.Sprintf("Chuyển Tiếp tầng %d", l.Floor+1), "func": "zl_in_next"})
		} else if !l.BossSummoned {
			content = fmt.Sprintf("Bạn đã hoàn thành cả 3 tầng! Nộp %d Cổ Đồng để triệu tập Vua Cương Thi.", appzombielair.BossSummonCost)
			options = append(options, map[string]interface{}{"label": fmt.Sprintf("Triệu Tập Vua Cương Thi (%d Cổ Đồng)", appzombielair.BossSummonCost), "func": "zl_in_summon"})
		} else if !l.BossDefeated {
			content = "Vua Cương Thi đã xuất hiện! Hãy đánh bại hắn."
		} else {
			content = "Bạn đã đánh bại Vua Cương Thi! Có thể rời Sào Huyệt bất cứ lúc nào."
		}
	}
	options = append(options, map[string]interface{}{"label": "Rời Sào Huyệt", "func": "zl_in_leave_ask"})
	if err := ctx.Connection.SendCallbackSync("onList", npcID, name, content, options); err != nil {
		h.Logger.Error("zombie lair guide menu failed", zap.Int("npc_id", npcID), zap.Error(err))
	}
}

func (h *Handler) execInsideScript(ctx *rtmp.RPCContext, charID int64, funcID string) {
	run, l, refused := h.insideCaller(ctx, charID)
	if refused != "" {
		midMsg(ctx.Connection, refused)
		return
	}
	npcID := appzombielair.GuideNPCs[l.Floor]
	h.flushOwed(ctx.Context, run.ID, charID, true, nil)
	_, l, ok := h.Lair.RunOf(charID)
	if !ok {
		return
	}
	switch funcID {
	case "zl_in_guide":
		h.sendGuideMenu(ctx, npcID, l)
	case "zl_in_start":
		next, err := h.Lair.StartFloor(ctx.Context, run.ID)
		if err != nil {
			npcMsg(ctx.Connection, npcID, userErr(err))
			return
		}
		npcMsg(ctx.Connection, npcID, fmt.Sprintf("Hãy tìm %d %s trong %d phút!", appzombielair.RequiredCorrectPerFloor-next.Found[next.Floor], next.TargetName, appzombielair.FloorMinutes))
	case "zl_in_next":
		next, err := h.Lair.NextFloor(ctx.Context, run.ID)
		if err != nil {
			npcMsg(ctx.Connection, npcID, userErr(err))
			return
		}
		targetMap := appzombielair.FloorMaps[next.Floor]
		x, y := h.Places.GetSafePoint(targetMap)
		if h.Scenes != nil {
			h.Scenes.TransportPlayer(charID, targetMap, x, y)
		}
		midMsg(ctx.Connection, fmt.Sprintf("Đã lên tầng %d/%d Sào Huyệt Cương Thi.", next.Floor, appzombielair.MaxFloor))
	case "zl_in_summon":
		h.summonBoss(ctx, run.ID, charID, npcID, l)
	case "zl_in_leave_ask":
		options := []map[string]interface{}{
			{"label": "Xác nhận rời Sào Huyệt", "func": "zl_in_leave_yes"},
			{"label": "Ở lại", "func": "zl_in_guide"},
		}
		_ = ctx.Connection.SendCallbackSync("onList", npcID, "Rời Sào Huyệt", "Bạn muốn rời Sào Huyệt Cương Thi về Đông Huyền Thành?", options)
	case "zl_in_leave_yes":
		h.leaveLair(ctx, run.ID, charID)
	}
}

func (h *Handler) summonBoss(ctx *rtmp.RPCContext, runID, charID int64, npcID int, l *appzombielair.Lair) {
	if l.Floor != appzombielair.MaxFloor || l.Phase != appzombielair.PhaseCleared || l.BossSummoned || l.BossDefeated {
		npcMsg(ctx.Connection, npcID, appzombielair.ErrBadPhase.Error())
		return
	}
	ledger, err := h.Lair.TakeCoins(ctx.Context, charID, appzombielair.BossSummonCost)
	if err != nil {
		npcMsg(ctx.Connection, npcID, fmt.Sprintf("Cần đủ %d Cổ Đồng để triệu tập Vua Cương Thi.", appzombielair.BossSummonCost))
		return
	}
	if _, err := h.Lair.SummonBoss(ctx.Context, runID); err != nil {
		h.Lair.UndoLedger(ctx.Context, charID, ledger)
		npcMsg(ctx.Connection, npcID, userErr(err))
		return
	}
	rtmputils.SendLedger(ctx.Connection, ledger, h.Items.BuildClientItemDTO)
	npcMsg(ctx.Connection, npcID, "Vua Cương Thi đã xuất hiện! Hãy tiêu diệt hắn.")
}

func (h *Handler) leaveLair(ctx *rtmp.RPCContext, runID, charID int64) {
	if paid, bagFull := h.flushOwed(ctx.Context, runID, charID, true, nil); !paid {
		if !bagFull {
			midMsg(ctx.Connection, noteFailed)
		}
		return
	}
	if _, err := h.Runs.MarkLeft(ctx.Context, runID, charID); err != nil {
		h.Logger.Error("zombie lair MarkLeft failed", zap.Int64("run_id", runID), zap.Error(err))
		midMsg(ctx.Connection, noteFailed)
		return
	}
	ctx.Connection.SetInstanceRunID(0)
	h.clearNotice(charID)
	x, y := h.Places.GetSafePoint(appzombielair.ExitMapID)
	if h.Scenes != nil {
		h.Scenes.TransportPlayer(charID, appzombielair.ExitMapID, x, y)
	}
}

func (h *Handler) battleBagGrants(l *appzombielair.Lair, isBoss bool) []appitem.BagGrant {
	if isBoss {
		return []appitem.BagGrant{{
			TemplateID: appzombielair.BossGiftItemID, ItemType: domainitem.ItemTypeConsumable, Count: 1, IsBound: true,
		}}
	}
	grants := []appitem.BagGrant{{
		TemplateID: appzombielair.CoinItemID, ItemType: domainitem.ItemTypeConsumable, Count: 1, IsBound: true,
	}}
	if l.Floor == appzombielair.MaxFloor && l.Found[appzombielair.MaxFloor] >= appzombielair.RequiredCorrectPerFloor-1 {
		grants = append(grants, appitem.BagGrant{
			TemplateID: appzombielair.Floor3GiftItemID, ItemType: domainitem.ItemTypeConsumable, Count: 1, IsBound: true,
		})
	}
	return grants
}

func (h *Handler) ClickSpawn(ctx *rtmp.RPCContext, charID int64, spawn dungeonrun.Spawn) interface{} {
	run, l, refused := h.insideCaller(ctx, charID)
	if refused != "" {
		midMsg(ctx.Connection, refused)
		return nil
	}
	h.flushOwed(ctx.Context, run.ID, charID, true, nil)
	_, l, ok := h.Lair.RunOf(charID)
	if !ok {
		return nil
	}
	char, err := h.Chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil || char.CurrentHP <= 0 {
		midMsg(ctx.Connection, "Bạn đã hết máu, hãy hồi phục trước.")
		return nil
	}
	isBoss := spawn.NPCID == appzombielair.BossSpawnNPC
	ledger := h.Items.OpenLedger(charID)
	if err := ledger.Room(ctx.Context, h.battleBagGrants(l, isBoss)...); err != nil {
		midMsg(ctx.Connection, noteBagFullBattle)
		return nil
	}
	enemies, err := h.Lair.Enemies(l.Floor, char.Level, isBoss)
	if err != nil {
		h.Logger.Error("zombie lair enemies failed", zap.Error(err))
		midMsg(ctx.Connection, noteFailed)
		return nil
	}
	if _, err := h.Lair.BeginFight(ctx.Context, run.ID, spawn.Slot, char.Level, isBoss); err != nil {
		midMsg(ctx.Connection, userErr(err))
		return nil
	}
	bossCtx := h.Lair.BattleContext(run.ID, l.Floor, spawn.Slot, isBoss)
	_, err = h.Battles.StartStageBattle(ctx.Context, []int64{charID}, spawn.MapID, ctx.Connection.GetChannelID(), enemies, ctx.Connection.IsPlayerInFront(), bossCtx)
	if err != nil {
		_ = h.Lair.CancelFight(ctx.Context, run.ID)
		h.Logger.Error("zombie lair battle start failed", zap.Error(err))
		midMsg(ctx.Connection, noteFailed)
	}
	return nil
}

func (h *Handler) RunScript(_ *rtmp.RPCContext, _ int64, _ string) bool {
	return false
}
