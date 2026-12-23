// RTMP handlers for quiz helper items (useFDJ, useXLY, useXYX).
package item

import (
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	quizItemFDJ = 212
	quizItemXLY = 213
	quizItemXYX = 214
)

func (h *Handler) UseFDJ(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.consumeQuizHelper(ctx, quizItemFDJ, "a")
}

func (h *Handler) UseXLY(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	targetID := ""
	if len(args) > 0 {
		if id, ok := parseFlexibleInt64(args[0]); ok && id > 0 {
			targetID = strconv.FormatInt(id, 10)
		}
	}
	return h.consumeQuizHelper(ctx, quizItemXLY, targetID)
}

func (h *Handler) UseXYX(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.consumeQuizHelper(ctx, quizItemXYX, "true")
}

func (h *Handler) consumeQuizHelper(ctx *rtmp.RPCContext, tplID int, defaultData string) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || h.itemService == nil {
		return map[string]interface{}{"f": false}, nil
	}
	it, err := h.itemService.ConsumeItemByTemplateID(ctx.Context, charID, tplID)
	if err != nil || it == nil {
		return map[string]interface{}{"f": false}, nil
	}
	if ctx != nil && ctx.Connection != nil {
		if it.StackCount <= 0 {
			_ = h.sendCallback(ctx.Connection, "onDelCharactorSlot", float64(it.ID), it.CalculateSID())
		} else {
			_ = h.sendCallback(ctx.Connection, "onAddCharactorSlot", h.itemDTO(it))
		}
	}
	return map[string]interface{}{
		"f": true,
		"d": defaultData,
	}, nil
}

func (h *Handler) TreasureTake(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return false, nil
	}
	if len(args) > 0 {
		if runFlag, ok := args[0].(bool); ok && !runFlag {
			return false, nil
		}
	}
	h.logger.Info("treasureTake claimed", zap.Int64("char_id", charID))
	return true, nil
}
