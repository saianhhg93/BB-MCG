// Open-sourced by BaoLT

package petarena

import (
	"errors"
	"fmt"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) PetArenaFight(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handlePetArenaFight(ctx, args, false)
}

func (h *Handler) PetArenaFightActivity(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handlePetArenaFight(ctx, args, true)
}

func (h *Handler) handlePetArenaFight(ctx *rtmp.RPCContext, args []interface{}, isActivity bool) (interface{}, error) {
	if err := ensureArgs(args, 1); err != nil {
		return nil, err
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	opponentID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}

	battle, result, err := h.arenaService.Fight(ctx.Context, characterID, opponentID)
	if err != nil {
		if errors.Is(err, pkgerrors.ErrInvalidInput) {
			if ctx != nil && ctx.Connection != nil {
				_ = ctx.Connection.SendCallback("onSystemMidMsg", "Chưa đủ điều kiện khiêu chiến (hãy bố trí thú cưng hoặc kiểm tra lượt đấu).")
			}
			return map[string]interface{}{"success": false}, nil
		}
		return rtmp.ErrorToResponse(err), nil
	}

	h.logger.Info("Pet arena fight completed",
		zap.Int64("character_id", characterID),
		zap.Int64("opponent_id", opponentID),
		zap.Bool("won", result.AttackerWon),
		zap.Bool("activity", isActivity))

	reward, rewErr := h.arenaService.AwardFightCurrencies(ctx.Context, characterID, result.AttackerWon, isActivity)
	if rewErr == nil && reward != nil && ctx.Connection != nil {
		upp := map[string]interface{}{
			"petArenaPoint": reward.PetArenaPoint,
			"paPnt":         reward.PetArenaPoint,
		}
		if reward.ArenaPointsGain > 0 {
			_ = ctx.Connection.SendCallback("onAddMoney", float64(characterID), "paPnt", float64(reward.ArenaPointsGain), float64(reward.PetArenaPoint))
		}
		if isActivity {
			upp["petArenaActPoint"] = reward.PetArenaAct
			upp["petPK"] = reward.PetArenaAct
			if reward.ActPointsGain > 0 {
				_ = ctx.Connection.SendCallback("onAddMoney", float64(characterID), "petPK_202504", float64(reward.ActPointsGain), float64(reward.PetArenaAct))
			}
		}
		_ = ctx.Connection.SendCallback("onUPP", upp)
	}

	enemies, _ := h.arenaService.GetEnemies(ctx.Context, characterID)
	payload := map[string]interface{}{
		"guest":  false,
		"g_cid":  opponentID,
		"g_name": fmt.Sprintf("%d", opponentID),
		"result": mapArenaResult(result.AttackerWon),
		"pnt":    result.AttackerRatingChange,
		"bid":    fmt.Sprintf("%d", battle.ID),
		"enemy":  enemies,
	}
	if err := ctx.Connection.SendCallback("onPetArenaFight", payload); err != nil {
		h.logger.Warn("Failed to send onPetArenaFight callback", zap.Error(err))
	}
	if h.dailyActRecorder != nil {
		_ = h.dailyActRecorder.RecordTask(ctx.Context, characterID, "46", 1)
	}

	return payload, nil
}

func (h *Handler) PetFightResult(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := ensureArgs(args, 1); err != nil {
		return nil, err
	}

	battleID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}

	battle, err := h.arenaService.GetBattle(ctx.Context, battleID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	payload := battle.ToDTO()
	if resultMap, ok := payload["result"].(map[string]interface{}); ok {
		payload["result"] = resultMap["winner"]
	}
	if err := ctx.Connection.SendCallback("onPetFightResult", payload); err != nil {
		h.logger.Warn("Failed to send onPetFightResult callback", zap.Error(err))
	}
	return payload, nil
}

func (h *Handler) AddPetFightNum(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.handleAddPetFightNum(ctx, false)
}

func (h *Handler) AddPetFightNumActivity(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.handleAddPetFightNum(ctx, true)
}

func (h *Handler) handleAddPetFightNum(ctx *rtmp.RPCContext, isActivity bool) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}

	char, newMax, cost, err := h.arenaService.BuyExtraFight(ctx.Context, characterID)
	if err != nil {
		if ctx != nil && ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không đủ Vàng hoặc đã đạt giới hạn lượt Đấu Trường Thú hôm nay.")
		}
		return map[string]interface{}{"f": false}, nil
	}

	if ctx != nil && ctx.Connection != nil {
		if char != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
		}
		cbName := "addArenaNum"
		if isActivity {
			cbName = "addArenaNumActivity"
		}
		_ = ctx.Connection.SendCallback(cbName, map[string]interface{}{"f": true, "max": newMax})
	}

	h.logger.Info("Pet arena fight slot purchased",
		zap.Int64("character_id", characterID),
		zap.Int("new_max", newMax),
		zap.Int("gold_cost", cost),
		zap.Bool("activity", isActivity))

	return map[string]interface{}{
		"f":   true,
		"max": newMax,
	}, nil
}

func (h *Handler) ClearArenaCD(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.handleClearArenaCD(ctx, false)
}

func (h *Handler) ClearArenaCDActivity(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.handleClearArenaCD(ctx, true)
}

func (h *Handler) handleClearArenaCD(ctx *rtmp.RPCContext, isActivity bool) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return false, err
	}

	char, err := h.arenaService.ClearCooldown(ctx.Context, characterID)
	if err != nil {
		if ctx != nil && ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không đủ 100 Vàng để xóa thời gian chờ.")
		}
		return false, nil
	}

	if ctx != nil && ctx.Connection != nil && char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}

	h.logger.Info("Pet arena cooldown cleared",
		zap.Int64("character_id", characterID),
		zap.Bool("activity", isActivity))

	return true, nil
}

func (h *Handler) ReplayPetFight(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := ensureArgs(args, 1); err != nil {
		return nil, err
	}

	battleID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}

	battle, err := h.arenaService.GetBattle(ctx.Context, battleID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	return map[string]interface{}{
		"battleLog": battle.ToDTO()["battleLog"],
	}, nil
}

func (h *Handler) ReplayPetPVEFight(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := ensureArgs(args, 1); err != nil {
		return nil, err
	}
	replayID := fmt.Sprintf("%v", args[0])
	if h.ppveReplay != nil {
		if battleStart, rounds, ok := h.ppveReplay.GetReplay(replayID); ok && ctx != nil && ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onBattleReplay", battleStart)
			_ = ctx.Connection.SendCallback("onBattlePlayList", rounds)
			_ = ctx.Connection.SendCallback("onWatchEnd")
			return true, nil
		}
	}
	return h.ReplayPetFight(ctx, args)
}

func mapArenaResult(attackerWon bool) int {
	if attackerWon {
		return 1
	}
	return 2
}
