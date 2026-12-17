// RTMP handlers for Brotherhood creation (beginBrother) and title customization (updateBrotherTitle).
package social

import (
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) BeginBrother(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil {
		return nil, nil
	}
	memberIDs, char, opErr := h.socialService.BeginBrother(ctx.Context, charID)
	if opErr != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onFailToBecomeBrother", charID)
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Kết bái thất bại: cần là đội trưởng tổ đội >= 2 người chưa kết bái và đủ bạc.")
		}
		return nil, nil
	}
	if char != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"moneyBind": char.MoneyBind,
			"money":     char.Money,
		})
	}
	for _, mid := range memberIDs {
		if h.rtmpServer != nil {
			_ = h.rtmpServer.BroadcastToCharacter(mid, "onSystemSay", "Chúc mừng chư vị đã kết nghĩa kim lan thành công!")
		}
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSetBrotherTitle")
	}
	return nil, nil
}

func (h *Handler) UpdateBrotherTitle(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil || len(args) < 1 {
		return nil, nil
	}
	title, ok := args[0].(string)
	if !ok {
		return nil, nil
	}
	memberIDs, cleanTitle, char, opErr := h.socialService.UpdateBrotherTitle(ctx.Context, charID, title)
	if opErr != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Đổi danh hiệu kết bái thất bại (cần 300 vàng và danh hiệu hợp lệ).")
		}
		return nil, nil
	}
	if char != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"gold": char.Gold,
		})
	}
	for _, mid := range memberIDs {
		payload := map[string]interface{}{
			"cid":    mid,
			"tname":  cleanTitle,
			"enable": true,
		}
		if h.rtmpServer != nil {
			_ = h.rtmpServer.BroadcastToCharacter(mid, "onBrotherTitleUpdate", payload)
		} else if mid == charID && ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onBrotherTitleUpdate", payload)
		}
	}
	return nil, nil
}

func socialInt64Arg(raw interface{}) (int64, bool) {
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

func socialIntArg(raw interface{}) (int, bool) {
	n, ok := socialInt64Arg(raw)
	return int(n), ok
}

func socialBoolArg(raw interface{}) bool {
	switch v := raw.(type) {
	case bool:
		return v
	case int:
		return v != 0
	case float64:
		return v != 0
	case string:
		return v == "true" || v == "1"
	default:
		return false
	}
}
