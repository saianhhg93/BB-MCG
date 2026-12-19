// Sứ Giả Đôi Cánh (NPC 1571 at Quyến Cố Thành, map 30) menu, shop, light-wing bag exchange, and guide.
package npc

import (
	"fmt"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	wingEnvoyNPCID           = 1571
	wingEnvoyShopID          = 87
	wingFragmentItemID       = 2843
	wingFragmentExchangeCost = 10
	wingLightBagItemID       = 3859
)

const wingEnvoyGuideText = "Hệ thống Đôi Cánh (yêu cầu cấp 70+):\n" +
	"1. Chế tạo & nâng cấp: Dung hợp 5 cánh cùng phẩm chất để lên bậc mới, đục lỗ bằng Lông Vũ Kim Cương, thăng tinh bằng Lông Vũ Thăng Tinh.\n" +
	"2. Khảm nạm Lông Vũ: Lắp, thăng cấp và dung hợp Lông Vũ để gia tăng chỉ số nhân vật và thú cưng.\n" +
	"3. Đổi Túi Quà Cánh Ánh Sáng: Dùng 10 Mảnh Ghép Cánh đổi 1 Túi Quà Cánh Ánh Sáng Trắng.\n" +
	"4. Cửa hàng Cánh: Mua cánh cơ bản, Lông Vũ và nguyên liệu nâng cấp."

func (h *Handler) sendWingEnvoyMenu(ctx *rtmp.RPCContext) {
	npcName := "Sứ Giả Đôi Cánh"
	content := "Đôi cánh sẽ giúp các ngươi thêm mạnh mẽ và lộng lẫy"
	if h.gameData != nil {
		if npc := h.gameData.GetNPC(wingEnvoyNPCID); npc != nil {
			if npc.Name != "" {
				npcName = npc.Name
			}
			if npc.OnServiceText != "" {
				content = npc.OnServiceText
			}
		}
	}
	options := []map[string]interface{}{
		{"label": "Tiến hành chế tạo cánh (Lông Vũ) >", "func": "wing_craft_panel"},
		{"label": "Mua vật phẩm liên quan đến cánh... >", "func": "wing_open_shop"},
		{"label": "Đổi Túi Quà Cánh Ánh Sáng", "func": "wing_exchange_light_bag"},
		{"label": "Tìm hiểu về cánh", "func": "wing_info"},
	}
	if err := ctx.Connection.SendCallbackSync("onList", wingEnvoyNPCID, npcName, content, options); err != nil {
		h.logger.Error("Failed to send wing envoy menu", zap.Error(err))
	}
}

func (h *Handler) handleWingEnvoyScript(ctx *rtmp.RPCContext, characterID int64, funcID string) bool {
	switch funcID {
	case "wing_envoy_menu":
		h.sendWingEnvoyMenu(ctx)
		return true
	case "wing_craft_panel":
		if err := ctx.Connection.SendCallbackSync("showWingFunc"); err != nil {
			h.logger.Error("Failed to send showWingFunc callback", zap.Error(err))
		}
		return true
	case "wing_open_shop":
		if err := sendDirectNPCShop(ctx, h.gameData, wingEnvoyShopID); err != nil {
			h.logger.Error("Failed to open wing shop", zap.Error(err))
		}
		return true
	case "wing_exchange_light_bag":
		h.exchangeWingLightBag(ctx, characterID)
		return true
	case "wing_info":
		back := []map[string]interface{}{
			{"label": "Quay lại", "func": "wing_envoy_menu"},
		}
		if err := ctx.Connection.SendCallbackSync("onList", wingEnvoyNPCID, "Tìm hiểu về cánh", wingEnvoyGuideText, back); err != nil {
			h.logger.Error("Failed to send wing guide", zap.Error(err))
		}
		return true
	default:
		return false
	}
}

func (h *Handler) exchangeWingLightBag(ctx *rtmp.RPCContext, characterID int64) {
	if h.itemService == nil {
		_ = ctx.Connection.SendCallback("onNpcMsg", wingEnvoyNPCID, "Hệ thống vật phẩm tạm thời không khả dụng.")
		return
	}
	consumed, err := h.itemService.ConsumeItemsByTemplateID(ctx.Context, characterID, wingFragmentItemID, wingFragmentExchangeCost)
	if err != nil {
		h.logger.Error("Failed to consume wing fragments", zap.Int64("character_id", characterID), zap.Error(err))
		_ = ctx.Connection.SendCallback("onNpcMsg", wingEnvoyNPCID, "Không thể kiểm tra Mảnh Ghép Cánh.")
		return
	}
	if !consumed {
		_ = ctx.Connection.SendCallback("onNpcMsg", wingEnvoyNPCID, fmt.Sprintf("Cần %d Mảnh Ghép Cánh để đổi Túi Quà Cánh Ánh Sáng.", wingFragmentExchangeCost))
		return
	}
	addedItem, err := h.itemService.AddItemToSlot(ctx.Context, characterID, wingLightBagItemID, domainitem.ItemTypeMaterial, 1, false, domainitem.SlotTypeBag)
	if err != nil {
		h.logger.Error("Failed to grant light wing bag", zap.Int64("character_id", characterID), zap.Error(err))
		_ = ctx.Connection.SendCallback("onNpcMsg", wingEnvoyNPCID, "Túi đồ đã đầy hoặc không thể nhận Túi Quà Cánh Ánh Sáng.")
		return
	}
	if addedItem != nil {
		_ = ctx.Connection.SendCallback("onAddItem", addedItem.ToDTO())
	}
	_ = ctx.Connection.SendCallback("onNpcMsg", wingEnvoyNPCID, "Đổi thành công 1 Túi Quà Cánh Ánh Sáng Trắng!")
}
