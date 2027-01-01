// Paid gift packages ("Cần dùng X Vàng để mở") and the per-character lock shared by every package RPC.
// Flow for random or fixed contents: useItem -> usePackageByMoney(gold, price, sid) confirm dialog -> onUsePackageByMoney(sid).
// Flow for choose-one contents: useItem -> MultiItemPanel -> selMultiItemByIdx charges the price.
// Gold and bag space are checked before anything is taken; a failed opening refunds the price.
package item

import (
	"errors"
	"fmt"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	appmystre "mcgame-server/internal/application/mysterytreasure"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) lockCharacterItems(charID int64) func() {
	return h.itemService.LockCharacter(charID)
}

func (h *Handler) packageCost(templateID int) int64 {
	if h.gameData == nil {
		return 0
	}
	return appitem.PackageOpenCost(h.gameData.GetItem(templateID))
}

func (h *Handler) notify(ctx *rtmp.RPCContext, message string) {
	if ctx != nil && ctx.Connection != nil {
		_ = h.sendCallback(ctx.Connection, "onSystemMidMsgOrNote", message)
	}
}

func (h *Handler) notifyPackageError(ctx *rtmp.RPCContext, err error) {
	if msg, limited := appitem.DailyUseLimitMessage(err); limited {
		h.notify(ctx, msg)
		return
	}
	switch {
	case pkgerrors.Is(err, pkgerrors.ErrInventoryFull):
		h.notify(ctx, "Túi đồ hoặc túi pet không đủ chỗ trống!")
	case pkgerrors.Is(err, appitem.ErrClassRequired):
		h.notify(ctx, "Bạn cần chọn nghề trước khi mở túi quà này!")
	case pkgerrors.Is(err, appitem.ErrMountPermanent):
		h.notify(ctx, "Bạn đã sở hữu vĩnh viễn thú cưỡi này, túi quà được giữ lại!")
	case pkgerrors.Is(err, pkgerrors.ErrInsufficientLevel):
		h.notify(ctx, "Cấp độ không đủ!")
	case errors.Is(err, appmystre.ErrAllThreeStarUnlocked):
		h.notify(ctx, "Bạn đã kích hoạt đủ toàn bộ Bí Bảo 3 sao loại này!")
	default:
		h.notify(ctx, "Không thể mở túi quà, vui lòng thử lại!")
	}
}

func (h *Handler) preparePaidPackage(ctx *rtmp.RPCContext, char *domainchar.Character, it *domainitem.Item) (interface{}, bool) {
	cost := h.packageCost(it.TemplateID)
	if cost <= 0 {
		return nil, false
	}
	if appmystre.IsBiDien(it.TemplateID) && h.gameData != nil {
		if err := h.itemService.CheckMysteryCodexAvailable(ctx.Context, char, h.gameData.GetItem(it.TemplateID)); err != nil {
			h.notifyPackageError(ctx, err)
			return map[string]interface{}{"success": false}, true
		}
	}
	if char.Gold < cost {
		h.notify(ctx, fmt.Sprintf("Không đủ Vàng! Cần %d Vàng để mở.", cost))
		return map[string]interface{}{"success": false}, true
	}
	if h.itemService.IsChoicePackage(h.gameData.GetItem(it.TemplateID)) {
		h.notify(ctx, fmt.Sprintf("Chọn phần thưởng để mở, phí %d Vàng.", cost))
		return nil, false
	}
	_ = h.sendCallback(ctx.Connection, "usePackageByMoney", "gold", float64(cost), float64(it.CalculateSID()))
	return map[string]interface{}{"success": true}, true
}

func (h *Handler) chargePackage(ctx *rtmp.RPCContext, char *domainchar.Character, cost int64) bool {
	if cost <= 0 {
		return true
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
		h.notify(ctx, fmt.Sprintf("Không đủ Vàng! Cần %d Vàng để mở.", cost))
		return false
	}
	if err := h.charService.Update(ctx.Context, char); err != nil {
		char.AddBasicCurrency(domainchar.BasicCurrencyGold, cost)
		h.logger.Error("Failed to charge gift package", zap.Int64("character_id", char.ID), zap.Error(err))
		return false
	}
	return true
}

func (h *Handler) refundPackage(ctx *rtmp.RPCContext, char *domainchar.Character, cost int64) {
	if cost <= 0 {
		return
	}
	char.AddBasicCurrency(domainchar.BasicCurrencyGold, cost)
	if err := h.charService.Update(ctx.Context, char); err != nil {
		h.logger.Error("Failed to refund gift package", zap.Int64("character_id", char.ID), zap.Int64("gold", cost), zap.Error(err))
	}
}

func (h *Handler) pushMinusGold(ctx *rtmp.RPCContext, char *domainchar.Character, cost int64) {
	if cost > 0 {
		_ = h.sendCallback(ctx.Connection, "onMinusMoney", float64(char.ID), "gold", float64(cost), float64(char.Gold))
	}
}

func (h *Handler) pushPackageSlot(ctx *rtmp.RPCContext, charID, itemID int64, slotSID int) {
	left, err := h.itemService.GetItemByID(ctx.Context, charID, itemID)
	if err == nil && left != nil && left.StackCount > 0 {
		_ = h.sendCallback(ctx.Connection, "onAddCharactorSlot", h.itemDTO(left))
	} else if slotSID > 0 {
		_ = h.sendCallback(ctx.Connection, "onDelCharactorSlot", float64(itemID), float64(slotSID))
	}
}

func (h *Handler) OnUsePackageByMoney(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 1 || h.charService == nil || h.itemService == nil {
		return false, nil
	}
	sid, ok := parseFlexibleInt64(args[0])
	if !ok || sid < 0 {
		return false, nil
	}
	defer h.lockCharacterItems(charID)()

	slotType, slotIdx := domainitem.ParseSID(int(sid))
	box, err := h.itemService.GetItemInSlot(ctx.Context, charID, slotType, slotIdx)
	if err != nil || box == nil || box.IsEquipment() {
		return false, nil
	}
	cost := h.packageCost(box.TemplateID)
	if cost <= 0 || h.gameData == nil {
		return false, nil
	}
	tpl := h.gameData.GetItem(box.TemplateID)
	if h.itemService.IsChoicePackage(tpl) {
		return false, nil
	}
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return false, nil
	}
	if appmystre.IsBiDien(box.TemplateID) {
		if err := h.itemService.CheckMysteryCodexAvailable(ctx.Context, char, tpl); err != nil {
			h.notifyPackageError(ctx, err)
			return false, nil
		}
	} else if err := h.itemService.CheckPackageCapacity(ctx.Context, char, tpl); err != nil {
		h.notifyPackageError(ctx, err)
		return false, nil
	}
	if !h.chargePackage(ctx, char, cost) {
		return false, nil
	}

	_, result, err := h.itemService.UseItem(ctx.Context, char, box.ID, &appitem.UseContext{})
	if err != nil {
		h.logger.Warn("onUsePackageByMoney failed", zap.Int64("char_id", charID), zap.Error(err))
		h.refundPackage(ctx, char, cost)
		h.notifyPackageError(ctx, err)
		return false, nil
	}
	if err := h.charService.Update(ctx.Context, char); err != nil {
		h.logger.Error("Failed to update character after paid package", zap.Error(err))
	}
	h.pushMinusGold(ctx, char, cost)
	h.pushPackageSlot(ctx, charID, box.ID, int(sid))
	h.sendEffectCallbacks(ctx, result, char)
	if h.eventBus != nil {
		h.eventBus.EmitItemUsed(ctx.Context, charID, int64(box.TemplateID), 1)
	}
	return true, nil
}

func (h *Handler) findPackageItem(ctx *rtmp.RPCContext, charID, slotID int64) *domainitem.Item {
	if h.gameData == nil {
		return nil
	}
	it, err := h.itemService.GetItemByID(ctx.Context, charID, slotID)
	if err != nil || it == nil {
		slotType, slotIdx := domainitem.ParseSID(int(slotID))
		it, err = h.itemService.GetItemInSlot(ctx.Context, charID, slotType, slotIdx)
		if err != nil || it == nil {
			return nil
		}
	}
	if it.IsEquipment() || !it.IsConsumable() || !appitem.IsPackageTemplate(h.gameData.GetItem(it.TemplateID)) {
		return nil
	}
	return it
}

func (h *Handler) openPackageBatch(ctx *rtmp.RPCContext, char *domainchar.Character, box *domainitem.Item, count int) (interface{}, error) {
	if count <= 0 || box.StackCount < count {
		return rtmp.ErrorToResponse(pkgerrors.ErrInsufficientItems), nil
	}
	tpl := h.gameData.GetItem(box.TemplateID)
	if h.packageCost(box.TemplateID) > 0 || h.itemService.IsChoicePackage(tpl) {
		h.notify(ctx, "Túi này phải mở từng cái một!")
		return rtmp.ErrorToResponse(pkgerrors.ErrCannotUseItem), nil
	}
	sid := int(box.CalculateSID())
	templateID := box.TemplateID
	opened := 0
	needInitViewProp := false
	var openErr error
	for ; opened < count; opened++ {
		_, result, err := h.itemService.UseItem(ctx.Context, char, box.ID, &appitem.UseContext{})
		if err != nil {
			openErr = err
			break
		}
		if consumed, ok := result["consumed"].(bool); ok && !consumed {
			h.sendEffectCallbacks(ctx, result, char)
			break
		}
		if opened < count-1 {
			delete(result, "message")
		}
		if refresh, _ := result["refresh_character_view"].(bool); refresh || resultNeedsInitViewProp(result) {
			needInitViewProp = true
		}
		result["defer_init_view_prop"] = true
		h.sendEffectCallbacks(ctx, result, char)
	}
	if opened == 0 {
		if openErr == nil {
			return map[string]interface{}{"success": false, "count": 0}, nil
		}
		h.notifyPackageError(ctx, openErr)
		return rtmp.ErrorToResponse(openErr), nil
	}
	if err := h.charService.Update(ctx.Context, char); err != nil {
		h.logger.Error("Failed to update character after opening packages", zap.Error(err))
	}
	if needInitViewProp {
		rtmputils.RefreshAndPushCharacterStats(ctx, h.itemService, char)
	}
	if openErr != nil {
		h.notifyPackageError(ctx, openErr)
	}
	h.pushPackageSlot(ctx, char.ID, box.ID, sid)
	if h.eventBus != nil {
		h.eventBus.EmitItemUsed(ctx.Context, char.ID, int64(templateID), opened)
	}
	return map[string]interface{}{"success": true, "count": opened}, nil
}
