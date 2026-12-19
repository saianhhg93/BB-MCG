// Open-sourced by BaoLT

// Explorer medal handlers implement the initEMPanel and levelUpEMedal RPCs.
// initEMPanel returns the full panel state [level, propMap, score, 0].
// levelUpEMedal attempts to advance the player's explorer medal level by one
// tier, checking that the cumulative EMP score meets the next tier's cost
// threshold. On max level or insufficient score an onSystemSay callback is
// emitted instead of a state update.
package activity

import (
	"errors"

	appexplorermedal "mcgame-server/internal/application/explorermedal"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) InitEMPanel(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "InitEMPanel")
	if err != nil {
		return nil, err
	}

	if h.explorerMedalSvc == nil {
		h.logger.Warn("InitEMPanel: explorerMedalSvc not configured",
			zap.Uint32("conn_id", ctx.ConnID))
		return []interface{}{0, map[string]interface{}{}, 0, 0}, nil
	}

	reqCtx := ctx.Context
	level, score, charge, err := h.explorerMedalSvc.GetStateWithCharge(reqCtx, characterID)
	if err != nil {
		h.logger.Warn("InitEMPanel: failed to load explorer medal state",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return []interface{}{0, map[string]interface{}{}, 0, 0}, nil
	}

	response := h.explorerMedalSvc.BuildPanelResponseWithCharge(level, score, charge)

	h.logger.Info("InitEMPanel: returning panel state",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int("level", level),
		zap.Int("score", score))

	return response, nil
}

func (h *Handler) LevelUpEMedal(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "LevelUpEMedal")
	if err != nil {
		return nil, err
	}

	h.logger.Info("LevelUpEMedal called",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID))

	if h.explorerMedalSvc == nil {
		h.logger.Warn("LevelUpEMedal: explorerMedalSvc not configured",
			zap.Uint32("conn_id", ctx.ConnID))
		return nil, nil
	}

	reqCtx := ctx.Context
	result, err := h.explorerMedalSvc.LevelUp(reqCtx, characterID)
	if err != nil {
		if errors.Is(err, appexplorermedal.ErrAtMaxLevel) {
			h.logger.Info("LevelUpEMedal: already at max level",
				zap.Uint32("conn_id", ctx.ConnID),
				zap.Int64("character_id", characterID))
			h.sendActivityCallback(ctx, "onSystemSay", "Đã đạt Huy Chương cao cấp nhất")
			return nil, nil
		}
		if errors.Is(err, appexplorermedal.ErrInsufficientScore) {
			h.logger.Info("LevelUpEMedal: insufficient EMP score",
				zap.Uint32("conn_id", ctx.ConnID),
				zap.Int64("character_id", characterID))
			h.sendActivityCallback(ctx, "onSystemSay", "Không đủ điểm để nâng cấp Huy Chương")
			return nil, nil
		}
		h.logger.Error("LevelUpEMedal: level up failed",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return nil, nil
	}

	panelResponse := []interface{}{result.Level, result.PropMap, result.Score, result.Charge}
	h.sendActivityCallback(ctx, "updateEMPanel", panelResponse)
	h.pushStatRefresh(ctx, characterID)

	h.logger.Info("LevelUpEMedal: level up successful",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int("new_level", result.Level),
		zap.Int("score", result.Score))

	return nil, nil
}

func (h *Handler) LevelUpEMedalByGold(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "LevelUpEMedalByGold")
	if err != nil || h.explorerMedalSvc == nil {
		return nil, nil
	}
	goldType := 0
	if len(args) >= 2 {
		if t, ok := parseIntArg(args[1]); ok {
			goldType = t
		}
	} else if len(args) == 1 {
		if t, ok := parseIntArg(args[0]); ok && (t == 0 || t == 1) {
			goldType = t
		}
	}

	res, err := h.explorerMedalSvc.LevelUpByGold(ctx.Context, characterID, goldType)
	if err != nil {
		if errors.Is(err, appexplorermedal.ErrAtMaxLevel) {
			h.sendActivityCallback(ctx, "onSystemSay", "Đã đạt Huy Chương cao cấp nhất")
			return nil, nil
		}
		if errors.Is(err, appexplorermedal.ErrInsufficientGold) {
			h.sendActivityCallback(ctx, "onSystemSay", "Không đủ Vàng để nâng cấp Huy Chương")
			return nil, nil
		}
		h.logger.Error("LevelUpEMedalByGold failed", zap.Int64("char_id", characterID), zap.Error(err))
		return nil, nil
	}

	h.sendActivityCallback(ctx, "onUPP", map[string]interface{}{"gold": res.GoldLeft})
	h.sendActivityCallback(ctx, "updateEMPanel", []interface{}{res.Level, res.PropMap, res.Score, res.Charge})
	if res.LeveledUp {
		h.pushStatRefresh(ctx, characterID)
	}
	return nil, nil
}
