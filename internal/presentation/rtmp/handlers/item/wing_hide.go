// Handler for setWingHide RPC: persists wing visibility in interfaceData and broadcasts onWingOff/onWingOn.
package item

import (
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) SetWingHide(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil {
		return -1, nil
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || characterID <= 0 {
		h.logger.Warn("SetWingHide: unauthorized caller", zap.Uint32("conn_id", ctx.ConnID))
		return -1, nil
	}
	if len(args) < 1 {
		h.logger.Warn("SetWingHide: missing parameter", zap.Uint32("conn_id", ctx.ConnID))
		return -1, nil
	}
	var isSelected bool
	switch v := args[0].(type) {
	case bool:
		isSelected = v
	case float64:
		isSelected = v != 0
	case int:
		isSelected = v != 0
	case int64:
		isSelected = v != 0
	default:
		h.logger.Warn("SetWingHide: invalid parameter type", zap.Any("param", args[0]))
		return -1, nil
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil || char == nil {
		h.logger.Warn("SetWingHide: failed to load character",
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return -1, nil
	}

	hadPM := char.PMProcessData != nil
	var prevInterface interface{}
	hadPrevInterface := false
	itemInterfaceSettings := map[string]interface{}{}
	if char.PMProcessData != nil {
		prevInterface, hadPrevInterface = char.PMProcessData["interfaceData"]
		if existing, ok := prevInterface.(map[string]interface{}); ok {
			for key, value := range existing {
				itemInterfaceSettings[key] = value
			}
		}
	} else {
		char.PMProcessData = map[string]interface{}{}
	}
	if isSelected {
		itemInterfaceSettings["wingHide"] = 1
	} else {
		itemInterfaceSettings["wingHide"] = 0
	}
	char.PMProcessData["interfaceData"] = itemInterfaceSettings

	restore := func() {
		if !hadPM {
			char.PMProcessData = nil
			return
		}
		if hadPrevInterface {
			char.PMProcessData["interfaceData"] = prevInterface
			return
		}
		delete(char.PMProcessData, "interfaceData")
	}

	if err := h.charService.Save(ctx.Context, char); err != nil {
		restore()
		h.logger.Warn("SetWingHide: failed to save character",
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return -1, nil
	}
	if h.settingsRepo != nil {
		if err := h.settingsRepo.Upsert(ctx.Context, characterID, itemInterfaceSettings); err != nil {
			restore()
			_ = h.charService.Save(ctx.Context, char)
			h.logger.Warn("SetWingHide: failed to persist interface settings",
				zap.Int64("character_id", characterID),
				zap.Error(err))
			return -1, nil
		}
	}

	if isSelected {
		h.sendAppearanceCallbackToSelfAndScene(ctx, "onWingOff", map[string]interface{}{
			"cid": char.ID,
		})
	} else if h.itemService != nil {
		appearance := h.itemService.BuildCharacterAppearance(ctx.Context, char.ID, char.Gender)
		if appearance.WingResCode > 0 {
			h.sendAppearanceCallbackToSelfAndScene(ctx, "onWingOn", map[string]interface{}{
				"cid":     char.ID,
				"resCode": int64(appearance.WingResCode),
			})
		}
	}

	h.logger.Info("SetWingHide: wing visibility updated",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Bool("hide", isSelected))

	return isSelected, nil
}
