// FIX_86 Part C: New Year Envoy (NPC 243, map 9) menu, rules, shop routing, and reward callbacks.
package npc

import (
	"fmt"
	"strconv"

	appfestival "mcgame-server/internal/application/festival"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) tryHandleTetEnvoyClick(ctx *rtmp.RPCContext, characterID int64, npcID int) bool {
	if npcID != appfestival.TetEnvoyNPCID || h.festivalService == nil || !h.festivalService.IsEventOpen() {
		return false
	}
	h.sendTetEnvoyMenu(ctx, characterID)
	return true
}

func (h *Handler) sendTetEnvoyMenu(ctx *rtmp.RPCContext, characterID int64) {
	npcName := "Sứ Giả Năm Mới"
	content := "Năm mới vui vẻ, phát tài! Chúc bạn một năm an khang thịnh vượng."
	if h.gameData != nil {
		if npc := h.gameData.GetNPC(appfestival.TetEnvoyNPCID); npc != nil {
			if npc.Name != "" {
				npcName = npc.Name
			}
			if npc.OnServiceText != "" {
				content = npc.OnServiceText
			}
		}
	}
	cfg := appfestival.DefaultTetConfig()
	if h.festivalService != nil {
		cfg = h.festivalService.Config()
	}
	options := make([]map[string]interface{}, 0, 8)
	if h.festivalService != nil && h.festivalService.IsLuckyMoneyOpen() {
		options = append(options, map[string]interface{}{"label": "Nhận lì xì năm mới", "func": "tet_lucky_money"})
	}
	options = append(options,
		map[string]interface{}{"label": "Đổi 2 chữ (Mới + Năm)", "func": "tet_exchange_2"},
		map[string]interface{}{"label": "Đổi 3 chữ (Mới + Năm + Vui)", "func": "tet_exchange_3"},
		map[string]interface{}{"label": "Đổi 4 chữ (Mới + Năm + Vui + Vẻ)", "func": "tet_exchange_4"},
		map[string]interface{}{"label": fmt.Sprintf("Nộp %d Kẹo Ngưu Ngưu", cfg.CandySubmitCost), "func": "tet_submit_candy"},
		map[string]interface{}{"label": "Thể lệ", "func": "tet_rules"},
		map[string]interface{}{"label": "Cửa hàng", "func": "tet_open_shop"},
	)
	if h.buildNPCInteractionData(ctx.Context, characterID, appfestival.TetEnvoyNPCID).hasQuest {
		options = append(options, map[string]interface{}{
			"label": "Nhiệm vụ liên quan",
			"func":  npcInteractionFuncID(appfestival.TetEnvoyNPCID),
		})
	}
	if err := ctx.Connection.SendCallbackSync("onList", appfestival.TetEnvoyNPCID, npcName, content, options); err != nil {
		h.logger.Error("Failed to send Tet envoy menu", zap.Error(err))
	}
}

func (h *Handler) handleTetEnvoyScript(ctx *rtmp.RPCContext, characterID int64, funcID string) bool {
	switch funcID {
	case "tet_envoy_menu":
		if h.festivalService == nil || !h.festivalService.IsEventOpen() {
			_ = ctx.Connection.SendCallback("onNpcMsg", appfestival.TetEnvoyNPCID, "Sự kiện Tết hiện chưa mở.")
			return true
		}
		h.sendTetEnvoyMenu(ctx, characterID)
		return true
	case "tet_open_shop":
		if err := sendDirectNPCShop(ctx, h.gameData, appfestival.TetEnvoyShopID); err != nil {
			h.logger.Error("Failed to open Tet envoy shop", zap.Error(err))
		}
		return true
	case "tet_rules":
		if h.festivalService == nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", appfestival.TetEnvoyNPCID, "Sự kiện Tết hiện chưa mở.")
			return true
		}
		back := []map[string]interface{}{{"label": "Quay lại", "func": "tet_envoy_menu"}}
		if err := ctx.Connection.SendCallbackSync("onList", appfestival.TetEnvoyNPCID, "Thể lệ sự kiện Tết", h.festivalService.BuildRulesText(), back); err != nil {
			h.logger.Error("Failed to send Tet rules", zap.Error(err))
		}
		return true
	case "tet_lucky_money", "tet_exchange_2", "tet_exchange_3", "tet_exchange_4", "tet_submit_candy":
		h.execTetClaimScript(ctx, characterID, funcID)
		return true
	default:
		return false
	}
}

func (h *Handler) execTetClaimScript(ctx *rtmp.RPCContext, characterID int64, funcID string) {
	if h.festivalService == nil {
		_ = ctx.Connection.SendCallback("onNpcMsg", appfestival.TetEnvoyNPCID, "Sự kiện Tết hiện chưa mở.")
		return
	}
	mapID := 0
	if ctx != nil && ctx.Connection != nil {
		mapID, _ = ctx.Connection.GetSceneInfo()
	}
	var (
		res *appfestival.ClaimResult
		err error
	)
	switch funcID {
	case "tet_lucky_money":
		res, err = h.festivalService.ClaimLuckyMoney(ctx.Context, characterID, mapID)
	case "tet_exchange_2":
		res, err = h.festivalService.ExchangeWords(ctx.Context, characterID, mapID, 2)
	case "tet_exchange_3":
		res, err = h.festivalService.ExchangeWords(ctx.Context, characterID, mapID, 3)
	case "tet_exchange_4":
		res, err = h.festivalService.ExchangeWords(ctx.Context, characterID, mapID, 4)
	case "tet_submit_candy":
		res, err = h.festivalService.SubmitCandy(ctx.Context, characterID, mapID)
	}
	if err != nil {
		if rollbackLedger := appfestival.ExtractRollbackLedger(err); rollbackLedger != nil && h.itemService != nil && ctx != nil && ctx.Connection != nil {
			rtmputils.SendLedger(ctx.Connection, rollbackLedger, h.itemService.BuildClientItemDTO)
		}
		_ = ctx.Connection.SendCallback("onNpcMsg", appfestival.TetEnvoyNPCID, appfestival.UserMessage(err))
		return
	}
	h.sendTetRewardCallbacks(ctx, characterID, res)
}

func (h *Handler) sendTetRewardCallbacks(ctx *rtmp.RPCContext, characterID int64, res *appfestival.ClaimResult) {
	if res == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	if res.Ledger != nil && h.itemService != nil {
		rtmputils.SendLedger(ctx.Connection, res.Ledger, h.itemService.BuildClientItemDTO)
	}
	if res.CurrencyDelta > 0 && res.Char != nil {
		_ = ctx.Connection.SendCallback("onAddMoney", float64(characterID), res.CurrencyKey, float64(res.CurrencyDelta), float64(res.CurrencyTotal))
	}
	if (res.ExpGained > 0 || res.CurrencyDelta > 0) && res.Char != nil {
		if h.itemService != nil {
			h.itemService.ApplyCharacterElementState(ctx.Context, res.Char)
			h.itemService.ApplyCharacterMakerSetState(ctx.Context, res.Char)
			bonuses := h.itemService.AggregateEquipmentStats(ctx.Context, characterID)
			rtmputils.SendExpAndLevelUpCallbacksWithEquipment(ctx.Connection, res.Char, res.ExpGained, res.LeveledUp, &bonuses)
		} else {
			rtmputils.SendExpAndLevelUpCallbacks(ctx.Connection, res.Char, res.ExpGained, res.LeveledUp)
		}
		if res.LeveledUp && h.eventBus != nil {
			h.eventBus.EmitLevelUp(ctx.Context, res.Char.ID, res.OldLevel, res.Char.Level)
		}
	}
	if res.Pet != nil {
		sendTetPetRewardCallbacks(ctx.Connection, res.Pet, res.PetLeveledUp)
	}
	if res.Message != "" {
		_ = ctx.Connection.SendCallback("onNpcMsg", appfestival.TetEnvoyNPCID, res.Message)
	}
	if h.itemService != nil {
		rtmputils.CheckBagCapacityWarning(ctx.Context, ctx.Connection, h.itemService, characterID)
	}
}

func sendTetPetRewardCallbacks(conn *rtmp.Connection, pet *domainpet.Pet, leveledUp bool) {
	if conn == nil || pet == nil {
		return
	}
	_ = conn.SendCallback("onUpdatePet", float64(pet.ID), "exp", strconv.FormatInt(pet.ClientExperience(), 10))
	if leveledUp {
		_ = conn.SendCallback("onUpdatePet", float64(pet.ID), "level", strconv.Itoa(pet.Level))
		rtmputils.SendPetSoulSlots(conn, pet)
	}
	petDTO := pet.ToDTO()
	data, ok := petDTO["data"].(map[string]interface{})
	if !ok {
		return
	}
	prop, ok := data["property"]
	if !ok {
		return
	}
	_ = conn.SendCallback("onRefreshPetProp", map[string]interface{}{
		"id": pet.ID,
		"s":  prop,
	})
}
