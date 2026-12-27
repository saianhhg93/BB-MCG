// Dungeon run entry validation, atomic ticket consumption with rollback, and party teleport for Desert Treasure.
package npc

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"mcgame-server/internal/application/dungeonrun"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) SetDungeonRunService(svc *dungeonrun.Service) {
	h.dungeonRuns = svc
}

func (h *Handler) enterDesertTreasure(ctx *rtmp.RPCContext, callerID int64, npcID int) error {
	spec, ok := dungeonrun.SpecByKey(dungeonrun.DesertTreasureKey)
	if !ok {
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Phó bản Kho Báu Đại Mạc chưa được cấu hình.")
		return nil
	}
	if h.dungeonRuns == nil {
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Hệ thống phiên phó bản chưa sẵn sàng.")
		return nil
	}

	callerChannel := ctx.Connection.GetChannelID()
	memberIDs := []int64{callerID}
	if h.groupService != nil {
		g, gErr := h.groupService.GetGroupByMember(ctx.Context, callerID)
		if gErr != nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Không thể kiểm tra trạng thái nhóm.")
			return nil
		}
		if g != nil {
			if g.LeaderID != callerID {
				_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Chỉ trưởng nhóm mới có thể dẫn đội vào Kho Báu Đại Mạc.")
				return nil
			}
			memberIDs = make([]int64, 0, len(g.Members))
			for _, m := range g.Members {
				if m.AFK {
					continue
				}
				memberIDs = append(memberIDs, m.CharID)
			}
		}
	}

	if len(memberIDs) < spec.MinPlayers {
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, fmt.Sprintf("Cần tối thiểu %d thành viên để vào %s.", spec.MinPlayers, spec.Name))
		return nil
	}

	if !h.dungeonRuns.TryBeginEntry(memberIDs) {
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Đang xử lý yêu cầu vào phó bản, vui lòng thử lại.")
		return nil
	}
	defer h.dungeonRuns.EndEntry(memberIDs)

	type entryMember struct {
		id   int64
		char *domainchar.Character
		conn *rtmp.Connection
	}
	members := make([]entryMember, 0, len(memberIDs))
	var failures []string

	for _, mid := range memberIDs {
		char, cErr := h.charService.GetByID(ctx.Context, mid)
		name := fmt.Sprintf("#%d", mid)
		if cErr != nil || char == nil {
			failures = append(failures, fmt.Sprintf("%s: không đọc được thông tin nhân vật", name))
			continue
		}
		name = char.Name

		var conn *rtmp.Connection
		if mid == callerID {
			conn = ctx.Connection
		} else if h.rtmpServer != nil {
			conn = h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(mid, 10))
		}
		if conn == nil {
			failures = append(failures, fmt.Sprintf("%s: chưa trực tuyến", name))
			continue
		}
		if conn.GetChannelID() != callerChannel {
			failures = append(failures, fmt.Sprintf("%s: khác kênh", name))
			continue
		}
		if conn.IsInBattle() {
			failures = append(failures, fmt.Sprintf("%s: đang trong trận đấu", name))
			continue
		}
		if char.Level < spec.MinLevel {
			failures = append(failures, fmt.Sprintf("%s: chưa đạt cấp %d", name, spec.MinLevel))
			continue
		}
		if _, inRun := h.dungeonRuns.ActiveRunForChar(mid); inRun {
			failures = append(failures, fmt.Sprintf("%s: đang ở trong một phiên phó bản khác", name))
			continue
		}
		if h.itemService != nil && spec.TicketID > 0 {
			hasTicket, tErr := h.hasBagTicket(ctx.Context, mid, spec.TicketID)
			if tErr != nil {
				failures = append(failures, fmt.Sprintf("%s: lỗi kiểm tra vé", name))
				continue
			}
			if !hasTicket {
				failures = append(failures, fmt.Sprintf("%s: thiếu [%s]", name, spec.TicketName))
				continue
			}
		}
		members = append(members, entryMember{id: mid, char: char, conn: conn})
	}

	if len(failures) > 0 {
		msg := fmt.Sprintf("Không thể vào %s:\n- %s", spec.Name, strings.Join(failures, "\n- "))
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, msg)
		return nil
	}

	type ticketTxn struct {
		charID int64
		conn   *rtmp.Connection
		itemID int64
		sid    int64
		rem    int
		del    bool
	}
	var consumed []ticketTxn
	rollbackTickets := func() {
		if h.itemService == nil {
			return
		}
		for i := len(consumed) - 1; i >= 0; i-- {
			tx := consumed[i]
			unlock := h.itemService.LockCharacter(tx.charID)
			added, addErr := h.itemService.AddItemToSlot(ctx.Context, tx.charID, spec.TicketID, domainitem.ItemTypeConsumable, 1, false, domainitem.SlotTypeBag)
			unlock()
			if addErr != nil {
				h.logger.Error("desert treasure ticket rollback failed", zap.Int64("char_id", tx.charID), zap.Error(addErr))
				continue
			}
			if tx.conn != nil && added != nil {
				if dto := h.itemService.BuildClientItemDTO(added); dto != nil {
					_ = tx.conn.SendCallback("onAddCharactorSlot", dto)
				}
			}
		}
	}

	if h.itemService != nil && spec.TicketID > 0 {
		for _, m := range members {
			tx, err := h.consumeTicketQuiet(ctx.Context, m.id, spec.TicketID)
			if err != nil {
				rollbackTickets()
				_ = ctx.Connection.SendCallback("onNpcMsg", npcID, fmt.Sprintf("Không thể trừ vé [%s] của %s.", spec.TicketName, m.char.Name))
				return nil
			}
			consumed = append(consumed, ticketTxn{
				charID: m.id,
				conn:   m.conn,
				itemID: tx.itemID,
				sid:    tx.sid,
				rem:    tx.rem,
				del:    tx.del,
			})
		}
	}

	run, err := h.dungeonRuns.CreateRun(ctx.Context, spec, callerID, callerChannel, 1, memberIDs)
	if err != nil {
		rollbackTickets()
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Không thể tạo phiên phó bản, đã hoàn lại vé.")
		return nil
	}

	for _, tx := range consumed {
		if tx.conn == nil {
			continue
		}
		if tx.del {
			_ = tx.conn.SendCallback("onDelCharactorSlot", float64(tx.itemID), float64(tx.sid))
		} else {
			_ = tx.conn.SendCallback("onUpChaSlotStackNum", float64(tx.itemID), float64(tx.rem), float64(tx.sid))
		}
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
			h.logger.Error("desert treasure entry update pos failed", zap.Int64("char_id", m.id), zap.Error(err))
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
	return nil
}

type quietTicketResult struct {
	itemID int64
	sid    int64
	rem    int
	del    bool
}

func (h *Handler) hasBagTicket(ctx context.Context, charID int64, templateID int) (bool, error) {
	items, err := h.itemService.GetInventory(ctx, charID)
	if err != nil {
		return false, err
	}
	for _, it := range items {
		if it != nil && it.TemplateID == templateID && it.StackCount > 0 && it.SlotType == domainitem.SlotTypeBag {
			return true, nil
		}
	}
	return false, nil
}

func (h *Handler) consumeTicketQuiet(ctx context.Context, charID int64, templateID int) (quietTicketResult, error) {
	defer h.itemService.LockCharacter(charID)()
	items, err := h.itemService.GetInventory(ctx, charID)
	if err != nil {
		return quietTicketResult{}, err
	}
	for _, it := range items {
		if it == nil || it.TemplateID != templateID || it.StackCount <= 0 || it.SlotType != domainitem.SlotTypeBag {
			continue
		}
		itemID, sid := it.ID, it.CalculateSID()
		updated, deleted, err := h.itemService.ConsumeItemStackByID(ctx, charID, itemID, 1)
		if err != nil {
			return quietTicketResult{}, err
		}
		rem := 0
		if updated != nil {
			rem = updated.StackCount
			sid = updated.CalculateSID()
		}
		return quietTicketResult{itemID: itemID, sid: int64(sid), rem: rem, del: deleted}, nil
	}
	return quietTicketResult{}, fmt.Errorf("ticket %d not found", templateID)
}
