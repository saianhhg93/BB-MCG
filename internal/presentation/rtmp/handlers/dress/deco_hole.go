// Open-sourced by BaoLT

// addDecoHoleLevel handler — upgrades a decoration hole to the next level.
// Request: [position:int] — hole position (1-4).
// Reply: _result = full decoInfo map (position -> hole row), same shape as cData.decoInfo.
// Spends Bi Ngan (cost_num) and Ngan Phieu (cost_sil). On max level, a failed roll or a refusal the current state is
// returned, because both clients rebuild the panel from the reply.
// Security: position validated server-side against [1,4] enum; charID from session (never payload).
package dress

import (
	"errors"

	"go.uber.org/zap"

	appdress "mcgame-server/internal/application/dress"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) AddDecoHoleLevel(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok {
		return nil, nil
	}

	if len(args) < 1 {
		h.logger.Warn("addDecoHoleLevel: missing position arg", zap.Int64("character_id", charID))
		return nil, nil
	}
	position, posOk := toInt64(args[0])
	if !posOk || position < 1 || position > 4 {
		h.logger.Warn("addDecoHoleLevel: invalid position", zap.Int64("character_id", charID), zap.Any("arg", args[0]))
		return nil, nil
	}

	if h.decoHoleService == nil {
		return nil, nil
	}

	result, err := h.decoHoleService.AddDecoHoleLevel(ctx.Context, charID, int(position))
	return h.settleDecoUpgrade(ctx, charID, int(position), result, err), nil
}

func decoUpgradeRefusal(err error) string {
	switch {
	case errors.Is(err, appdress.ErrDecoHoleInsufficientSil):
		return "Bí ngân không đủ để cường hóa Hồn Khí."
	case errors.Is(err, appdress.ErrDecoHoleInsufficientMoneyBind):
		return "Ngân phiếu không đủ để cường hóa Hồn Khí."
	}
	return "Không thể cường hóa Hồn Khí, hãy thử lại."
}

func (h *Handler) settleDecoUpgrade(ctx *rtmp.RPCContext, charID int64, position int, result *appdress.DecoHoleLevelResult, err error) interface{} {
	if err != nil {
		h.logger.Warn("deco hole upgrade refused", zap.Int64("character_id", charID), zap.Int("position", position), zap.Error(err))
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", decoUpgradeRefusal(err))
		}
		state, loadErr := h.decoHoleService.GetDecoHoleState(ctx.Context, charID)
		if loadErr != nil {
			return nil
		}
		return appdress.DecoHoleStateToWire(charID, state)
	}
	if ctx.Connection != nil {
		if result.SpentDecoSilver > 0 {
			_ = ctx.Connection.SendCallback("onAddMoney", float64(charID), "decoSilver", float64(-result.SpentDecoSilver), float64(result.DecoSilverAfter))
		}
		if result.SpentMoneyBind > 0 {
			_ = ctx.Connection.SendCallback("onAddMoney", float64(charID), "moneyBind", float64(-result.SpentMoneyBind), float64(result.MoneyBindAfter))
		}
	}
	h.pushStatRefresh(ctx, charID)
	return h.broadcastUpgradedDeco(ctx, charID, position, result.State)
}
