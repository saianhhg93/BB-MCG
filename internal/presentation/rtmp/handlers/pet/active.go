// Evolution Book (PetHandbook / Activity 29) RTMP handlers: activePet and activePetGold.
package pet

import (
	"errors"

	apppet "mcgame-server/internal/application/pet"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func parseHandbookArgs(args []interface{}) (int, int, string) {
	if len(args) == 0 || args[0] == nil {
		return 0, 0, "gold"
	}
	obj, ok := args[0].(map[string]interface{})
	if !ok {
		return 0, 0, "gold"
	}
	pid := readAnyInt(obj["pid"])
	num := readAnyInt(obj["num"])
	moneyType := "gold"
	if s, ok := obj["moneyType"].(string); ok && s != "" {
		moneyType = s
	}
	return pid, num, moneyType
}

func readAnyInt(raw interface{}) int {
	switch v := raw.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	default:
		return 0
	}
}

func (h *Handler) sendHandbookError(ctx *rtmp.RPCContext, err error) {
	if ctx == nil || ctx.Connection == nil {
		return
	}
	var msg string
	switch {
	case errors.Is(err, apppet.ErrHandbookAlreadyActivated):
		msg = "Thú cưng này trong Sách Tiến Hóa đã được kích hoạt."
	case errors.Is(err, apppet.ErrHandbookInsufficientNLTN):
		msg = "Không đủ Năng Lượng Tự Nhiên (NLTN)."
	case errors.Is(err, apppet.ErrHandbookVIPRequired):
		msg = "Cần VIP để kích hoạt nhanh bằng Vàng."
	case errors.Is(err, apppet.ErrHandbookInsufficientGold):
		msg = "Không đủ Vàng để kích hoạt."
	default:
		msg = "Không thể kích hoạt Sách Tiến Hóa."
	}
	_ = ctx.Connection.SendCallback("onSystemMidMsg", msg)
}

func (h *Handler) ActivePet(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	pid, num, _ := parseHandbookArgs(args)
	res, err := h.petService.ActivateHandbookPet(ctx.Context, characterID, pid, num)
	if err != nil {
		h.logger.Debug("ActivePet failed", zap.Int64("character_id", characterID), zap.Int("pid", pid), zap.Error(err))
		h.sendHandbookError(ctx, err)
		return map[string]interface{}{}, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"npPnt": res.Balance})
		_ = ctx.Connection.SendCallback("updateActivatePetObj", res.FullState)
	}
	if res.NewlyActivated {
		h.refreshActivePetProp(ctx, characterID)
	}
	return map[string]interface{}{
		"pid":        res.PID,
		"activedNum": res.ActivedNum,
		"actived":    res.Actived,
	}, nil
}

func (h *Handler) ActivePetGold(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	pid, _, moneyType := parseHandbookArgs(args)
	res, err := h.petService.ActivateHandbookPetByGold(ctx.Context, characterID, pid, moneyType)
	if err != nil {
		h.logger.Debug("ActivePetGold failed", zap.Int64("character_id", characterID), zap.Int("pid", pid), zap.Error(err))
		h.sendHandbookError(ctx, err)
		return map[string]interface{}{}, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{res.MoneyType: res.Balance})
		_ = ctx.Connection.SendCallback("updateActivatePetObj", res.FullState)
	}
	if res.NewlyActivated {
		h.refreshActivePetProp(ctx, characterID)
	}
	return map[string]interface{}{
		"pid":        res.PID,
		"activedNum": res.ActivedNum,
		"actived":    res.Actived,
	}, nil
}
