// Open-sourced by BaoLT

// Character death revival handlers for stand-in doll, gold purchase, free relive, and bloody battle relive.
package combat

import (
	"context"
	"fmt"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	standInDollTemplateID     = 721
	standInDollTempTemplateID = 1479
	defaultStandInGoldCost    = 18
)

func (h *Handler) effectiveCharacterMaxVitals(ctx context.Context, char *domainchar.Character) (int, int) {
	if char == nil {
		return 100, 50
	}
	copyChar := *char
	copyChar.RecalculateStats()
	if h.itemService != nil {
		bonuses := h.itemService.AggregateEquipmentStats(ctx, char.ID)
		copyChar.ApplyEquipmentBonuses(bonuses)
	}
	maxHP := copyChar.MaxHP
	maxMP := copyChar.MaxMP
	if maxHP < 1 {
		maxHP = char.MaxHP
	}
	if maxHP < 1 {
		maxHP = 100
	}
	if maxMP < 0 {
		maxMP = char.MaxMP
	}
	if maxMP < 0 {
		maxMP = 0
	}
	return maxHP, maxMP
}

func (h *Handler) syncRevivedBattleParticipant(ctx *rtmp.RPCContext, char *domainchar.Character) {
	if h == nil || h.combatService == nil || ctx == nil || char == nil {
		return
	}
	battleID := ""
	if ctx.Connection != nil {
		battleID = ctx.Connection.GetBattleID()
	}
	if battleID == "" {
		if active, err := h.combatService.GetPlayerBattle(char.ID); err == nil && active != nil {
			battleID = active.ID
		}
	}
	if battleID == "" {
		return
	}
	battle, err := h.combatService.GetBattleForCleanup(battleID)
	if err != nil || battle == nil {
		return
	}
	participant := battle.GetParticipant(strconv.FormatInt(char.ID, 10))
	if participant != nil {
		participant.CurrentHP = char.CurrentHP
		participant.CurrentMP = char.CurrentMP
		if char.CurrentHP > 0 {
			participant.IsAlive = true
		}
	}
}

func (h *Handler) standInDollGoldCost() int64 {
	if h != nil && h.gameData != nil {
		if tpl := h.gameData.GetItem(standInDollTemplateID); tpl != nil && tpl.Gold > 0 {
			return int64(tpl.Gold)
		}
	}
	return defaultStandInGoldCost
}

func (h *Handler) findStandInDollInBag(ctx context.Context, characterID int64, explicitItemID int64) (*domainitem.Item, error) {
	if h == nil || h.itemService == nil {
		return nil, nil
	}
	items, err := h.itemService.GetAllItems(ctx, characterID)
	if err != nil {
		return nil, err
	}

	var tempDoll *domainitem.Item
	var normalDoll *domainitem.Item
	for _, it := range items {
		if it == nil || it.SlotType != domainitem.SlotTypeBag || it.StackCount <= 0 {
			continue
		}
		if explicitItemID > 0 && it.ID == explicitItemID {
			return it, nil
		}
		if it.TemplateID == standInDollTempTemplateID && tempDoll == nil {
			tempDoll = it
		}
		if it.TemplateID == standInDollTemplateID && normalDoll == nil {
			normalDoll = it
		}
	}
	if tempDoll != nil {
		return tempDoll, nil
	}
	return normalDoll, nil
}

func (h *Handler) BBGoldRelive(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if resp, barred := reliveBarred(ctx); barred {
		return resp, nil
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	goldCost := int64(100)
	if len(args) >= 1 {
		if parsed, ok := parseFlexibleSkillInt(args[0]); ok && parsed > 0 {
			goldCost = int64(parsed)
		}
	}
	if char.Gold < goldCost {
		h.logger.Warn("BBGoldRelive: insufficient gold",
			zap.Int64("character_id", characterID),
			zap.Int64("gold", char.Gold),
			zap.Int64("cost", goldCost))
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Không đủ %d Vàng để hồi sinh ngay.", goldCost))
		}
		return map[string]interface{}{
			"success": false,
			"error":   "insufficient_gold",
		}, nil
	}

	effMaxHP, effMaxMP := h.effectiveCharacterMaxVitals(ctx.Context, char)
	char.Gold -= goldCost
	char.CurrentHP = effMaxHP
	char.CurrentMP = effMaxMP
	if err := h.charService.Save(ctx.Context, char); err != nil {
		h.logger.Warn("Failed to save character after bb gold relive", zap.Error(err))
	}
	h.syncRevivedBattleParticipant(ctx, char)

	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onMinusMoney", float64(char.ID), "gold", float64(goldCost), float64(char.Gold))
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"currentHp": char.CurrentHP,
			"currentMp": char.CurrentMP,
			"hp":        char.CurrentHP,
			"mp":        char.CurrentMP,
			"gold":      char.Gold,
		})
	}

	h.logger.Info("Battle boss gold relive",
		zap.Int64("character_id", characterID),
		zap.Int64("gold_spent", goldCost))

	return map[string]interface{}{
		"success": true,
	}, nil
}

func (h *Handler) BBNormalRelive(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if resp, barred := reliveBarred(ctx); barred {
		return resp, nil
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	effMaxHP, effMaxMP := h.effectiveCharacterMaxVitals(ctx.Context, char)
	char.CurrentHP = effMaxHP / 2
	char.CurrentMP = effMaxMP / 2
	if char.CurrentHP < 1 {
		char.CurrentHP = 1
	}
	if err := h.charService.Save(ctx.Context, char); err != nil {
		h.logger.Warn("Failed to save character after bb normal relive", zap.Error(err))
	}
	h.syncRevivedBattleParticipant(ctx, char)

	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"currentHp": char.CurrentHP,
			"currentMp": char.CurrentMP,
			"hp":        char.CurrentHP,
			"mp":        char.CurrentMP,
		})
	}

	h.logger.Info("Battle boss normal relive",
		zap.Int64("character_id", characterID))

	return map[string]interface{}{
		"success": true,
	}, nil
}

func (h *Handler) FreeRelive(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if resp, barred := reliveBarred(ctx); barred {
		return resp, nil
	}
	var reliveType int
	if len(args) >= 1 {
		if parsed, ok := parseFlexibleSkillInt(args[0]); ok {
			reliveType = parsed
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

	effMaxHP, effMaxMP := h.effectiveCharacterMaxVitals(ctx.Context, char)
	char.CurrentHP = effMaxHP
	char.CurrentMP = effMaxMP
	if err := h.charService.Save(ctx.Context, char); err != nil {
		h.logger.Warn("Failed to save character after free relive", zap.Error(err))
	}
	h.syncRevivedBattleParticipant(ctx, char)

	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"currentHp": char.CurrentHP,
			"currentMp": char.CurrentMP,
			"hp":        char.CurrentHP,
			"mp":        char.CurrentMP,
		})
	}

	h.logger.Info("Free relive",
		zap.Int64("character_id", characterID),
		zap.Int("type", reliveType))

	return map[string]interface{}{
		"success": true,
	}, nil
}

func (h *Handler) ReliveUseItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if resp, barred := reliveBarred(ctx); barred {
		return resp, nil
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}

	var explicitItemID int64
	if len(args) >= 1 {
		if parsed, ok := parseFlexibleSkillInt(args[0]); ok && parsed > 0 {
			explicitItemID = int64(parsed)
		}
	}

	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	effMaxHP, effMaxMP := h.effectiveCharacterMaxVitals(ctx.Context, char)
	doll, findErr := h.findStandInDollInBag(ctx.Context, characterID, explicitItemID)
	if findErr != nil {
		h.logger.Warn("ReliveUseItem: failed to inspect bag for stand-in doll",
			zap.Int64("character_id", characterID),
			zap.Error(findErr))
	}

	if doll != nil && h.itemService != nil {
		oldSID := doll.CalculateSID()
		remainingStack := doll.StackCount - 1
		if err := h.itemService.ConsumeItemByID(ctx.Context, characterID, doll.ID); err != nil {
			h.logger.Warn("ReliveUseItem: failed to consume stand-in doll",
				zap.Int64("character_id", characterID),
				zap.Int64("item_id", doll.ID),
				zap.Error(err))
			return map[string]interface{}{
				"success": false,
				"error":   "item_consume_failed",
			}, nil
		}

		char.CurrentHP = effMaxHP
		char.CurrentMP = effMaxMP
		if err := h.charService.Save(ctx.Context, char); err != nil {
			h.logger.Warn("Failed to save character after stand-in doll relive", zap.Error(err))
		}
		h.syncRevivedBattleParticipant(ctx, char)

		if ctx.Connection != nil {
			if remainingStack <= 0 {
				if oldSID > 0 {
					_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(doll.ID), float64(oldSID))
				}
			} else {
				updated := *doll
				updated.StackCount = remainingStack
				_ = ctx.Connection.SendCallback("onAddCharactorSlot", updated.ToDTO())
			}
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
				"currentHp": char.CurrentHP,
				"currentMp": char.CurrentMP,
				"hp":        char.CurrentHP,
				"mp":        char.CurrentMP,
			})
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Đã sử dụng Hình Nhân để hồi sinh tại chỗ!")
		}

		h.logger.Info("Relive use stand-in doll",
			zap.Int64("character_id", characterID),
			zap.Int64("item_id", doll.ID),
			zap.Int("template_id", doll.TemplateID),
			zap.Int("new_hp", char.CurrentHP))

		return map[string]interface{}{
			"success": true,
			"mode":    "item",
		}, nil
	}

	goldCost := h.standInDollGoldCost()
	if char.Gold < goldCost {
		h.logger.Warn("ReliveUseItem: insufficient gold for stand-in doll, falling back to safe revive",
			zap.Int64("character_id", characterID),
			zap.Int64("gold", char.Gold),
			zap.Int64("cost", goldCost))
		return h.fallbackSafeReviveAfterInsufficientGold(ctx, char, effMaxHP, effMaxMP, goldCost), nil
	}

	char.Gold -= goldCost
	char.CurrentHP = effMaxHP
	char.CurrentMP = effMaxMP
	if err := h.charService.Save(ctx.Context, char); err != nil {
		h.logger.Warn("Failed to save character after gold stand-in relive", zap.Error(err))
	}
	h.syncRevivedBattleParticipant(ctx, char)

	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onMinusMoney", float64(char.ID), "gold", float64(goldCost), float64(char.Gold))
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"currentHp": char.CurrentHP,
			"currentMp": char.CurrentMP,
			"hp":        char.CurrentHP,
			"mp":        char.CurrentMP,
			"gold":      char.Gold,
		})
		_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Đã dùng %d Vàng mua Hình Nhân để hồi sinh tại chỗ!", goldCost))
	}

	h.logger.Info("Relive auto-purchased stand-in doll with gold",
		zap.Int64("character_id", characterID),
		zap.Int64("gold_spent", goldCost),
		zap.Int("new_hp", char.CurrentHP))

	return map[string]interface{}{
		"success": true,
		"mode":    "gold",
	}, nil
}

func (h *Handler) fallbackSafeReviveAfterInsufficientGold(ctx *rtmp.RPCContext, char *domainchar.Character, effMaxHP, effMaxMP int, goldCost int64) map[string]interface{} {
	mapID := char.MapID
	if ctx.Connection != nil {
		if roomID, _ := ctx.Connection.GetSceneInfo(); roomID > 0 {
			mapID = roomID
		}
	}

	safeX, safeY := char.PosX, char.PosY
	if h.sceneService != nil && mapID > 0 {
		safeX, safeY = h.sceneService.GetSafePoint(mapID)
		pos := domainchar.Position{MapID: mapID, X: safeX, Y: safeY, Direction: 0}
		_ = h.charService.UpdatePosition(ctx.Context, char.ID, pos)
		char.PosX = safeX
		char.PosY = safeY
	}

	char.CurrentHP = effMaxHP / 2
	char.CurrentMP = effMaxMP / 2
	if char.CurrentHP < 1 {
		char.CurrentHP = 1
	}
	if err := h.charService.Save(ctx.Context, char); err != nil {
		h.logger.Warn("Failed to save character after insufficient-gold safe revive", zap.Error(err))
	}
	h.syncRevivedBattleParticipant(ctx, char)

	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Không đủ %d Vàng để mua Hình Nhân, đã tự động hồi sinh tại khu vực an toàn.", goldCost))
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"currentHp": char.CurrentHP,
			"currentMp": char.CurrentMP,
			"hp":        char.CurrentHP,
			"mp":        char.CurrentMP,
			"posX":      safeX,
			"posY":      safeY,
		})
		posUpdate := map[string]interface{}{"cid": char.ID, "posX": safeX, "posY": safeY}
		_ = ctx.Connection.SendCallback("onCharTeleport", posUpdate)
		if h.sceneManager != nil && mapID > 0 {
			h.sceneManager.BroadcastToScene(ctx.Connection.GetChannelID(), mapID, ctx.ConnID, "onCharTeleport", posUpdate)
		}
	}

	return map[string]interface{}{
		"success": false,
		"error":   "insufficient_gold",
		"mode":    "safe_fallback",
	}
}

func (h *Handler) ReliveSwitch(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	h.logger.Debug("Relive switch requested",
		zap.String("character_id", ctx.CharacterID))

	return 1, nil
}
