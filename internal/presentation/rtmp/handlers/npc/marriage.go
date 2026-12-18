// Marriage NPC (852 Nguyet Lao, 1281 Quan Ly Le Duong, 1282 Nhan Vien Dich Chuyen) click and script handlers.
package npc

import (
	"fmt"
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) tryHandleMarriageNPCClick(ctx *rtmp.RPCContext, _ int64, npcID int) (bool, error) {
	switch npcID {
	case 852:
		options := []map[string]interface{}{
			{"label": "Nhiệm vụ và tương tác", "func": npcInteractionFuncID(npcID)},
			{"label": "Nâng cấp nhẫn cưới", "func": "marriage_upgrade_ring"},
			{"label": "Ly hôn", "func": "marriage_divorce"},
		}
		_ = ctx.Connection.SendCallbackSync("onList", npcID, "Nguyệt Lão", "Chào mừng đến gặp Nguyệt Lão. Ngươi cần giúp gì?", options)
		return true, nil
	case 1281:
		options := []map[string]interface{}{
			{"label": "Đặt / Xem lễ đường", "func": "marriage_open_book_list"},
			{"label": "Bắt đầu nghi lễ trao nhẫn", "func": "marriage_start_ceremony"},
		}
		_ = ctx.Connection.SendCallbackSync("onList", npcID, "Quản Lý Lễ Đường", "Chào mừng đến Lễ Đường! Ngươi muốn làm gì?", options)
		return true, nil
	case 1282:
		options := []map[string]interface{}{
			{"label": "Bắt đầu nghi lễ trao nhẫn", "func": "marriage_start_ceremony"},
			{"label": "Rời khỏi lễ đường", "func": "marriage_leave_hall"},
		}
		_ = ctx.Connection.SendCallbackSync("onList", npcID, "Nhân Viên Lễ Đường", "Bạn có muốn bắt đầu nghi lễ trao nhẫn hoặc rời lễ đường?", options)
		return true, nil
	default:
		return false, nil
	}
}

func (h *Handler) handleMarriageScriptAction(ctx *rtmp.RPCContext, characterID int64, funcID string) (bool, error) {
	switch funcID {
	case "marriage_upgrade_ring":
		if h.marriageService == nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", 852, "Hệ thống kết hôn chưa sẵn sàng.")
			return true, nil
		}
		newTier, char, err := h.marriageService.UpgradeRingWithCost(ctx.Context, characterID)
		if err != nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", 852, "Không thể nâng cấp nhẫn cưới (cần đã kết hôn, chưa đạt tối đa và đủ Bạc).")
			return true, nil
		}
		if char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
				"moneyBind": char.MoneyBind,
				"money":     char.Money,
			})
		}
		_ = ctx.Connection.SendCallback("onNpcMsg", 852, fmt.Sprintf("Nâng cấp nhẫn cưới thành công lên cấp %d!", newTier))
		return true, nil

	case "marriage_divorce":
		if h.marriageService == nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", 852, "Hệ thống kết hôn chưa sẵn sàng.")
			return true, nil
		}
		ok, err := h.marriageService.Divorce(ctx.Context, characterID)
		if err != nil || !ok {
			_ = ctx.Connection.SendCallback("onNpcMsg", 852, "Ngươi hiện chưa kết hôn hoặc không thể ly hôn.")
			return true, nil
		}
		_ = ctx.Connection.SendCallback("onNpcMsg", 852, "Đã hoàn tất thủ tục ly hôn.")
		return true, nil

	case "marriage_open_book_list":
		if h.marriageService == nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", 1281, "Hệ thống lễ đường chưa sẵn sàng.")
			return true, nil
		}
		list, err := h.marriageService.ListWeddingBookings(ctx.Context)
		if err != nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", 1281, "Không thể tải danh sách lễ đường.")
			return true, nil
		}
		_ = ctx.Connection.SendCallback("onInitBookList", list)
		return true, nil

	case "marriage_start_ceremony":
		if h.marriageService == nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", 1281, "Hệ thống lễ đường chưa sẵn sàng.")
			return true, nil
		}
		partnerID, charIsMale, _, err := h.marriageService.StartRingCeremony(ctx.Context, characterID)
		if err != nil {
			_ = ctx.Connection.SendCallback("onNpcMsg", 1281, "Chỉ tân lang / tân nương đã kết hôn mới có thể bắt đầu nghi lễ trao nhẫn.")
			return true, nil
		}
		if charIsMale {
			_ = ctx.Connection.SendCallback("onChangeRingMale")
		} else {
			_ = ctx.Connection.SendCallback("onChangeRingFemale")
		}
		if h.rtmpServer != nil && partnerID > 0 {
			if pConn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(partnerID, 10)); pConn != nil {
				if charIsMale {
					_ = pConn.SendCallback("onChangeRingFemale")
				} else {
					_ = pConn.SendCallback("onChangeRingMale")
				}
			}
		}
		return true, nil

	case "marriage_leave_hall":
		if err := h.teleportToMap(ctx, characterID, 9); err != nil {
			return true, err
		}
		return true, nil

	default:
		return false, nil
	}
}
