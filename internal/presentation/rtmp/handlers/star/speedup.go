// Open-sourced by BaoLT

// SpeedUpStarLvUp RPC handler.
// Args: starType (int), useItem (bool), numItems (int), itemID (int64).
// Consumes one speed-up item for the given star type and sets finishDate to
// now-1ms so Finish can be called immediately.
// Response: {"d": starsStateMap, "n": itemsConsumed} per onSpeedUpStarLvUp.
package star

import (
	appstar "mcgame-server/internal/application/star"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) SpeedUpStarLvUp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Info("SpeedUpStarLvUp called",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.String("character_id", ctx.CharacterID),
		zap.Any("args", args))

	if h.service == nil {
		return errResponse("star service not configured"), nil
	}
	if len(args) < 1 {
		return errResponse("missing starType argument"), nil
	}
	starType, err := parseIntArg(args[0])
	if err != nil {
		return errResponse("invalid starType argument"), nil
	}
	charID, ok := characterID(ctx)
	if !ok {
		return errResponse("invalid character id"), nil
	}

	var useItem bool
	if len(args) >= 2 {
		useItem = parseBoolArg(args[1])
	}
	var num int
	if len(args) >= 3 {
		if parsed, parseErr := parseIntArg(args[2]); parseErr == nil {
			num = parsed
		}
	}
	var itemID int64
	if len(args) >= 4 {
		itemID = parseInt64Arg(args[3])
	}

	state, consumed, err := h.service.SpeedUp(ctx.Context, charID, starType, useItem, num, itemID)
	if err != nil {
		h.logServiceError("speedUpStarLvUp", ctx, err)
		return false, nil
	}
	return map[string]interface{}{
		"d": appstar.StateToWire(state),
		"n": consumed,
	}, nil
}
