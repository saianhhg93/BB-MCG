// Stone Seal RPC action implementations. Argument order is the one of both clients; every index is 1-based.
package stoneseal

import (
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) GetData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return getDataResp(nil), nil
	}
	data, err := h.service.GetData(ctx.Context, charID)
	if err != nil {
		h.logger.Error("stoneSealGetData failed", zap.Int64("char_id", charID), zap.Error(err))
		return getDataResp(nil), nil
	}
	return getDataResp(data), nil
}

func (h *Handler) SetStone(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	equipSid, ok1 := intArg(args, 0)
	sealIndex, ok2 := intArg(args, 1)
	rowID, ok3 := int64Arg(args, 2)
	if !ok || !ok1 || !ok2 || !ok3 {
		return failResp(), nil
	}
	result, err := h.service.SetStone(ctx.Context, charID, equipSid, sealIndex, rowID, boolArg(args, 3))
	return h.finish(ctx, charID, "stoneSealSetStone", result, err), nil
}

func (h *Handler) RemoveStone(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	equipSid, ok1 := intArg(args, 0)
	sealIndex, ok2 := intArg(args, 1)
	if !ok || !ok1 || !ok2 {
		return failResp(), nil
	}
	result, err := h.service.RemoveStone(ctx.Context, charID, equipSid, sealIndex)
	return h.finish(ctx, charID, "stoneSealRemoveStone", result, err), nil
}

func (h *Handler) RemoveAllStone(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	equipSid, ok1 := intArg(args, 0)
	if !ok || !ok1 {
		return failResp(), nil
	}
	result, err := h.service.RemoveAllStone(ctx.Context, charID, equipSid)
	return h.finish(ctx, charID, "stoneSealRemoveAllStone", result, err), nil
}

func (h *Handler) SwapStone(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	equipSid, ok1 := intArg(args, 0)
	idx1, ok2 := intArg(args, 1)
	idx2, ok3 := intArg(args, 2)
	if !ok || !ok1 || !ok2 || !ok3 {
		return failResp(), nil
	}
	result, err := h.service.SwapStone(ctx.Context, charID, equipSid, idx1, idx2)
	return h.finish(ctx, charID, "stoneSealSwapStone", result, err), nil
}

func (h *Handler) Bore(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	equipSid, ok1 := intArg(args, 0)
	sealIndex, ok2 := intArg(args, 1)
	payMode, ok3 := intArg(args, 2)
	materialItemID, _ := int64Arg(args, 3)
	if !ok || !ok1 || !ok2 || !ok3 {
		return failResp(), nil
	}
	result, err := h.service.Bore(ctx.Context, charID, equipSid, sealIndex, payMode, materialItemID)
	return h.finish(ctx, charID, "stoneSealBore", result, err), nil
}

func (h *Handler) Succinct(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	equipSid, ok1 := intArg(args, 0)
	payMode, ok2 := intArg(args, 1)
	if !ok || !ok1 || !ok2 {
		return failResp(), nil
	}
	result, err := h.service.Succinct(ctx.Context, charID, equipSid, payMode)
	return h.finish(ctx, charID, "stoneSealSuccinct", result, err), nil
}
