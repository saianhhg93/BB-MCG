// Open-sourced by BaoLT

// Activity icon panel handlers return safe starter payloads for client panels opened from startedActList.
// Empty callback method names are skipped in sendActivityCallback to prevent Flash ReferenceError #1069.
package activity

import (
	"context"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) GetConsumeNoticeData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, _, err := h.loadActivityCharacter(ctx, "GetConsumeNoticeData")
	if err != nil {
		return nil, err
	}

	total := 0
	if h.consumeProvider != nil {
		total, _ = h.consumeProvider.GetConsumeTotals(ctx.Context, characterID)
	}
	now := time.Now()
	response := map[string]interface{}{
		"t":     1,
		"total": total,
		"start": now.Unix(),
		"end":   now.Add(7 * 24 * time.Hour).Unix(),
		"at":    now.Add(8 * 24 * time.Hour).Unix(),
		"info":  "Hoat dong tieu phi dang mo.",
		"it": []interface{}{
			map[string]interface{}{"need": 100, "itemId": 4724, "qty": 1},
			map[string]interface{}{"need": 500, "itemId": 4725, "qty": 1},
			map[string]interface{}{"need": 1000, "itemId": 4753, "qty": 1},
		},
	}

	h.logger.Info("GetConsumeNoticeData: returning starter payload",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID))

	return response, nil
}

func (h *Handler) GetShowTimeInfo(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, _, err := h.loadActivityCharacter(ctx, "GetShowTimeInfo")
	if err != nil {
		return nil, err
	}

	response := map[string]interface{}{}
	if h.showTimeProvider != nil {
		if entries, stErr := h.showTimeProvider.GetShowTimeEntries(ctx.Context); stErr == nil && entries != nil {
			response = entries
		}
	}

	h.sendActivityCallback(ctx, "onGetShowTimeData", response, true)
	h.logger.Info("GetShowTimeInfo: returning starter payload",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID))

	return response, nil
}

func (h *Handler) loadActivityCharacter(ctx *rtmp.RPCContext, method string) (int64, *domainchar.Character, error) {
	_, characterID, err := h.characterID(ctx, method)
	if err != nil {
		return 0, nil, err
	}
	if h.characterRepo == nil {
		return characterID, nil, nil
	}

	requestContext := ctx.Context
	if requestContext == nil {
		requestContext = context.Background()
	}

	char, err := h.characterRepo.FindByID(requestContext, characterID)
	if err != nil {
		h.logger.Warn(method+": failed to load character for starter payload",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return characterID, nil, nil
	}

	return characterID, char, nil
}

func (h *Handler) sendActivityCallback(ctx *rtmp.RPCContext, method string, args ...interface{}) {
	if ctx == nil || ctx.Connection == nil || method == "" {
		return
	}
	if err := ctx.Connection.SendCallback(method, args...); err != nil {
		h.logger.Error("activity callback failed",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.String("method", method),
			zap.Error(err))
	}
}
