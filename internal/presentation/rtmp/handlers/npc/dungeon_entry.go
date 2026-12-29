// Dungeon run entry validation, atomic ticket consumption with rollback, and party teleport for every declared dungeon.
package npc

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type ticketLookupResult int

const (
	ticketMissing ticketLookupResult = iota
	ticketExpired
	ticketValid
)

func (h *Handler) SetDungeonRunService(svc *dungeonrun.Service) {
	h.dungeonRuns = svc
}

func (h *Handler) enterDungeon(ctx *rtmp.RPCContext, callerID int64, npcID int, spec dungeonrun.DungeonSpec, difficulty int, confirmed bool) error {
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
				_ = ctx.Connection.SendCallback("onNpcMsg", npcID, fmt.Sprintf("Chỉ trưởng nhóm mới có thể dẫn đội vào %s.", spec.Name))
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
			status, tErr := h.checkEntryTicket(ctx.Context, mid, spec)
			if tErr != nil {
				failures = append(failures, fmt.Sprintf("%s: lỗi kiểm tra vé", name))
				continue
			}
			if status == ticketExpired {
				failures = append(failures, fmt.Sprintf("%s: [%s] đã hết hạn", name, spec.TicketName))
				continue
			}
			if status != ticketValid {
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

	if !confirmed {
		names := make(map[int64]string, len(members))
		for _, m := range members {
			names[m.id] = m.char.Name
		}
		if stop := h.confirmRewardedEntry(ctx, npcID, spec, difficulty, memberIDs, names); stop {
			return nil
		}
	}

	type ticketLedgerTxn struct {
		charID int64
		conn   *rtmp.Connection
		ledger *appitem.Ledger
	}
	var taken []ticketLedgerTxn
	rollbackTickets := func() {
		if h.itemService == nil {
			return
		}
		for i := len(taken) - 1; i >= 0; i-- {
			tx := taken[i]
			unlock := h.itemService.LockCharacter(tx.charID)
			undoErr := tx.ledger.Undo(ctx.Context)
			changes := tx.ledger.Drain()
			unlock()
			if undoErr != nil {
				h.logger.Error("dungeon ticket rollback failed", zap.Int64("char_id", tx.charID), zap.Error(undoErr))
			}
			rtmputils.SendLedgerBagUpdates(ctx.Context, tx.conn, h.itemService, tx.charID, changes)
		}
	}

	if h.itemService != nil && spec.TicketID > 0 {
		for _, m := range members {
			ledger, err := h.takeEntryTicketLedger(ctx.Context, m.id, spec)
			if err != nil {
				rollbackTickets()
				_ = ctx.Connection.SendCallback("onNpcMsg", npcID, fmt.Sprintf("Không thể trừ vé [%s] của %s.", spec.TicketName, m.char.Name))
				return nil
			}
			taken = append(taken, ticketLedgerTxn{
				charID: m.id,
				conn:   m.conn,
				ledger: ledger,
			})
		}
	}

	run, err := h.dungeonRuns.CreateRun(ctx.Context, spec, callerID, callerChannel, difficulty, memberIDs)
	if err != nil {
		rollbackTickets()
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Không thể tạo phiên phó bản, đã hoàn lại vé.")
		return nil
	}

	for _, tx := range taken {
		changes := tx.ledger.Drain()
		rtmputils.SendLedgerBagUpdates(ctx.Context, tx.conn, h.itemService, tx.charID, changes)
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
	return nil
}

func (h *Handler) confirmRewardedEntry(ctx *rtmp.RPCContext, npcID int, spec dungeonrun.DungeonSpec, difficulty int, memberIDs []int64, names map[int64]string) bool {
	rewarded, err := h.dungeonRuns.RewardedToday(ctx.Context, spec, memberIDs)
	if err != nil {
		h.logger.Error("dungeon daily reward lookup failed", zap.String("dungeon", spec.Key), zap.Error(err))
		_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Không thể kiểm tra thưởng trong ngày, vui lòng thử lại.")
		return true
	}
	if len(rewarded) == 0 {
		return false
	}
	list := make([]string, 0, len(rewarded))
	for _, id := range rewarded {
		list = append(list, names[id])
	}
	content := fmt.Sprintf("Hôm nay đã nhận thưởng boss cuối %s: %s. Những người này vẫn vào được nhưng sẽ không nhận thêm thưởng boss cuối. Vẫn vào chứ?", spec.Name, strings.Join(list, ", "))
	options := []map[string]interface{}{
		{"label": "Vẫn vào", "func": fmt.Sprintf("%s%d_%s", dungeonConfirmPrefix, npcID, dungeonKeyWithLevel(spec, difficulty))},
		{"label": "Để sau", "func": fmt.Sprintf("inst_door_close_%d", npcID)},
	}
	if err := ctx.Connection.SendCallbackSync("onList", npcID, spec.Name, content, options); err != nil {
		h.logger.Error("Failed to send dungeon confirm onList", zap.Int("npc_id", npcID), zap.Error(err))
	}
	return true
}

func selectEntryTicket(items []*domainitem.Item, templateID int, tpl *models.ItemTemplateTemplate, checkExpiry bool, nowMs int64) (*domainitem.Item, ticketLookupResult) {
	candidates := make([]*domainitem.Item, 0, len(items))
	for _, it := range items {
		if it == nil || it.TemplateID != templateID || it.StackCount <= 0 {
			continue
		}
		if it.SlotType != domainitem.SlotTypeBag && it.SlotType != domainitem.SlotTypeQuestBag {
			continue
		}
		candidates = append(candidates, it)
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].SlotType != candidates[j].SlotType {
			return candidates[i].SlotType == domainitem.SlotTypeBag
		}
		if candidates[i].SlotIndex != candidates[j].SlotIndex {
			return candidates[i].SlotIndex < candidates[j].SlotIndex
		}
		return candidates[i].ID < candidates[j].ID
	})
	foundExpired := false
	for _, it := range candidates {
		if checkExpiry {
			if ms := appitem.ResolveItemExpiryMs(it, tpl); ms > 0 && ms <= nowMs {
				foundExpired = true
				continue
			}
		}
		return it, ticketValid
	}
	if foundExpired {
		return nil, ticketExpired
	}
	return nil, ticketMissing
}

func (h *Handler) entryTicketTemplate(templateID int) *models.ItemTemplateTemplate {
	if h.gameData == nil {
		return nil
	}
	return h.gameData.GetItem(templateID)
}

func (h *Handler) checkEntryTicket(ctx context.Context, charID int64, spec dungeonrun.DungeonSpec) (ticketLookupResult, error) {
	items, err := h.itemService.GetAllItems(ctx, charID)
	if err != nil {
		return ticketMissing, err
	}
	_, status := selectEntryTicket(items, spec.TicketID, h.entryTicketTemplate(spec.TicketID), spec.CheckTicketExpiry, h.dungeonRuns.Now().UnixMilli())
	return status, nil
}

func (h *Handler) takeEntryTicketLedger(ctx context.Context, charID int64, spec dungeonrun.DungeonSpec) (*appitem.Ledger, error) {
	defer h.itemService.LockCharacter(charID)()
	items, err := h.itemService.GetAllItems(ctx, charID)
	if err != nil {
		return nil, err
	}
	chosen, status := selectEntryTicket(items, spec.TicketID, h.entryTicketTemplate(spec.TicketID), spec.CheckTicketExpiry, h.dungeonRuns.Now().UnixMilli())
	if status != ticketValid || chosen == nil {
		return nil, fmt.Errorf("ticket %d not found", spec.TicketID)
	}
	ledger := h.itemService.OpenLedger(charID)
	if err := ledger.Take(ctx, chosen.ID, 1); err != nil {
		return nil, err
	}
	return ledger, nil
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

func (h *Handler) takeTicketLedger(ctx context.Context, charID int64, templateID int) (*appitem.Ledger, error) {
	defer h.itemService.LockCharacter(charID)()
	items, err := h.itemService.GetInventory(ctx, charID)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		if it == nil || it.TemplateID != templateID || it.StackCount <= 0 || it.SlotType != domainitem.SlotTypeBag {
			continue
		}
		ledger := h.itemService.OpenLedger(charID)
		if err := ledger.Take(ctx, it.ID, 1); err != nil {
			return nil, err
		}
		return ledger, nil
	}
	return nil, fmt.Errorf("ticket %d not found", templateID)
}
