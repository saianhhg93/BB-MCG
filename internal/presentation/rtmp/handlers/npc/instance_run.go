// Clicks and victories inside the instances of package instancerun: elementals, steles, bosses, portals and exits.
// Group members on the same map share the progress, and each of them gets the stone of a beaten elemental.
package npc

import (
	"context"
	"fmt"
	"strconv"

	"mcgame-server/internal/application/instancerun"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const instanceBattleSource = "instance"

type npcListPusher interface {
	PushNPCList(ctx context.Context, conn *rtmp.Connection, charID int64, mapID int, revealed map[int]struct{})
}

func (h *Handler) SetInstanceRuns(runs *instancerun.Service, pusher npcListPusher) {
	h.instanceRuns = runs
	h.npcLists = pusher
}

func (h *Handler) instanceNote(ctx *rtmp.RPCContext, message string) {
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", message)
	}
}

func (h *Handler) currentMap(ctx *rtmp.RPCContext, charID int64) int {
	if ctx.Connection != nil {
		if mapID, _ := ctx.Connection.GetSceneInfo(); mapID != 0 {
			return mapID
		}
	}
	if char, err := h.charService.GetByID(ctx.Context, charID); err == nil && char != nil {
		return char.MapID
	}
	return 0
}

func (h *Handler) instanceMates(ctx context.Context, charID int64, mapID int) []int64 {
	mates := []int64{charID}
	if h.groupService == nil {
		return mates
	}
	group, err := h.groupService.GetGroupByMember(ctx, charID)
	if err != nil || group == nil {
		return mates
	}
	for _, member := range group.Members {
		if member.CharID == charID {
			continue
		}
		if char, err := h.charService.GetByID(ctx, member.CharID); err == nil && char != nil && char.MapID == mapID {
			mates = append(mates, member.CharID)
		}
	}
	return mates
}

func (h *Handler) beginInstanceRun(ctx *rtmp.RPCContext, charID int64, entryMap int) {
	if h.instanceRuns == nil {
		return
	}
	for _, id := range h.instanceMates(ctx.Context, charID, h.currentMap(ctx, charID)) {
		h.instanceRuns.Begin(id, entryMap)
	}
}

func (h *Handler) connectionOf(ctx *rtmp.RPCContext, charID, ownerID int64) *rtmp.Connection {
	if charID == ownerID {
		return ctx.Connection
	}
	if h.rtmpServer == nil {
		return nil
	}
	return h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func (h *Handler) markInstance(ctx *rtmp.RPCContext, ownerID, charID int64, mapID, npcID int) {
	before := h.instanceRuns.HiddenNPCs(charID, mapID)
	h.instanceRuns.Mark(charID, npcID)
	after := h.instanceRuns.HiddenNPCs(charID, mapID)
	revealed := make(map[int]struct{})
	for id := range before {
		if _, still := after[id]; !still {
			revealed[id] = struct{}{}
		}
	}
	if conn := h.connectionOf(ctx, charID, ownerID); conn != nil && h.npcLists != nil {
		h.npcLists.PushNPCList(ctx.Context, conn, charID, mapID, revealed)
	}
}

func (h *Handler) tryHandleInstanceRunClick(ctx *rtmp.RPCContext, charID int64, npcID int) (bool, interface{}, error) {
	if h.instanceRuns == nil {
		return false, nil, nil
	}
	if home, ok := instancerun.MonsterMap(npcID); ok {
		if h.currentMap(ctx, charID) != home {
			return false, nil, nil
		}
		if h.instanceRuns.Locked(charID, npcID) || h.instanceRuns.Done(charID, npcID) {
			h.instanceNote(ctx, "Quái này đã bị đánh bại hoặc chưa xuất hiện.")
			return true, nil, nil
		}
		return h.startInstanceBattle(ctx, charID, npcID)
	}
	if gemID, ok := instancerun.SteleGems[npcID]; ok {
		return true, nil, h.fillStele(ctx, charID, npcID, gemID)
	}
	if portal, ok := instancerun.Portals[npcID]; ok {
		if h.currentMap(ctx, charID) != portal.FromMap || h.instanceRuns.Locked(charID, npcID) {
			h.instanceNote(ctx, "Lối đi này chưa mở.")
			return true, nil, nil
		}
		return true, nil, h.teleportToMap(ctx, charID, portal.ToMap)
	}
	if h.instanceRuns.Locked(charID, npcID) {
		h.instanceNote(ctx, "Hãy đánh bại tất cả thủ lĩnh trước.")
		return true, nil, nil
	}
	return false, nil, nil
}

func (h *Handler) startInstanceBattle(ctx *rtmp.RPCContext, charID int64, npcID int) (bool, interface{}, error) {
	handled, response, err := h.tryHandleQuestBattleNPCClick(ctx, charID, npcID)
	if !handled && err == nil {
		handled, response, err = h.startNPCBattle(ctx, charID, npcID, nil)
	}
	if err != nil || h.combatService == nil {
		return handled, response, err
	}
	battle, _ := h.combatService.GetPlayerBattle(charID)
	if battle != nil && battle.IsActive() && battle.BossCtx == nil {
		battle.BossCtx = &combatdomain.BossContext{BossNID: npcID, Source: instanceBattleSource}
	}
	return true, response, nil
}

func (h *Handler) OnInstanceBattleWon(ctx *rtmp.RPCContext, charID int64, battle *combatdomain.Battle) {
	if h.instanceRuns == nil || battle == nil || battle.BossCtx == nil || battle.BossCtx.Source != instanceBattleSource {
		return
	}
	npcID := battle.BossCtx.BossNID
	mapID, ok := instancerun.MonsterMap(npcID)
	if !ok || h.instanceRuns.Done(charID, npcID) {
		return
	}
	gemID := instancerun.ElementalGems[npcID]
	for _, id := range h.instanceMates(ctx.Context, charID, mapID) {
		if h.instanceRuns.Done(id, npcID) || !h.grantInstanceGem(ctx, id, charID, gemID) {
			continue
		}
		h.markInstance(ctx, charID, id, mapID, npcID)
	}
}

func (h *Handler) grantInstanceGem(ctx *rtmp.RPCContext, charID, ownerID int64, gemID int) bool {
	if gemID == 0 {
		return true
	}
	if h.itemService == nil {
		return false
	}
	defer h.itemService.LockCharacter(charID)()
	conn := h.connectionOf(ctx, charID, ownerID)
	err := h.itemService.EnsureBagRoom(ctx.Context, charID, gemID, domainitem.ItemTypeConsumable, 1, false)
	var gem *domainitem.Item
	if err == nil {
		gem, err = h.itemService.AddItem(ctx.Context, charID, gemID, domainitem.ItemTypeConsumable, 1)
	}
	if err != nil || gem == nil {
		h.logger.Warn("instance gem not granted", zap.Int64("character_id", charID), zap.Int("gem", gemID), zap.Error(err))
		if conn != nil {
			_ = conn.SendCallback("onSystemMidMsgOrNote", "Túi đồ đã đầy, không nhận được bảo thạch. Hãy dọn túi và đánh lại.")
		}
		return false
	}
	if conn != nil {
		_ = conn.SendCallback("onAddCharactorSlot", gem.ToDTO())
	}
	return true
}

func (h *Handler) fillStele(ctx *rtmp.RPCContext, charID int64, steleID, gemID int) error {
	const steleMap = 582
	if h.currentMap(ctx, charID) != steleMap {
		return nil
	}
	if h.instanceRuns.Done(charID, steleID) {
		_ = ctx.Connection.SendCallback("onNpcMsg", steleID, "Bia đá đã được khảm bảo thạch.")
		return nil
	}
	name := fmt.Sprintf("bảo thạch %d", gemID)
	if h.gameData != nil {
		if tpl := h.gameData.GetItem(gemID); tpl != nil {
			name = tpl.Name
		}
	}
	paid, err := h.consumeBagItem(ctx, charID, gemID)
	if err != nil {
		return err
	}
	if !paid {
		_ = ctx.Connection.SendCallback("onNpcMsg", steleID, fmt.Sprintf("Bia đá này hình như thiếu mất [%s]. Hãy đánh bại Quái Nguyên Tố để tìm.", name))
		return nil
	}
	for _, id := range h.instanceMates(ctx.Context, charID, steleMap) {
		h.markInstance(ctx, charID, id, steleMap, steleID)
	}
	if h.instanceRuns.Locked(charID, 2487) {
		_ = ctx.Connection.SendCallback("onNpcMsg", steleID, fmt.Sprintf("Bạn đã khảm [%s] vào bia đá.", name))
	} else {
		h.instanceNote(ctx, "Năm bia đá đã phát sáng, lối vào Di Chỉ 2 đã mở!")
	}
	return nil
}

func (h *Handler) consumeBagItem(ctx *rtmp.RPCContext, charID int64, templateID int) (bool, error) {
	if h.itemService == nil {
		return false, nil
	}
	defer h.itemService.LockCharacter(charID)()
	items, err := h.itemService.GetInventory(ctx.Context, charID)
	if err != nil {
		return false, err
	}
	for _, it := range items {
		if it == nil || it.TemplateID != templateID || it.StackCount <= 0 || it.SlotType != domainitem.SlotTypeBag {
			continue
		}
		itemID, sid := it.ID, it.CalculateSID()
		updated, deleted, err := h.itemService.ConsumeItemStackByID(ctx.Context, charID, itemID, 1)
		if err != nil {
			return false, err
		}
		if ctx.Connection == nil {
			return true, nil
		}
		if deleted {
			_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(itemID), float64(sid))
		} else if updated != nil {
			_ = ctx.Connection.SendCallback("onUpChaSlotStackNum", float64(itemID), float64(updated.StackCount), float64(updated.CalculateSID()))
		}
		return true, nil
	}
	return false, nil
}
