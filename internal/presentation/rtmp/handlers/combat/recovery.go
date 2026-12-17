// Open-sourced by BaoLT

// Combat recovery and relive handlers.
package combat

import (
	"strconv"
	"time"

	appstatfeature "mcgame-server/internal/application/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) MazeRecover(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}

	var hp int
	switch v := args[0].(type) {
	case float64:
		hp = int(v)
	case int:
		hp = v
	default:
		return nil, pkgerrors.ErrInvalidArgs
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	h.logger.Info("Maze recover",
		zap.Int64("character_id", characterID),
		zap.Int("hp", hp))

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	if hp > 0 {
		char.CurrentHP += hp
		if char.CurrentHP > char.MaxHP {
			char.CurrentHP = char.MaxHP
		}

		if err := h.charService.Save(ctx.Context, char); err != nil {
			h.logger.Warn("Failed to save character after maze recover", zap.Error(err))
		}

		ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"hp": char.CurrentHP,
		})
	}

	return map[string]interface{}{
		"success": true,
	}, nil
}

func (h *Handler) UseBloodBag(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	state := h.loadBloodBagState(ctx.Context, characterID)
	nowMs := time.Now().UnixMilli()
	slotIdx := 1
	if len(args) > 0 {
		if parsed, ok := parsePhase5Int(args[0]); ok && parsed >= 1 && parsed <= 4 {
			slotIdx = parsed
		}
	}

	consumeBloodSlot := func(slot int, need int) int {
		val := appstatfeature.ReadBloodBagSlot(state, slot)
		if val >= appstatfeature.BloodBagExpiryThreshold {
			if val > nowMs {
				return need
			}
			return 0
		}
		if val <= 0 {
			return 0
		}
		take := int64(need)
		if val < take {
			take = val
		}
		state[strconv.Itoa(slot)] = val - take
		return int(take)
	}

	upp := map[string]interface{}{}
	stateDirty := false
	if slotIdx == 1 || len(args) == 0 {
		if char.MaxHP > char.CurrentHP {
			need := char.MaxHP - char.CurrentHP
			heal := need
			if h.featureRepo != nil {
				heal = consumeBloodSlot(1, need)
				if appstatfeature.ReadBloodBagSlot(state, 1) < appstatfeature.BloodBagExpiryThreshold {
					stateDirty = true
				}
			} else if heal > 500 {
				heal = 500
			}
			if heal > 0 {
				char.CurrentHP += heal
				if char.CurrentHP > char.MaxHP {
					char.CurrentHP = char.MaxHP
				}
				upp["hp"] = char.CurrentHP
			}
		}
	}
	if slotIdx == 2 || len(args) == 0 {
		if char.MaxMP > char.CurrentMP {
			need := char.MaxMP - char.CurrentMP
			heal := need
			if h.featureRepo != nil {
				heal = consumeBloodSlot(2, need)
				if appstatfeature.ReadBloodBagSlot(state, 2) < appstatfeature.BloodBagExpiryThreshold {
					stateDirty = true
				}
			} else if heal > 500 {
				heal = 500
			}
			if heal > 0 {
				char.CurrentMP += heal
				if char.CurrentMP > char.MaxMP {
					char.CurrentMP = char.MaxMP
				}
				upp["mp"] = char.CurrentMP
			}
		}
	}

	if err := h.charService.Save(ctx.Context, char); err != nil {
		h.logger.Warn("Failed to save character after use blood bag", zap.Error(err))
	}
	if stateDirty {
		h.saveBloodBagState(ctx.Context, characterID, state)
		upp["ep"] = appstatfeature.EncodeBloodBagEP(state)
	}
	if len(upp) > 0 {
		_ = ctx.Connection.SendCallback("onUPP", upp)
	}

	return map[string]interface{}{
		"success": true,
	}, nil
}

func (h *Handler) BBGoldRelive(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	goldCost := int64(100)
	if char.MoneyBind < goldCost {
		h.logger.Warn("BBGoldRelive: insufficient gold",
			zap.Int64("character_id", characterID),
			zap.Int64("money_bind", char.MoneyBind),
			zap.Int64("cost", goldCost))
		return map[string]interface{}{
			"success": false,
			"error":   "insufficient_gold",
		}, nil
	}

	char.MoneyBind -= goldCost
	char.CurrentHP = char.MaxHP
	char.CurrentMP = char.MaxMP
	if err := h.charService.Save(ctx.Context, char); err != nil {
		h.logger.Warn("Failed to save character after bb gold relive", zap.Error(err))
	}

	ctx.Connection.SendCallback("onUPP", map[string]interface{}{
		"currentHp": char.CurrentHP,
		"currentMp": char.CurrentMP,
		"moneyBind": char.MoneyBind,
	})

	h.logger.Info("Battle boss gold relive",
		zap.Int64("character_id", characterID),
		zap.Int64("gold_spent", goldCost))

	return map[string]interface{}{
		"success": true,
	}, nil
}

func (h *Handler) BBNormalRelive(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	char.CurrentHP = char.MaxHP / 2
	char.CurrentMP = char.MaxMP / 2
	if char.CurrentHP < 1 {
		char.CurrentHP = 1
	}
	if err := h.charService.Save(ctx.Context, char); err != nil {
		h.logger.Warn("Failed to save character after bb normal relive", zap.Error(err))
	}

	ctx.Connection.SendCallback("onUPP", map[string]interface{}{
		"currentHp": char.CurrentHP,
		"currentMp": char.CurrentMP,
	})

	h.logger.Info("Battle boss normal relive",
		zap.Int64("character_id", characterID))

	return map[string]interface{}{
		"success": true,
	}, nil
}

func (h *Handler) FreeRelive(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	var reliveType int
	if len(args) >= 1 {
		switch v := args[0].(type) {
		case float64:
			reliveType = int(v)
		case int:
			reliveType = v
		}
	}

	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	char.CurrentHP = char.MaxHP
	char.CurrentMP = char.MaxMP
	if err := h.charService.Save(ctx.Context, char); err != nil {
		h.logger.Warn("Failed to save character after free relive", zap.Error(err))
	}

	ctx.Connection.SendCallback("onUPP", map[string]interface{}{
		"currentHp": char.CurrentHP,
		"currentMp": char.CurrentMP,
	})

	h.logger.Info("Free relive",
		zap.Int64("character_id", characterID),
		zap.Int("type", reliveType))

	return map[string]interface{}{
		"success": true,
	}, nil
}

func (h *Handler) ReliveUseItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	var itemID int64
	if len(args) >= 1 {
		switch v := args[0].(type) {
		case float64:
			itemID = int64(v)
		case int:
			itemID = int64(v)
		}
	}

	if itemID > 0 && h.itemService != nil {
		if err := h.itemService.ConsumeItemByID(ctx.Context, characterID, itemID); err != nil {
			h.logger.Warn("ReliveUseItem: failed to consume item",
				zap.Int64("character_id", characterID),
				zap.Int64("item_id", itemID),
				zap.Error(err))
			return map[string]interface{}{
				"success": false,
				"error":   "item_consume_failed",
			}, nil
		}
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	char.CurrentHP = char.MaxHP
	char.CurrentMP = char.MaxMP
	if err := h.charService.Save(ctx.Context, char); err != nil {
		h.logger.Warn("Failed to save character after relive", zap.Error(err))
	}

	ctx.Connection.SendCallback("onUPP", map[string]interface{}{
		"currentHp": char.CurrentHP,
		"currentMp": char.CurrentMP,
	})

	h.logger.Info("Relive use item",
		zap.Int64("character_id", characterID),
		zap.Int64("item_id", itemID),
		zap.Int("new_hp", char.CurrentHP))

	return map[string]interface{}{
		"success": true,
	}, nil
}

func (h *Handler) ReliveSwitch(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Debug("Relive switch requested",
		zap.String("character_id", ctx.CharacterID))

	return 1, nil
}

func (h *Handler) QuitWatch(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	var battleID string
	if len(args) >= 1 && args[0] != nil {
		switch v := args[0].(type) {
		case string:
			battleID = v
		}
	}

	if battleID == "" {
		battleID = ctx.Connection.GetBattleID()
	}

	if battleID != "" {
		battle, err := h.combatService.GetBattle(battleID)
		if err == nil {
			battle.RemoveWatcher(ctx.Connection)
			h.logger.Info("QuitWatch: watcher removed",
				zap.String("battle_id", battleID),
				zap.String("character_id", ctx.CharacterID))
		}
	}

	h.logger.Info("Quit watch battle",
		zap.String("character_id", ctx.CharacterID),
		zap.String("battle_id", battleID))

	return map[string]interface{}{
		"success": true,
	}, nil
}
