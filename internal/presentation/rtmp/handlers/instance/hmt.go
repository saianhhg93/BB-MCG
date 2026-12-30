// Phòng Tu Luyện Ảo Ma (HMT XLS) RTMP/WebSocket handlers covering panel fetch,
// public/advanced room entry, stopping cultivation, claiming rewards, and reset.
// All RPCs in this group are in ws_notify_rpcs.go and return nil, nil while pushing
// onHMTXLSData / onHMTXLSMSG / onUPP callbacks.
package instance

import (
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) GetHMTXLSData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	var char *domainchar.Character
	if h.charRepo != nil {
		char, _ = h.charRepo.FindByID(ctx.Context, ctx.Connection.GetCharacterID())
	}
	payload := h.service.BuildHMTData(ctx.Context, char)
	_ = ctx.Connection.SendCallback("onHMTXLSData", payload)
	return nil, nil
}

func (h *Handler) EnterPubRoom(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	payload, msg := h.service.EnterHMTPubRoom(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("onHMTXLSData", payload)
	if msg != "" {
		_ = ctx.Connection.SendCallback("onHMTXLSMSG", msg)
	}
	return nil, nil
}

func (h *Handler) EndHMTXLRoom(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || h.charRepo == nil {
		return nil, nil
	}
	roomType := 1
	if len(args) >= 1 {
		if v, ok := parseInstInt(args[0]); ok {
			roomType = v
		}
	}
	char, _ := h.charRepo.FindByID(ctx.Context, ctx.Connection.GetCharacterID())
	payload := h.service.EndHMTRoom(ctx.Context, char, roomType)
	_ = ctx.Connection.SendCallback("onHMTXLSData", payload)
	_ = ctx.Connection.SendCallback("onHMTXLSMSG", "Đã kết thúc phiên tu luyện Ảo Ma Tháp.")
	return nil, nil
}

func (h *Handler) GetHMTAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	char, payload, ok := h.service.ClaimHMTAward(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("onHMTXLSData", payload)
	if ok && char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"exp": char.CumulativeExpCapped(), "moneyBind": char.MoneyBind})
		_ = ctx.Connection.SendCallback("onHMTXLSMSG", "Đã nhận phần thưởng tu luyện Ảo Ma Tháp.")
	} else if payload["awd"] != nil {
		_ = ctx.Connection.SendCallback("onHMTXLSMSG", "Chưa nhận được phần thưởng, vui lòng thử lại.")
	}
	return nil, nil
}

func (h *Handler) EnterAdvRoom(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return nil, nil
	}
	seatNum, ok := parseInstInt(args[0])
	if !ok {
		return nil, nil
	}
	char, payload, msg := h.service.EnterHMTAdvRoom(ctx.Context, ctx.Connection.GetCharacterID(), seatNum)
	_ = ctx.Connection.SendCallback("onHMTXLSData", payload)
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"expBattle": char.ExpBattle})
	}
	if msg != "" {
		_ = ctx.Connection.SendCallback("onHMTXLSMSG", msg)
	}
	return nil, nil
}

func (h *Handler) OnResetHMTProgress(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onSystemMidMsg", h.ResetTower(ctx))
	return nil, nil
}

func (h *Handler) ResetTower(ctx *rtmp.RPCContext) string {
	charID := ctx.Connection.GetCharacterID()
	res, err := h.service.ResetHMTProgress(ctx.Context, charID)
	if err != nil && h.logger != nil {
		h.logger.Error("tower progress not reset", zap.Int64("char_id", charID), zap.Error(err))
	}
	if res.OK {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": res.Gold})
	}
	return res.Message
}
