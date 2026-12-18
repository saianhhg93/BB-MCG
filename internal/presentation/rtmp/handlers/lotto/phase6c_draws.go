// RTMP handlers for fLotteryByClient, lotteryByClient, luckDrawByClient, result boasts, and getDialkey.
package lotto

import (
	applotto "mcgame-server/internal/application/lotto"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) registerPhase6CDraws(d *rtmp.RPCDispatcher) {
	d.Register("fLotteryByClient", h.fLotteryByClient)
	d.Register("lotteryByClient", h.lotteryByClient)
	d.Register("luckDrawByClient", h.luckDrawByClient)
	d.Register("lotteryResultBoast", h.lotteryResultBoast)
	d.Register("luckDrawResultBoast", h.luckDrawResultBoast)
	d.Register("getDialkey", h.getDialkey)
	d.Register("getLotteryData", h.getLotteryData)
	d.Register("getLuckDrawData", h.getLuckDrawData)
	d.Register("getFLottData", h.getFLottData)
}

func (h *Handler) fLotteryByClient(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	res, char, bag := h.service.FLotteryDraw(ctx.Context, charID)
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	if bag != nil {
		_ = ctx.Connection.SendCallback("updateLotteryBag", bag)
	}
	return res, nil
}

func (h *Handler) lotteryByClient(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	drawType, num := 0, 1
	if len(args) > 0 {
		if m, ok := args[0].(map[string]interface{}); ok {
			if n, err := parseIntArg(m["type"]); err == nil {
				drawType = n
			}
			if n, err := parseIntArg(m["num"]); err == nil {
				num = n
			}
		}
	}
	res, char, bag := h.service.LotteryDraw(ctx.Context, charID, drawType, num)
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	if bag != nil {
		_ = ctx.Connection.SendCallback("updateLotteryBag", bag)
	}
	return res, nil
}

func (h *Handler) luckDrawByClient(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	drawType, num := 1, 1
	if len(args) > 0 {
		if m, ok := args[0].(map[string]interface{}); ok {
			if n, err := parseIntArg(m["type"]); err == nil {
				drawType = n
			}
			if n, err := parseIntArg(m["num"]); err == nil {
				num = n
			}
		}
	}
	res, char, bag := h.service.LuckDraw(ctx.Context, charID, drawType, num)
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	if bag != nil {
		_ = ctx.Connection.SendCallback("updateLuckDrawBag", bag)
	}
	return res, nil
}

func (h *Handler) lotteryResultBoast(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	boastType := 1
	if len(args) > 0 {
		if n, err := parseIntArg(args[0]); err == nil {
			boastType = n
		}
	}
	if info := h.service.GetLastBoast(ctx.Context, charID, applotto.BagLottery); info != nil {
		_ = ctx.Connection.SendCallback("lotteryBlueMsg", map[string]interface{}{"type": boastType, "info": info})
	}
	return nil, nil
}

func (h *Handler) luckDrawResultBoast(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	if info := h.service.GetLastBoast(ctx.Context, charID, applotto.BagLuckDraw); info != nil {
		_ = ctx.Connection.SendCallback("luckDrawBlueMsg", map[string]interface{}{"info": info})
	}
	return nil, nil
}

func (h *Handler) getDialkey(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	res := h.service.GetDialKey(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("onGetDialkey", res)
	return res, nil
}

func (h *Handler) getLotteryData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return []interface{}{}, nil
	}
	bag, err := h.service.GetBag(ctx.Context, charID, applotto.BagLottery)
	if err != nil {
		return []interface{}{}, nil
	}
	_ = ctx.Connection.SendCallback("updateLotteryBag", bag)
	return bag, nil
}

func (h *Handler) getLuckDrawData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return []interface{}{}, nil
	}
	bag, err := h.service.GetBag(ctx.Context, charID, applotto.BagLuckDraw)
	if err != nil {
		return []interface{}{}, nil
	}
	_ = ctx.Connection.SendCallback("updateLuckDrawBag", bag)
	return bag, nil
}

func (h *Handler) getFLottData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok || h.service == nil {
		return map[string]interface{}{}, nil
	}
	return h.service.GetFLottData(ctx.Context, charID), nil
}
