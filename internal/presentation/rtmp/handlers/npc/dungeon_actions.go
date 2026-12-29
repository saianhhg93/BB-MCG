// NPC actions declared by dungeons that are neither gates nor battles: steles, money chests, flowers, and scatter NPCs.
package npc

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type dungeonChestPayer interface {
	GiveChestMoney(ctx context.Context, conn *rtmp.Connection, char *domainchar.Character) error
}

func (h *Handler) SetDungeonChestPayer(p dungeonChestPayer) {
	h.dungeonChests = p
}

type dungeonAction struct {
	charID int64
	npcID  int
	spec   dungeonrun.DungeonSpec
	rule   dungeonrun.ActionRule
	run    *dungeonrun.Run
	spawn  *dungeonrun.Spawn
}

func (h *Handler) openDungeonAction(ctx *rtmp.RPCContext, charID int64, npcID int, spec dungeonrun.DungeonSpec, rule dungeonrun.ActionRule, spawn *dungeonrun.Spawn) (dungeonAction, bool) {
	if h.dungeonRuns == nil || h.itemService == nil {
		h.dungeonNote(ctx, "Hệ thống phiên phó bản chưa sẵn sàng.")
		return dungeonAction{}, false
	}
	if h.currentMap(ctx, charID) != rule.MapID {
		h.dungeonNote(ctx, "Bạn không đứng cùng bản đồ với mục tiêu này.")
		return dungeonAction{}, false
	}
	run, ok := h.dungeonRuns.ActiveRunForChar(charID)
	if !ok || run.Dungeon != spec.Key {
		h.dungeonNote(ctx, fmt.Sprintf("Bạn không thuộc phiên %s hợp lệ.", spec.Name))
		return dungeonAction{}, false
	}
	if ctx.Connection.IsInBattle() {
		h.dungeonNote(ctx, "Bạn đang trong trận đấu.")
		return dungeonAction{}, false
	}
	if !run.Progress.AllDone(rule.Needs) {
		h.dungeonNote(ctx, "Hãy đánh bại tất cả thủ lĩnh trước.")
		return dungeonAction{}, false
	}
	return dungeonAction{charID: charID, npcID: npcID, spec: spec, rule: rule, run: run, spawn: spawn}, true
}

func (h *Handler) clickDungeonAction(ctx *rtmp.RPCContext, charID int64, npcID int, spec dungeonrun.DungeonSpec, rule dungeonrun.ActionRule, spawn *dungeonrun.Spawn) error {
	act, ok := h.openDungeonAction(ctx, charID, npcID, spec, rule, spawn)
	if !ok {
		return nil
	}
	switch rule.Kind {
	case dungeonrun.ActionStele:
		h.fillDungeonStele(ctx, act)
	case dungeonrun.ActionMoneyChest:
		h.openDungeonMoneyChest(ctx, act)
	case dungeonrun.ActionGather:
		h.gatherDungeonItem(ctx, act)
	case dungeonrun.ActionQuiz:
		h.askDungeonQuestion(ctx, act)
	case dungeonrun.ActionCollect:
		h.collectDungeonSpawn(ctx, act)
	case dungeonrun.ActionInfo:
		h.describeDungeonGoal(ctx, act)
	case dungeonrun.ActionScatter:
		if len(rule.ToMaps) == 0 {
			return nil
		}
		h.dungeonNote(ctx, "Đây chỉ là ảo ảnh! Bạn bị ném tới một tầng khác.")
		return h.moveCharacterToMap(ctx, charID, rule.ToMaps[rand.Intn(len(rule.ToMaps))])
	}
	return nil
}

func (h *Handler) undoLedger(ctx *rtmp.RPCContext, charID int64, ledger *appitem.Ledger) {
	unlock := h.itemService.LockCharacter(charID)
	err := ledger.Undo(ctx.Context)
	changes := ledger.Drain()
	unlock()
	if err != nil {
		h.logger.Error("dungeon item rollback failed", zap.Int64("char_id", charID), zap.Error(err))
	}
	rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, charID, changes)
}

func (h *Handler) itemDisplayName(templateID int) string {
	if h.gameData != nil {
		if tpl := h.gameData.GetItem(templateID); tpl != nil && tpl.Name != "" {
			return tpl.Name
		}
	}
	return "Vật phẩm " + strconv.Itoa(templateID)
}

func (h *Handler) fillDungeonStele(ctx *rtmp.RPCContext, act dungeonAction) {
	if act.run.Progress.Marks[act.npcID] {
		_ = ctx.Connection.SendCallback("onNpcMsg", act.npcID, "Bia đá đã được khảm bảo thạch.")
		return
	}
	name := h.itemDisplayName(act.rule.ItemID)
	if act.run.Progress.OwesAny(act.charID) {
		h.settleOwedItems(ctx, act.charID)
	}
	have, err := h.hasBagTicket(ctx.Context, act.charID, act.rule.ItemID)
	if err != nil {
		_ = ctx.Connection.SendCallback("onNpcMsg", act.npcID, "Không thể kiểm tra túi đồ.")
		return
	}
	if !have {
		missing := act.rule.Missing
		if missing == "" {
			missing = fmt.Sprintf("Bia đá này hình như thiếu mất [%s]. Hãy đánh bại Quái Nguyên Tố để tìm.", name)
		}
		_ = ctx.Connection.SendCallback("onNpcMsg", act.npcID, missing)
		return
	}
	ledger, err := h.takeTicketLedger(ctx.Context, act.charID, act.rule.ItemID)
	if err != nil {
		_ = ctx.Connection.SendCallback("onNpcMsg", act.npcID, fmt.Sprintf("Không thể lấy [%s] từ túi đồ.", name))
		return
	}
	marked, err := h.dungeonRuns.Mark(ctx.Context, act.run.ID, act.npcID)
	if err != nil || !marked {
		h.undoLedger(ctx, act.charID, ledger)
		msg := "Bia đá đã được khảm bảo thạch."
		if err != nil {
			h.logger.Error("dungeon stele not saved", zap.Int64("run_id", act.run.ID), zap.Int("npc_id", act.npcID), zap.Error(err))
			msg = "Không thể lưu trạng thái bia đá, vui lòng thử lại."
		}
		_ = ctx.Connection.SendCallback("onNpcMsg", act.npcID, msg)
		return
	}
	rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, act.charID, ledger.Drain())
	success := act.rule.Success
	if success == "" {
		success = fmt.Sprintf("Bạn đã khảm [%s] vào bia đá.", name)
	}
	_ = ctx.Connection.SendCallback("onNpcMsg", act.npcID, success)
	if cur, ok := h.dungeonRuns.GetRun(act.run.ID); ok && cur.Progress.AllDone(act.rule.Group) {
		h.dungeonNote(ctx, act.rule.Done)
	}
}

func (h *Handler) openDungeonMoneyChest(ctx *rtmp.RPCContext, act dungeonAction) {
	if h.dungeonChests == nil || h.charService == nil {
		h.dungeonNote(ctx, "Hệ thống rương phó bản chưa sẵn sàng.")
		return
	}
	claimed, err := h.dungeonRuns.Claim(ctx.Context, act.run.ID, act.npcID, act.charID)
	if err != nil {
		h.logger.Error("dungeon chest claim failed", zap.Int64("run_id", act.run.ID), zap.Int("npc_id", act.npcID), zap.Error(err))
		h.dungeonNote(ctx, "Không thể mở rương lúc này, vui lòng thử lại.")
		return
	}
	if !claimed {
		h.dungeonNote(ctx, "Bạn đã mở rương này trong phiên hiện tại.")
		return
	}
	char, err := h.charService.GetByID(ctx.Context, act.charID)
	if err == nil && char != nil {
		err = h.dungeonChests.GiveChestMoney(ctx.Context, ctx.Connection, char)
	} else if err == nil {
		err = pkgerrors.ErrUnauthorized
	}
	if err == nil {
		return
	}
	h.logger.Error("dungeon chest money failed", zap.Int64("char_id", act.charID), zap.Int("npc_id", act.npcID), zap.Error(err))
	h.releaseDungeonClaim(ctx, act)
	h.dungeonNote(ctx, "Không thể nhận bạc trong rương, vui lòng thử lại.")
}

func (h *Handler) releaseDungeonClaim(ctx *rtmp.RPCContext, act dungeonAction) {
	if err := h.dungeonRuns.Unclaim(ctx.Context, act.run.ID, act.npcID, act.charID); err != nil {
		h.logger.Error("dungeon claim not released", zap.Int64("char_id", act.charID), zap.Int("npc_id", act.npcID), zap.Error(err))
	}
}

func (h *Handler) dungeonItemRefusal(ctx context.Context, act dungeonAction, again string) string {
	if !h.isDoingQuest(ctx, act.charID, act.rule.QuestID) {
		return "Bạn chưa nhận nhiệm vụ tương ứng ở tầng này."
	}
	have, err := h.countBagItem(ctx, act.charID, act.rule.ItemID)
	if err != nil {
		return "Không thể kiểm tra túi đồ."
	}
	if have >= act.rule.Required {
		return fmt.Sprintf("Bạn đã có đủ %d [%s].", act.rule.Required, act.rule.ItemName)
	}
	run, ok := h.dungeonRuns.GetRun(act.run.ID)
	if !ok {
		return "Phiên phó bản đã kết thúc."
	}
	if run.Progress.Claimed(act.npcID, act.charID) && !run.Progress.ClaimedAll(act.rule.Group, act.charID) {
		return again
	}
	return ""
}

func (h *Handler) grantDungeonItem(ctx *rtmp.RPCContext, act dungeonAction, again string) string {
	unlock := h.itemService.LockCharacter(act.charID)
	if msg := h.dungeonItemRefusal(ctx.Context, act, again); msg != "" {
		unlock()
		return msg
	}
	claimed, err := h.dungeonRuns.Claim(ctx.Context, act.run.ID, act.npcID, act.charID)
	if err != nil {
		unlock()
		return "Không thể lưu tiến độ phó bản, vui lòng thử lại."
	}
	ledger, err := h.giveLocked(ctx.Context, act.charID, appitem.BagGrant{
		TemplateID: act.rule.ItemID, ItemType: domainitem.ItemTypeQuest, Count: act.rule.PerClaim,
	})
	if err != nil {
		if claimed {
			h.releaseDungeonClaim(ctx, act)
		}
		unlock()
		if errors.Is(err, pkgerrors.ErrInventoryFull) {
			return fmt.Sprintf("Túi đồ đã đầy, không thể nhận [%s].", act.rule.ItemName)
		}
		h.logger.Error("dungeon item not granted", zap.Int64("char_id", act.charID), zap.Int("npc_id", act.npcID), zap.Error(err))
		return "Không thể thêm vật phẩm vào túi đồ."
	}
	changes := ledger.Drain()
	unlock()
	rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, act.charID, changes)
	if h.questNotify != nil {
		h.questNotify.PushCollectQuestNpcStates(ctx, act.charID)
	}
	return fmt.Sprintf("Nhận được [%s] x%d.", act.rule.ItemName, act.rule.PerClaim)
}

func (h *Handler) gatherDungeonItem(ctx *rtmp.RPCContext, act dungeonAction) {
	h.dungeonNote(ctx, h.grantDungeonItem(ctx, act, "Bạn đã hái khóm hoa này rồi, hãy tìm khóm khác."))
}
