// Open-sourced by BaoLT

// PPVE tower handler implements challengeNextFloor for the Pet PVE tower feature.
// Floor advance bookkeeping is fully implemented; combat resolution is stubbed (see open questions).
// Pushes changePPLoadingState(cid) then onSendReplayPPVEPanel(result, floor, replayId, rankList, myRank).
// Battle result constants match GamePredef on the Flash client: BATTLE_WIN=1, BATTLE_LOSE=2, BATTLE_NOT_END=-1.
package activity

import (
	"context"
	"errors"

	apppet "mcgame-server/internal/application/pet"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	ppveBattleWin    = 1
	ppveBattleLose   = 2
	ppveBattleNotEnd = -1
)

func (h *Handler) ChallengeNextFloor(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charIDStr, characterID, err := h.characterID(ctx, "ChallengeNextFloor")
	if err != nil {
		return nil, err
	}

	if h.ppveService == nil {
		h.logger.Warn("ChallengeNextFloor: ppveService not configured",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.String("char_id", charIDStr))
		h.sendActivityCallback(ctx, "changePPLoadingState", characterID)
		return nil, nil
	}

	reqCtx := ctx.Context
	if reqCtx == nil {
		reqCtx = context.Background()
	}

	h.sendActivityCallback(ctx, "changePPLoadingState", characterID)

	result, err := h.ppveService.ChallengeNextFloor(reqCtx, characterID)
	if err != nil {
		if errors.Is(err, apppet.ErrNoFreeChallenges) || errors.Is(err, apppet.ErrAlreadyMaxFloor) {
			h.logger.Warn("ChallengeNextFloor: challenge denied",
				zap.Uint32("conn_id", ctx.ConnID),
				zap.Int64("character_id", characterID),
				zap.Error(err))
			h.sendActivityCallback(ctx, "onSendReplayPPVEPanel", ppveBattleNotEnd, 0, "", []interface{}{}, -1)
			return nil, nil
		}
		h.logger.Error("ChallengeNextFloor: service error",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return nil, err
	}

	rankList := buildPPVERankList(result.RankList)

	h.logger.Info("ChallengeNextFloor: floor advanced",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int("floor", result.FloorNum),
		zap.String("replay_id", result.ReplayID))

	battleResult := ppveBattleWin
	if !result.Won {
		battleResult = ppveBattleLose
	}

	h.sendActivityCallback(ctx, "onSendReplayPPVEPanel",
		battleResult,
		result.FloorNum,
		result.ReplayID,
		rankList,
		result.MyRank,
	)

	return nil, nil
}

func buildPPVERankList(entries []apppet.PPVERankEntry) []interface{} {
	out := make([]interface{}, 0, len(entries))
	for _, e := range entries {
		out = append(out, map[string]interface{}{
			"cid":      e.CID,
			"classId":  e.ClassID,
			"floorNum": e.FloorNum,
			"level":    e.Level,
			"name":     e.Name,
		})
	}
	return out
}

func (h *Handler) PPLevelUpPetIcon(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "PPLevelUpPetIcon")
	if err != nil || h.ppveService == nil || len(args) < 1 {
		return nil, nil
	}
	req, ok := args[0].(map[string]interface{})
	if !ok {
		return nil, nil
	}
	partIdx, ok1 := parseIntArg(req["partIndex"])
	iconIdx, ok2 := parseIntArg(req["iconIndex"])
	if !ok1 || !ok2 {
		return nil, nil
	}
	state, opErr := h.ppveService.LevelUpPetIcon(ctx.Context, characterID, partIdx, iconIdx)
	if opErr != nil {
		h.logger.Warn("PPLevelUpPetIcon failed", zap.Int64("char_id", characterID), zap.Error(opErr))
		return nil, nil
	}
	h.sendActivityCallback(ctx, "onUpdatePPVEPanel",
		h.ppveService.KPData(state),
		h.ppveService.PPVEData(state),
		nil,
		false,
	)
	return nil, nil
}
