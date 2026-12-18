// Open-sourced by BaoLT

// PRS chip collect and swap RPC actions with full currency, chip bag, reward, and panel sync callbacks.
package prs

import (
	appprs "mcgame-server/internal/application/prs"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) FreeCollect(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	res, err := h.service.FreeCollect(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("freePRSCollect failed", zap.Int64("char_id", charID), zap.Error(err))
		h.pushError(ctx, err)
		return nil, nil
	}
	h.pushCollectResult(ctx, charID, res)
	return nil, nil
}

func (h *Handler) GoldCollect(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	res, err := h.service.GoldCollect(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("goldPRSCollect failed", zap.Int64("char_id", charID), zap.Error(err))
		h.pushError(ctx, err)
		return nil, nil
	}
	h.pushCollectResult(ctx, charID, res)
	return nil, nil
}

func (h *Handler) GoldCollectThree(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	res, err := h.service.GoldCollectThree(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("goldPRSCollectThree failed", zap.Int64("char_id", charID), zap.Error(err))
		h.pushError(ctx, err)
		return nil, nil
	}
	h.pushCollectResult(ctx, charID, res)
	return nil, nil
}

func (h *Handler) SwapChip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	state, rewards, err := h.service.SwapChip(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("swapPRSChip failed", zap.Int64("char_id", charID), zap.Error(err))
		h.pushError(ctx, err)
		return nil, nil
	}
	h.pushChipSwap(ctx, state, rewards)
	return nil, nil
}

func (h *Handler) SwapChipTimes(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	state, rewards, err := h.service.SwapChipTimes(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("swapPRSChipTimes failed", zap.Int64("char_id", charID), zap.Error(err))
		h.pushError(ctx, err)
		return nil, nil
	}
	h.pushChipSwap(ctx, state, rewards)
	return nil, nil
}

func (h *Handler) pushCollectResult(ctx *rtmp.RPCContext, charID int64, res *appprs.CollectResult) {
	upp := make(map[string]interface{})
	if res.GoldSpent > 0 {
		h.pushMinusCurrency(ctx, charID, "gold", res.GoldSpent, res.GoldAfter)
		upp["gold"] = res.GoldAfter
	}
	if res.WaterSpent > 0 {
		h.pushMinusCurrency(ctx, charID, "realSoulWater", int64(res.WaterSpent), int64(res.WaterAfter))
		upp["realSoulWater"] = res.WaterAfter
	}
	if res.StoneGained > 0 {
		h.pushAddCurrency(ctx, charID, "realSoulStone", int64(res.StoneGained), int64(res.StoneAfter))
		upp["realSoulStone"] = res.StoneAfter
	}
	if res.CrystalGained > 0 {
		h.pushAddCurrency(ctx, charID, "realSoulCrystal", int64(res.CrystalGained), int64(res.CrystalAfter))
		upp["realSoulCrystal"] = res.CrystalAfter
	}
	h.pushUPP(ctx, upp)
	h.push(ctx, "updatePRSChipBag", res.State.ChipBagWire())
	h.push(ctx, "updatePRSPanel", res.State.Wire())
	h.pushChipRewards(ctx, res.Rewards)
}

func (h *Handler) pushChipSwap(ctx *rtmp.RPCContext, state *appprs.State, rewards []appprs.ChipReward) {
	h.push(ctx, "updatePRSExcBag", state.ExcBagWire())
	h.push(ctx, "updatePRSChipBag", state.ChipBagWire())
	h.push(ctx, "updatePRSPanel", state.Wire())
	h.pushChipRewards(ctx, rewards)
}

func (h *Handler) pushChipRewards(ctx *rtmp.RPCContext, rewards []appprs.ChipReward) {
	for _, r := range rewards {
		h.push(ctx, "onGetPRSChip", map[string]interface{}{"t": r.TableID, "id": r.ID, "num": r.Num})
	}
}
