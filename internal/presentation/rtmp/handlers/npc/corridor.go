// Endless Corridor (Hành Lang Vô Tận) NPC clicks and hlvt_* scripts backed by real group combat and persisted progress.
package npc

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type StageCombatStarter interface {
	ResolveStageRoster(ctx context.Context, callerID int64, mapID int) (inGroup bool, isLeader bool, isAFK bool, chars []*domainchar.Character, err error)
	StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemyTemplates []appcombat.NPCTemplateData, playerInFront bool, bossCtx *combatdomain.BossContext) (*combatdomain.Battle, error)
}

func (h *Handler) SetCorridorService(svc *stagerun.CorridorService) {
	h.corridorService = svc
}

func (h *Handler) SetStageCombatStarter(starter StageCombatStarter) {
	h.stageCombat = starter
}

func (h *Handler) flushCorridorPending(ctx *rtmp.RPCContext, charID int64) {
	if h.corridorService == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	res, err := h.corridorService.FlushPending(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("corridor flush pending failed", zap.Int64("char_id", charID), zap.Error(err))
		return
	}
	if res == nil {
		return
	}
	if res.GrantedCount > 0 {
		rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, charID, res.Changes)
	}
	if res.BagFull && res.Notice != "" {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Notice)
	}
}

func (h *Handler) corridorRoster(ctx *rtmp.RPCContext, charID int64) (bool, bool, bool, []*domainchar.Character, error) {
	mapID := 0
	if ctx != nil && ctx.Connection != nil {
		mapID, _ = ctx.Connection.GetSceneInfo()
	}
	if h.stageCombat != nil {
		return h.stageCombat.ResolveStageRoster(ctx.Context, charID, mapID)
	}
	c, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil {
		return false, false, false, nil, err
	}
	if c == nil {
		return false, false, false, nil, nil
	}
	return false, true, false, []*domainchar.Character{c}, nil
}

func (h *Handler) corridorAccessibleForCaller(ctx *rtmp.RPCContext, charID int64) (int, int, error) {
	if h.corridorService == nil {
		return 0, 1, nil
	}
	if h.groupService != nil && h.rtmpServer != nil {
		if group, err := h.groupService.GetGroupByMember(ctx.Context, charID); err == nil && group != nil {
			ids := make([]int64, 0, len(group.Members))
			for _, m := range group.Members {
				if m.AFK {
					continue
				}
				if h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(m.CharID, 10)) == nil {
					continue
				}
				ids = append(ids, m.CharID)
			}
			if len(ids) > 0 {
				return h.corridorService.GroupAccessibleFloor(ctx.Context, ids)
			}
		}
	}
	_, _, _, chars, err := h.corridorRoster(ctx, charID)
	if err != nil || len(chars) == 0 {
		top, tErr := h.corridorService.GetProgress(ctx.Context, charID)
		if tErr != nil {
			return 0, 0, tErr
		}
		acc := top + 1
		if acc > stagerun.CorridorMaxFloor {
			acc = stagerun.CorridorMaxFloor
		}
		return top, acc, nil
	}
	ids := make([]int64, 0, len(chars))
	for _, c := range chars {
		if c != nil {
			ids = append(ids, c.ID)
		}
	}
	return h.corridorService.GroupAccessibleFloor(ctx.Context, ids)
}

func (h *Handler) tryHandleCorridorNPCClick(ctx *rtmp.RPCContext, characterID int64, npcID int) bool {
	if npcID != 2309 && (npcID < 2310 || npcID > 2317) && (npcID < 2301 || npcID > 2308) && (npcID < 2293 || npcID > 2300) {
		return false
	}
	h.flushCorridorPending(ctx, characterID)

	npcName := "NPC"
	if h.gameData != nil {
		if npc := h.gameData.GetNPC(npcID); npc != nil && npc.Name != "" {
			npcName = npc.Name
		}
	}

	if npcID == 2309 {
		_, accessible, err := h.corridorAccessibleForCaller(ctx, characterID)
		if err != nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", npcID, "Không thể đọc tiến độ Hành Lang Vô Tận.")
			return true
		}
		content := "Chú ý:\n1. Mỗi người đều có lịch sử vượt ải các tầng.\n2. Cả nhóm sẽ dựa vào số tầng thấp nhất của thành viên vượt được.\n3. Trong Hành Lang Vô Tận có thể tùy ý lập nhóm và khiêu chiến Boss chuyển dịch đến tầng kế tiếp.\n4. Lần đầu vượt qua mỗi tầng sẽ nhận được phần thưởng, mỗi ngày nhận 1 lần."
		options := []map[string]interface{}{
			{"label": `Vào HLVT "Khởi Trình"`, "func": "hlvt_start"},
			{"label": fmt.Sprintf("Đến: Tiến độ trước (Tầng %d)", accessible), "func": "hlvt_prev_progress"},
			{"label": "Xem tầng cao nhất có thể đến", "func": "hlvt_max_possible"},
			{"label": "Xem tầng cao nhất đã vượt", "func": "hlvt_max_cleared"},
			{"label": "Nhận thưởng hằng ngày", "func": "hlvt_daily_reward"},
		}
		_ = ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options)
		return true
	}

	if npcID >= 2310 && npcID <= 2317 {
		content := "Không có manh mối, về Đông Huyền Thành tìm đội trưởng thương lượng"
		options := []map[string]interface{}{
			{"label": "Chuyển đến Đông Huyền Thành", "func": "hlvt_goto_dong_huyen"},
			{"label": "Chuyển Đến Quyến Cố Thành", "func": "hlvt_goto_quyen_co"},
			{"label": "Vẫn còn 1 tầng nữa đấy", "func": "hlvt_one_floor_left"},
		}
		_ = ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options)
		return true
	}

	if npcID >= 2301 && npcID <= 2308 {
		content := "Chú ý: đừng tin vào mắt mình\nTrong nhóm, quái giao chiến được quyết định bởi số tầng thấp nhất của thành viên vượt được! Trước khi giao chiến có thể xem thông tin BOSS ở mỗi tầng."
		options := []map[string]interface{}{
			{"label": "Lại đây! Ta sẽ đá ngươi khỏi đây", "func": fmt.Sprintf("hlvt_kick_out_%d", npcID)},
			{"label": "Cho ta biết ta đang đối mặt với ai?", "func": fmt.Sprintf("hlvt_boss_current_%d", npcID)},
			{"label": "Ta muốn tiếp tục", "func": fmt.Sprintf("hlvt_continue_%d", npcID)},
		}
		_ = ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options)
		return true
	}

	mapID, _ := ctx.Connection.GetSceneInfo()
	curFloor, ok := stagerun.CorridorFloorByMap(mapID)
	if !ok {
		curFloor = npcID - stagerun.CorridorPortalBase
	}
	nextLabel := fmt.Sprintf("Đến: HLVT tầng kế (tầng %d)", curFloor+1)
	if curFloor >= stagerun.CorridorMaxFloor {
		nextLabel = "Đã đến tầng cuối (Tầng 8)"
	}
	content := "Nơi này không có điểm cuối cùng, lẽ nào chúng ta không thể thoát được sao? Đây nhất định là biểu tượng mà chưa ai tìm thấy..."
	options := []map[string]interface{}{
		{"label": nextLabel, "func": fmt.Sprintf("hlvt_next_floor_%d", npcID)},
		{"label": "Ta muốn thám hiểm tầng nữa", "func": fmt.Sprintf("hlvt_explore_more_%d", npcID)},
	}
	_ = ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options)
	return true
}

func (h *Handler) handleCorridorScript(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error) {
	if !strings.HasPrefix(funcID, "hlvt_") {
		return false, nil
	}
	switch {
	case funcID == "hlvt_start":
		return true, h.teleportToMap(ctx, characterID, stagerun.CorridorMapForFloor(1))
	case funcID == "hlvt_prev_progress":
		_, accessible, err := h.corridorAccessibleForCaller(ctx, characterID)
		if err != nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", 2309, "Không thể đọc tiến độ Hành Lang Vô Tận.")
			return true, nil
		}
		return true, h.teleportToMap(ctx, characterID, stagerun.CorridorMapForFloor(accessible))
	case funcID == "hlvt_max_possible":
		_, accessible, err := h.corridorAccessibleForCaller(ctx, characterID)
		if err != nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", 2309, "Không thể đọc tiến độ Hành Lang Vô Tận.")
			return true, nil
		}
		_ = ctx.Connection.SendCallback("a", fmt.Sprintf("Tiến độ nhóm khiêu chiến: Tầng %d", accessible))
		return true, nil
	case funcID == "hlvt_max_cleared":
		if h.corridorService == nil {
			_ = ctx.Connection.SendCallback("a", "Chưa vượt tầng nào")
			return true, nil
		}
		top, err := h.corridorService.GetProgress(ctx.Context, characterID)
		if err != nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", 2309, "Không thể đọc tiến độ Hành Lang Vô Tận.")
			return true, nil
		}
		if top <= 0 {
			_ = ctx.Connection.SendCallback("a", "Chưa vượt tầng nào")
		} else {
			_ = ctx.Connection.SendCallback("a", fmt.Sprintf("Tiến độ khiêu chiến: Tầng %d", top))
		}
		return true, nil
	case funcID == "hlvt_daily_reward":
		if h.corridorService == nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", 2309, "Tính năng chưa sẵn sàng.")
			return true, nil
		}
		res, err := h.corridorService.ClaimDailyReward(ctx.Context, characterID)
		if err != nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", 2309, "Không thể nhận thưởng hằng ngày.")
			return true, nil
		}
		if res.Flush != nil && res.Flush.GrantedCount > 0 {
			rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, characterID, res.Flush.Changes)
		}
		if res.BagID > 0 {
			rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.itemService, characterID, res.Changes)
		}
		_ = ctx.Connection.SendCallback("onNpcMsg", 2309, res.Notice)
		return true, nil
	case funcID == "hlvt_goto_dong_huyen":
		return true, h.teleportToMap(ctx, characterID, 9)
	case funcID == "hlvt_goto_quyen_co":
		return true, h.teleportToMap(ctx, characterID, 30)
	case funcID == "hlvt_one_floor_left":
		_ = ctx.Connection.SendCallback("onSystemSay", "Vẫn còn 1 tầng nữa đấy")
		return true, nil
	case strings.HasPrefix(funcID, "hlvt_next_floor_"), strings.HasPrefix(funcID, "hlvt_explore_more_"):
		return true, h.handleCorridorPortal(ctx, characterID)
	case strings.HasPrefix(funcID, "hlvt_boss_current_"):
		idStr := strings.TrimPrefix(funcID, "hlvt_boss_current_")
		npcID, _ := strconv.Atoi(idStr)
		return true, h.handleCorridorBossInfo(ctx, characterID, npcID)
	case strings.HasPrefix(funcID, "hlvt_kick_out_"):
		idStr := strings.TrimPrefix(funcID, "hlvt_kick_out_")
		npcID, _ := strconv.Atoi(idStr)
		return true, h.handleCorridorStartBattle(ctx, characterID, npcID)
	case strings.HasPrefix(funcID, "hlvt_continue_"):
		idStr := strings.TrimPrefix(funcID, "hlvt_continue_")
		npcID, _ := strconv.Atoi(idStr)
		return true, h.handleCorridorStartBattle(ctx, characterID, npcID)
	default:
		return false, nil
	}
}

func (h *Handler) handleCorridorPortal(ctx *rtmp.RPCContext, characterID int64) error {
	mapID, _ := ctx.Connection.GetSceneInfo()
	curFloor, ok := stagerun.CorridorFloorByMap(mapID)
	if !ok {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạn không đứng trong Hành Lang Vô Tận.")
		return nil
	}
	if curFloor >= stagerun.CorridorMaxFloor {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Hiện chỉ mở 8 tầng")
		return nil
	}
	_, accessible, err := h.corridorAccessibleForCaller(ctx, characterID)
	if err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể đọc tiến độ Hành Lang Vô Tận.")
		return nil
	}
	nextFloor := curFloor + 1
	if accessible < nextFloor {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Cần vượt qua Tầng %d trước khi sang Tầng %d.", curFloor, nextFloor))
		return nil
	}
	return h.teleportToMap(ctx, characterID, stagerun.CorridorMapForFloor(nextFloor))
}

func (h *Handler) handleCorridorBossInfo(ctx *rtmp.RPCContext, characterID int64, npcID int) error {
	mapID, _ := ctx.Connection.GetSceneInfo()
	curFloor, ok := stagerun.CorridorFloorByMap(mapID)
	if !ok || npcID != stagerun.CorridorBossBase+curFloor {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạn không đứng cùng tầng với Boss này.")
		return nil
	}
	_, _, _, chars, err := h.corridorRoster(ctx, characterID)
	if err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể đọc thông tin nhóm.")
		return nil
	}
	maxLv := stagerun.MaxMemberLevel(chars)
	bossName := fmt.Sprintf("Boss Tầng %d", curFloor)
	if h.gameData != nil {
		if npc := h.gameData.GetNPC(npcID); npc != nil && npc.Name != "" {
			bossName = npc.Name
		}
	}
	_ = ctx.Connection.SendCallback("a", fmt.Sprintf("Boss: %s | Tầng %d | Cấp %d", bossName, curFloor, maxLv))
	return nil
}

func (h *Handler) handleCorridorStartBattle(ctx *rtmp.RPCContext, characterID int64, npcID int) error {
	h.flushCorridorPending(ctx, characterID)
	if h.corridorService == nil || h.stageCombat == nil || h.gameData == nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Tính năng chưa sẵn sàng.")
		return nil
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	curFloor, ok := stagerun.CorridorFloorByMap(mapID)
	if !ok || npcID != stagerun.CorridorBossBase+curFloor {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạn không đứng cùng tầng với Boss này.")
		return nil
	}
	inGroup, isLeader, isAFK, chars, err := h.stageCombat.ResolveStageRoster(ctx.Context, characterID, mapID)
	if err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể kiểm tra thành viên nhóm.")
		return nil
	}
	if okLeader, msg := stagerun.ValidatePartyLeader(inGroup, isLeader, isAFK); !okLeader {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
		return nil
	}
	var memberErr string
	valid, msg := stagerun.ValidatePartyMembers(chars, func(m *domainchar.Character) (bool, string) {
		top, pErr := h.corridorService.GetProgress(ctx.Context, m.ID)
		if pErr != nil {
			memberErr = "db"
			return false, fmt.Sprintf("Không thể đọc tiến độ của %s.", m.Name)
		}
		if top+1 < curFloor {
			return false, fmt.Sprintf("%s chưa vượt qua Tầng %d.", m.Name, curFloor-1)
		}
		return true, ""
	})
	if !valid || memberErr != "" {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
		return nil
	}

	maxLv := stagerun.MaxMemberLevel(chars)
	enemies, bossNID, err := stagerun.BuildFormation(h.gameData, stagerun.StageCorridor, curFloor, maxLv, h.logger)
	if err != nil {
		h.logger.Error("corridor BuildFormation failed", zap.Int("floor", curFloor), zap.Error(err))
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể tạo trận đấu do thiếu dữ liệu quái.")
		return nil
	}
	roster := make([]int64, 0, len(chars))
	for _, m := range chars {
		if m != nil {
			roster = append(roster, m.ID)
		}
	}
	channelID := ctx.Connection.GetChannelID()
	playerInFront := ctx.Connection.IsPlayerInFront()
	bossCtx := &combatdomain.BossContext{
		BossNID:    bossNID,
		Source:     "stage",
		StageKey:   stagerun.StageCorridor,
		StageFloor: curFloor,
	}
	if _, err := h.stageCombat.StartStageBattle(ctx.Context, roster, mapID, channelID, enemies, playerInFront, bossCtx); err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể bắt đầu trận đấu.")
		return nil
	}
	return nil
}
