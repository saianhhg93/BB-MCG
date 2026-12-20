// Map boss click handler for NPCTypeBattle (10) NPCs with sub_type="all" or schedule_boss entries,
// plus classic 7-instance NPC 199 menu/entry and Hành Lang Vô Tận (HLVT) guardian combat.
package npc

import (
	"fmt"
	"strconv"
	"strings"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/domain/creature"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type classicInstanceSpec struct {
	Key        string
	Name       string
	MinLevel   int
	TicketID   int
	TicketName string
	TargetMap  int
}

var classicInstances = []classicInstanceSpec{
	{Key: "me_huyen_dong", Name: "Mê Huyễn Động", MinLevel: 50, TicketID: 3018, TicketName: "Hoa Mê Ảo", TargetMap: 2001},
	{Key: "ao_ma_thap", Name: "Ảo Ma Tháp", MinLevel: 60, TicketID: 2246, TicketName: "Lệnh Bài Thông Tháp", TargetMap: 515},
	{Key: "kho_bau_dai_mac", Name: "Kho Báu Đại Mạc", MinLevel: 60, TicketID: 293, TicketName: "Nghi Thức Thạch Bản", TargetMap: 500},
	{Key: "luc_tien_canh", Name: "Lục Tiên Cảnh", MinLevel: 80, TicketID: 1973, TicketName: "Chìa Khóa Tiên Cảnh", TargetMap: 505},
	{Key: "liet_diem_tham_uyen", Name: "Liệt Diễm Thâm Uyên", MinLevel: 90, TicketID: 2845, TicketName: "Truyền Thuyết Thâm Uyên", TargetMap: 517},
	{Key: "lang_huyet", Name: "Trở Về Lang Huyệt", MinLevel: 100, TicketID: 2016, TicketName: "Răng Sói Bạch Kim", TargetMap: 510},
	{Key: "quy_hut_mau", Name: "Quỷ Hút Máu", MinLevel: 120, TicketID: 3444, TicketName: "Thư Cầu Cứu Kỳ Quái", TargetMap: 69},
}

var corridorFallbackCreatures = []int{2192, 2193, 2194, 2195, 2214}

func (h *Handler) tryHandleMapBossNPCClick(ctx *rtmp.RPCContext, characterID int64, npcID int) (bool, interface{}, error) {
	if h.combatService == nil || h.gameData == nil {
		return false, nil, nil
	}
	npcTemplate := h.gameData.GetNPC(npcID)
	if npcTemplate == nil || creature.NPCType(npcTemplate.Type) != creature.NPCTypeBattle {
		return false, nil, nil
	}
	subType := strings.TrimSpace(npcTemplate.SubType)
	hasRows := len(h.gameData.GetNpcCreaturesByNid(npcID)) > 0
	if !strings.EqualFold(subType, "all") && !hasRows {
		return false, nil, nil
	}

	channelID := 0
	if ctx.Connection != nil {
		channelID = ctx.Connection.GetChannelID()
	}
	if h.scheduleBoss != nil {
		if hidden, err := h.scheduleBoss.HiddenScheduleBosses(ctx.Context, channelID, []int{npcID}); err == nil {
			if _, isDead := hidden[npcID]; isDead {
				if ctx.Connection != nil {
					_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", "BOSS đã bị tiêu diệt, vui lòng chờ hồi sinh.")
				}
				return true, nil, nil
			}
		}
	}

	return h.startNPCBattle(ctx, characterID, npcID, nil)
}

func (h *Handler) startNPCBattle(ctx *rtmp.RPCContext, characterID int64, npcID int, fallbackCreatures []int) (bool, interface{}, error) {
	if h.combatService == nil {
		return false, nil, nil
	}
	mapID := 0
	channelID := 0
	playerInFront := true
	if ctx.Connection != nil {
		mapID, _ = ctx.Connection.GetSceneInfo()
		playerInFront = ctx.Connection.IsPlayerInFront()
		channelID = ctx.Connection.GetChannelID()
	}

	enemyTemplates, bossCtx, err := h.combatService.BuildNPCTemplatesForCharacter(ctx.Context, characterID, npcID)
	if (err != nil || len(enemyTemplates) == 0) && len(fallbackCreatures) > 0 {
		enemyTemplates = make([]appcombat.NPCTemplateData, 0, len(fallbackCreatures))
		for _, cid := range fallbackCreatures {
			tpl, tplErr := h.combatService.BuildCreatureTemplateForCharacter(ctx.Context, characterID, cid)
			if tplErr != nil {
				continue
			}
			enemyTemplates = append(enemyTemplates, tpl)
		}
		err = nil
	}
	if err != nil || len(enemyTemplates) == 0 {
		if err != nil {
			h.logger.Warn("startNPCBattle: build templates failed", zap.Int("npc_id", npcID), zap.Error(err))
		}
		return true, rtmp.ErrorToResponse(err), nil
	}

	battle, startErr := h.combatService.StartPVEBattleWithMultipleEnemies(ctx.Context, characterID, mapID, channelID, enemyTemplates, playerInFront)
	if startErr != nil {
		return true, rtmp.ErrorToResponse(startErr), nil
	}
	if battle != nil && bossCtx != nil {
		battle.BossCtx = bossCtx
	}
	h.notifyQuestBattleStarted(ctx, battle)

	return true, map[string]interface{}{
		"success":    true,
		"battleId":   battle.ID,
		"battleData": battle.ToDTO(),
	}, nil
}

func (h *Handler) sendClassicInstanceMenu(ctx *rtmp.RPCContext, npcID int) {
	npcName := "Sứ Giả Quản Lý Phụ Bản"
	if h.gameData != nil {
		if npc := h.gameData.GetNPC(npcID); npc != nil && npc.Name != "" {
			npcName = npc.Name
		}
	}
	content := "Hãy chọn phụ bản bạn muốn tiến vào (cần mang theo vật phẩm mở phụ bản tương ứng nhận từ Sứ Giả Mở Phụ Bản):"
	options := make([]map[string]interface{}, 0, len(classicInstances)+1)
	for _, spec := range classicInstances {
		options = append(options, map[string]interface{}{
			"label": fmt.Sprintf("%s (Lv %d - %s)", spec.Name, spec.MinLevel, spec.TicketName),
			"func":  "classic_fb_" + spec.Key,
		})
	}
	options = append(options, map[string]interface{}{
		"label": "Hướng dẫn phụ bản",
		"func":  fmt.Sprintf("quy_hut_mau_guide_%d", npcID),
	})
	if err := ctx.Connection.SendCallbackSync("onList", npcID, npcName, content, options); err != nil {
		h.logger.Error("Failed to send classic instance onList callback", zap.Error(err))
	}
}

func (h *Handler) handleClassicInstanceScript(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error) {
	if !strings.HasPrefix(funcID, "classic_fb_") {
		return false, nil
	}
	key := strings.TrimPrefix(funcID, "classic_fb_")
	var spec *classicInstanceSpec
	for i := range classicInstances {
		if classicInstances[i].Key == key {
			spec = &classicInstances[i]
			break
		}
	}
	if spec == nil {
		return true, nil
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil || char == nil {
		return true, err
	}
	if char.Level < spec.MinLevel {
		_ = ctx.Connection.SendCallback("onNpcMsg", 199, fmt.Sprintf("Cần đạt cấp %d trở lên để vào %s.", spec.MinLevel, spec.Name))
		return true, nil
	}

	if h.itemService != nil && spec.TicketID > 0 {
		items, invErr := h.itemService.GetInventory(ctx.Context, characterID)
		if invErr != nil {
			return true, invErr
		}
		var ticketID int64
		for _, it := range items {
			if it != nil && it.TemplateID == spec.TicketID && it.StackCount > 0 {
				ticketID = it.ID
				break
			}
		}
		if ticketID <= 0 {
			_ = ctx.Connection.SendCallback("onNpcMsg", 199, fmt.Sprintf("Bạn cần có [%s] để vào %s (nhận tại Sứ Giả Mở Phụ Bản).", spec.TicketName, spec.Name))
			return true, nil
		}
		if updated, deleted, consumeErr := h.itemService.ConsumeItemStackByID(ctx.Context, characterID, ticketID, 1); consumeErr == nil && ctx.Connection != nil {
			if deleted {
				_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(ticketID), float64(0))
			} else if updated != nil {
				_ = ctx.Connection.SendCallback("onUpChaSlotStackNum", float64(ticketID), float64(updated.StackCount), float64(updated.CalculateSID()))
			}
		}
	}

	if err := h.teleportToMap(ctx, characterID, spec.TargetMap); err != nil {
		return true, err
	}
	return true, nil
}

func (h *Handler) handleCorridorBattleScript(ctx *rtmp.RPCContext, characterID int64, npcID int) error {
	if npcID < 2301 || npcID > 2308 {
		npcID = 2301
	}
	_, _, err := h.startNPCBattle(ctx, characterID, npcID, corridorFallbackCreatures)
	return err
}

func (h *Handler) handleCorridorExploreMoreScript(ctx *rtmp.RPCContext, characterID int64, npcID int) error {
	targetMap := 79
	if npcID >= 2293 && npcID <= 2299 {
		targetMap = 80 + (npcID - 2293)
	}
	return h.teleportToMap(ctx, characterID, targetMap)
}

func parseTrailingNPCID(funcID, prefix string, fallback int) int {
	idStr := strings.TrimPrefix(funcID, prefix)
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		return fallback
	}
	return id
}
