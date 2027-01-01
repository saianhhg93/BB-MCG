// Giftcode RPC handler (`uc`): delegates redemption to app/giftcode and emits standard client callbacks.
package combat

import (
	"errors"

	appgiftcode "mcgame-server/internal/application/giftcode"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func (h *Handler) RedeemGiftCodeRPC(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || len(args) < 1 {
		return nil, nil
	}
	rawCode, ok := args[0].(string)
	if !ok {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return nil, nil
	}
	if h.giftCodeService == nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Hệ thống mã quà tặng tạm bảo trì.")
		return nil, nil
	}

	res, err := h.giftCodeService.Redeem(ctx.Context, charID, rawCode)
	if err != nil {
		var refusal *appgiftcode.RefusalError
		if errors.As(err, &refusal) {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", refusal.Message)
			return nil, nil
		}
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể đổi mã quà tặng, vui lòng thử lại sau.")
		return nil, nil
	}

	for _, c := range res.Currencies {
		if c.ClientKey == "" || c.Delta <= 0 {
			continue
		}
		_ = ctx.Connection.SendCallback("onAddMoney", float64(charID), c.ClientKey, float64(c.Delta), c.Total)
	}

	if res.ExpGained > 0 && res.Character != nil {
		rtmputils.SendExpAndLevelUpWithRefresh(ctx.Context, ctx.Connection, h.itemService, res.Character, res.ExpGained, res.LeveledUp)
	}

	for _, it := range res.Items {
		if it.DTO != nil {
			_ = ctx.Connection.SendCallback("onAddCharactorSlot", it.DTO)
		}
		noticeColor := domainitem.PopupNoticeColor(it.Item.ItemType, it.ColorCode)
		displayName := it.Name
		if it.TableType == 19 && it.DTO != nil {
			displayName = domainitem.FormatEquipmentDisplayNameWithCurrentForKind(it.Name, it.DTO["preNameType"], it.ColorCode, it.Kind)
		}
		_ = ctx.Connection.SendCallback("onAddItem", domainitem.BuildAddItemNotice(
			it.Item.TemplateID,
			it.AddedQty,
			it.AddedQty,
			noticeColor,
			it.TableType,
			displayName,
			it.Kind,
		))
	}

	_ = ctx.Connection.SendCallback("onSystemMidMsg", res.Message)
	return nil, nil
}
