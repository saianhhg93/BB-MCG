// Open-sourced by BaoLT

// ClickWarMap handler initiates a star instance battle with validation for all party members.
package starinstance

import (
	"errors"

	appcombat "mcgame-server/internal/application/combat"
	appstarinstance "mcgame-server/internal/application/starinstance"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) ClickWarMap(ctx *rtmp.RPCContext, args []any) (any, error) {
	h.logger.Info("ClickWarMap called",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.String("character_id", ctx.CharacterID),
		zap.Any("args", args))

	charID, ok := characterIDFromCtx(ctx)
	if !ok {
		return map[string]any{"c": 0}, nil
	}

	if len(args) < 2 {
		return map[string]any{"c": 0}, nil
	}
	sid, err := parseIntArg(args[0])
	if err != nil || sid < 1 || sid > 12 {
		return map[string]any{"c": 0}, nil
	}
	level, err := parseIntArg(args[1])
	if err != nil || level < 1 || level > 12 {
		return map[string]any{"c": 0}, nil
	}

	partyIDs, code := h.resolvePartyMembers(ctx, charID)
	if code != 1 {
		return map[string]any{"c": code}, nil
	}

	result, err := h.service.ClickWarMap(ctx.Context, charID, partyIDs, sid, level)
	if err != nil {
		h.logger.Error("ClickWarMap: service error",
			zap.Int64("char_id", charID),
			zap.Error(err))
		return map[string]any{"c": 0}, nil
	}

	if result.Code == 0 {
		return map[string]any{"c": 0}, nil
	}

	if result.Code != 1 {
		resp := map[string]any{
			"c": result.Code,
			"d": map[string]any{
				"id":   result.OffenderID,
				"name": result.OffenderName,
			},
		}
		h.logger.Warn("ClickWarMap: validation failed",
			zap.Int64("char_id", charID),
			zap.Int("code", result.Code),
			zap.Int64("offender_id", result.OffenderID),
			zap.String("offender_name", result.OffenderName))
		return resp, nil
	}

	if h.battles != nil {
		var looks appstarinstance.CreatureSource
		if h.gameData != nil {
			looks = h.gameData
		}
		roster := append([]int64{charID}, partyIDs...)
		enemies := []appcombat.NPCTemplateData{appstarinstance.GuardianOf(looks, sid, level)}
		battle, bErr := h.battles.StartStarBattle(ctx.Context, roster, ctx.Connection.GetChannelID(), enemies, ctx.Connection.IsPlayerInFront(), sid, level)
		if bErr != nil || battle == nil {
			h.service.RefundWarMapAttempts(ctx.Context, charID, partyIDs)
			h.logger.Warn("ClickWarMap: failed to start StarInstance battle, refunded attempts",
				zap.Int64("char_id", charID),
				zap.Error(bErr))
			return map[string]any{"c": 0}, nil
		}
	}

	for memberID, used := range result.Used {
		if conn := h.connOf(ctx, charID, memberID); conn != nil {
			_ = conn.SendCallback("updateWarMapStatus", map[string]any{"snum": used})
		}
	}

	return map[string]any{"c": 1}, nil
}

func (h *Handler) connOf(ctx *rtmp.RPCContext, callerID, charID int64) *rtmp.Connection {
	if charID == callerID {
		return ctx.Connection
	}
	if h.battles == nil {
		return nil
	}
	return h.battles.StageCharacterConn(charID)
}

func (h *Handler) resolvePartyMembers(ctx *rtmp.RPCContext, callerID int64) (others []int64, code int) {
	if h.battles == nil || ctx.Connection == nil {
		return nil, 1
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	inGroup, isLeader, isAFK, chars, err := h.battles.ResolveStageRoster(ctx.Context, callerID, mapID)
	caller, callerErr := h.charRepo.FindByID(ctx.Context, callerID)
	if err = errors.Join(err, callerErr); err != nil {
		h.logger.Error("ClickWarMap: party not resolved", zap.Int64("char_id", callerID), zap.Error(err))
		return nil, 0
	}
	if caller == nil || (inGroup && !isLeader && !isAFK) {
		return nil, 0
	}
	if caller.CurrentHP <= 0 {
		return nil, -2
	}
	for _, ch := range chars {
		if ch.ID != callerID && !isAFK {
			others = append(others, ch.ID)
		}
	}
	return others, 1
}
