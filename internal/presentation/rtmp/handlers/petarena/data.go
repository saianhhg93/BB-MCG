// Open-sourced by BaoLT

package petarena

import (
	"errors"
	"fmt"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) GetPetArenaData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}

	enemies, err := h.arenaService.GetEnemies(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}
	var cbArg interface{} = enemies
	if enemies == nil {
		cbArg = nil
	}
	_ = ctx.Connection.SendCallback("onGetEnemies", cbArg)
	h.logger.Debug("Pet arena enemies retrieved", zap.Int64("character_id", characterID))
	return cbArg, nil
}

func (h *Handler) GetPetArenaActivityInfo(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.arenaService.GetActivityInfo(ctx.Context), nil
}

func (h *Handler) GetPetArenaDataActivity(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	enemies, err := h.arenaService.GetEnemies(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}
	var cbArg interface{} = enemies
	if enemies == nil {
		cbArg = nil
	}
	_ = ctx.Connection.SendCallback("getEnemiesActivity", cbArg)
	return cbArg, nil
}

func (h *Handler) GetPetArenaRank(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	payload, err := h.arenaService.GetArenaRankPayload(ctx.Context)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}
	_ = ctx.Connection.SendCallback("onPetArenaRank", payload)
	return payload, nil
}

func (h *Handler) GetPetArenaRankActivity(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	payload, err := h.arenaService.GetArenaRankPayload(ctx.Context)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}
	_ = ctx.Connection.SendCallback("onPetArenaRankActivity", payload)
	return payload, nil
}

func (h *Handler) GetPetRankAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handleGetPetRankAward(ctx)
}

func (h *Handler) GetPetRankAwardActivity(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handleGetPetRankAward(ctx)
}

func (h *Handler) handleGetPetRankAward(ctx *rtmp.RPCContext) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}

	char, rewards, err := h.arenaService.ClaimSeasonReward(ctx.Context, characterID)
	if err != nil {
		if errors.Is(err, pkgerrors.ErrNotFound) || errors.Is(err, pkgerrors.ErrInvalidInput) {
			if ctx != nil && ctx.Connection != nil {
				_ = ctx.Connection.SendCallback("onSystemMidMsg", "Hiện chưa có phần thưởng xếp hạng mùa trước để nhận.")
			}
			return map[string]interface{}{"success": false}, nil
		}
		return rtmp.ErrorToResponse(err), nil
	}

	if ctx != nil && ctx.Connection != nil && char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"gold": char.Gold,
			"exp":  char.CumulativeExpCapped(),
		})
	}

	h.logger.Info("Pet arena rank award claimed",
		zap.Int64("character_id", characterID))

	return map[string]interface{}{
		"success": true,
		"rewards": rewards,
	}, nil
}

func (h *Handler) GetPetArenaSysMsg(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	msgs := h.arenaService.GetSystemMessages(ctx.Context)
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onGetArenaLog", []interface{}{})
	}
	return map[string]interface{}{
		"messages": msgs,
	}, nil
}

func (h *Handler) GetPetArenaSysMsgActivity(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	msgs := h.arenaService.GetSystemMessages(ctx.Context)
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onGetArenaLogActivity", []interface{}{})
	}
	return map[string]interface{}{
		"messages": msgs,
	}, nil
}

func (h *Handler) GetPetArenaConfActivity(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.GetPetArenaConf(ctx, args)
}

func (h *Handler) GetPetArenaConf(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	config := h.arenaService.GetConfig()
	return map[string]interface{}{
		"season":              config.Season,
		"maxTickets":          config.MaxTickets,
		"ticketRefreshHours":  config.TicketRefreshHours,
		"baseRating":          config.BaseRating,
		"ratingKFactor":       config.RatingKFactor,
		"winStreakBonusStart": config.WinStreakBonusStart,
	}, nil
}

func (h *Handler) GetPetConf(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}

	payload, err := h.arenaService.GetPetFightConfig(ctx.Context, characterID, "farm")
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	if err := ctx.Connection.SendCallback("onGetPetConf", payload); err != nil {
		h.logger.Warn("Failed to send onGetPetConf callback", zap.Error(err))
	}

	return payload, nil
}

func (h *Handler) PetFightConf(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := ensureArgs(args, 1); err != nil {
		return nil, err
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}

	confData, ok := args[0].(map[string]interface{})
	if !ok {
		if generic, mapOK := args[0].(map[interface{}]interface{}); mapOK {
			confData = make(map[string]interface{}, len(generic))
			for key, value := range generic {
				confData[fmt.Sprintf("%v", key)] = value
			}
		} else {
			return nil, pkgerrors.ErrInvalidArgs
		}
	}

	payload := map[string]interface{}{
		"conf1": confData,
	}

	if err := h.arenaService.SavePetFightConfig(ctx.Context, characterID, "farm", payload); err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	isXiulianshi := false
	if len(args) >= 3 {
		switch typed := args[2].(type) {
		case bool:
			isXiulianshi = typed
		case float64:
			isXiulianshi = typed != 0
		}
	}

	callback := "onSubPetConf"
	if isXiulianshi {
		callback = "onSubPetConfMT"
	}
	if err := ctx.Connection.SendCallback(callback, true); err != nil {
		h.logger.Warn("Failed to send pet fight config callback", zap.Error(err))
	}

	return map[string]interface{}{"success": true}, nil
}

func (h *Handler) PetArenaTicket(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if err := ensureArgs(args, 2); err != nil {
		return nil, err
	}
	teamName, _ := args[0].(string)
	confData, ok := args[1].(map[string]interface{})
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}

	if _, err := h.arenaService.RegisterArenaEntry(ctx.Context, characterID, teamName, confData); err != nil {
		return rtmp.ErrorToResponse(err), nil
	}
	enemies, err := h.arenaService.GetEnemies(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}
	_ = ctx.Connection.SendCallback("onGetEnemies", enemies)
	_ = ctx.Connection.SendCallback("a", "Báo danh thành công")
	return enemies, nil
}

func (h *Handler) GetLastPetArenaRank(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}

	rank, rating, err := h.arenaService.GetLastSeasonRank(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	return map[string]interface{}{
		"rank":   rank,
		"rating": rating,
	}, nil
}

func (h *Handler) GetLastPetArenaRankActivity(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.GetLastPetArenaRank(ctx, args)
}

func ensureArgs(args []interface{}, size int) error {
	if len(args) < size {
		return pkgerrors.ErrInvalidArgs
	}
	return nil
}
