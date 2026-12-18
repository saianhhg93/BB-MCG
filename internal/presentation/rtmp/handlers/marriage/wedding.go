// RTMP handlers for wedding hall bookings (bookWeddingHall/cancelWeddingHall/enterWeddingHall) and confession proposals.
package marriage

import (
	"fmt"
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"
)

func marriageInt64(raw interface{}) (int64, bool) {
	switch v := raw.(type) {
	case int:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		return int64(v), true
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		return n, err == nil
	default:
		return 0, false
	}
}

func marriageInt(raw interface{}) (int, bool) {
	n, ok := marriageInt64(raw)
	return int(n), ok
}

func (h *Handler) BookWeddingHall(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseMarriageCharID(ctx)
	if err != nil || len(args) < 1 {
		return nil, nil
	}
	req, ok := args[0].(map[string]interface{})
	if !ok || req == nil {
		return nil, nil
	}
	lineID, _ := marriageInt(req["line"])
	hour, _ := marriageInt(req["hour"])
	minute, _ := marriageInt(req["minute"])
	flag, _ := marriageInt(req["flag"])

	list, sysEvent, char, opErr := h.service.BookWeddingHall(ctx.Context, charID, lineID, hour, minute, flag)
	if opErr != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Đặt lễ đường thất bại: cần đã kết hôn và đủ bạc.")
		}
		return nil, nil
	}
	if char != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"moneyBind": char.MoneyBind,
			"money":     char.Money,
		})
		_ = ctx.Connection.SendCallback("onInitBookList", list)
	}
	if h.rtmpServer != nil && sysEvent != nil {
		h.rtmpServer.BroadcastToAll("onSysEvent", sysEvent)
	}
	return nil, nil
}

func (h *Handler) CancelWeddingHall(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := parseMarriageCharID(ctx)
	if err != nil {
		return nil, nil
	}
	list, cancelled, opErr := h.service.CancelWeddingHall(ctx.Context, charID)
	if opErr != nil {
		return nil, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onInitBookList", list)
		if cancelled {
			_ = ctx.Connection.SendCallback("onSystemSay", "Đã hủy lịch đặt lễ đường thành công.")
		}
	}
	return nil, nil
}

func (h *Handler) EnterWeddingHall(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseMarriageCharID(ctx)
	if err != nil || len(args) < 1 {
		return nil, nil
	}
	hostCID, ok := marriageInt64(args[0])
	if !ok {
		return nil, nil
	}
	mapID, opErr := h.service.EnterWeddingHall(ctx.Context, charID, hostCID)
	if opErr != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể vào lễ đường (chưa đặt hoặc thiếu thiệp mời).")
		}
		return nil, nil
	}
	if h.transporter != nil {
		h.transporter(charID, mapID, 500, 500)
	}
	return nil, nil
}

func (h *Handler) ChangeRing(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := parseMarriageCharID(ctx)
	if err != nil {
		return nil, nil
	}
	bothConfirmed, partnerID, ringType, opErr := h.service.ConfirmChangeRing(ctx.Context, charID)
	if opErr != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bạn chưa kết hôn hoặc không thể thực hiện nghi lễ trao nhẫn.")
		}
		return nil, nil
	}
	if !bothConfirmed {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemSay", "Đã xác nhận trao nhẫn, đang chờ bạn đời đồng ý.")
		}
		if h.rtmpServer != nil && partnerID > 0 {
			if pConn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(partnerID, 10)); pConn != nil {
				_ = pConn.SendCallback("onSystemSay", "Bạn đời đã xác nhận trao nhẫn cưới.")
			}
		}
		return nil, nil
	}
	flyPayload := map[string]interface{}{"id": ringType}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onBeginWeddingFly", flyPayload)
		_ = ctx.Connection.SendCallback("onSystemSay", "Nghi lễ trao nhẫn đã hoàn tất!")
	}
	if h.rtmpServer != nil && partnerID > 0 {
		if pConn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(partnerID, 10)); pConn != nil {
			_ = pConn.SendCallback("onBeginWeddingFly", flyPayload)
			_ = pConn.SendCallback("onSystemSay", "Nghi lễ trao nhẫn đã hoàn tất!")
		}
	}
	return nil, nil
}

func (h *Handler) ProposalToSomeOne(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseMarriageCharID(ctx)
	if err != nil || len(args) < 1 {
		return false, nil
	}
	req, ok := args[0].(map[string]interface{})
	if !ok || req == nil {
		return false, nil
	}
	words, _ := req["words"].(string)
	targetName, _ := req["tname"].(string)
	times, _ := marriageInt(req["times"])
	if times <= 0 {
		times = 1
	}

	if opErr := h.service.ProposalToSomeOne(ctx.Context, charID, words, targetName, times); opErr != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Tỏ tình thất bại: cần Thư Tỏ Tình (4189) và nội dung hợp lệ.")
		}
		return false, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemSay", "Đã gửi lời tỏ tình thành công!")
	}
	return true, nil
}

func (h *Handler) GetMyProposals(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	targetCID, err := parseMarriageCharID(ctx)
	if err != nil {
		return map[string]interface{}{"data": map[string]interface{}{"other": []interface{}{}, "my": []interface{}{}}, "r1": 0, "r2": 0, "r3": 0, "r4": 0}, nil
	}
	if len(args) >= 1 {
		if parsed, ok := marriageInt64(args[0]); ok && parsed > 0 {
			targetCID = parsed
		}
	}
	res, opErr := h.service.GetMyProposals(ctx.Context, targetCID)
	if opErr != nil {
		return map[string]interface{}{"data": map[string]interface{}{"other": []interface{}{}, "my": []interface{}{}}, "r1": 0, "r2": 0, "r3": 0, "r4": 0}, nil
	}
	return res, nil
}

func (h *Handler) GetProposalsRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	res, opErr := h.service.GetProposalsRank(ctx.Context)
	if opErr != nil || res == nil {
		return []map[string]interface{}{}, nil
	}
	return res, nil
}

func parseMarriageCharID(ctx *rtmp.RPCContext) (int64, error) {
	if ctx == nil || ctx.Connection == nil || ctx.Connection.GetCharacterID() <= 0 {
		return 0, fmt.Errorf("character not selected")
	}
	return ctx.Connection.GetCharacterID(), nil
}
