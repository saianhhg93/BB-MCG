// RTMP handlers for clickShop, limited-time shop, treasure/crit purchases, award-to-goldBind exchange, PM cert exchange, and PM jewel exchange.
package shop

import (
	"strconv"

	appshop "mcgame-server/internal/application/shop"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

const defaultWingCritTemplateID = 4201

func (h *Handler) ClickShop(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	shopID := 0
	if len(args) > 0 {
		shopID = parseIntVal(args[0])
	}
	if shopID > 0 && !appshop.ShopIsEnabled(h.gameData, shopID) {
		if ctx != nil && ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onRedMsg", appshop.ErrShopClosed.Error())
		}
		return 0, nil
	}
	if shopID > 0 && ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onOpenShop", shopID)
	}
	return shopID, nil
}

func (h *Handler) GetLimitTimeShop(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, _ := strconv.ParseInt(ctx.CharacterID, 10, 64)
	items, err := h.shopService.GetLimitTimeShop(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("getLimitTimeShop failed", zap.Error(err))
		return map[string]interface{}{}, nil
	}
	return items, nil
}

func (h *Handler) BuyLimitTimeItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return false, nil
	}
	charID, _ := strconv.ParseInt(ctx.CharacterID, 10, 64)
	slotID := parseIntVal(args[0])
	amount := parseIntVal(args[1])

	res, err := h.shopService.BuyLimitTimeItem(ctx.Context, charID, slotID, amount)
	if err != nil {
		if ctx != nil && ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onRedMsg", "Mua thất bại: "+err.Error())
		}
		return false, nil
	}
	if ctx != nil && ctx.Connection != nil {
		currencyKey := getCurrencyKey(res.CurrencyType)
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{currencyKey: res.NewMoney})
		_ = ctx.Connection.SendCallback("onAddItem", res.ItemData)
		sendPurchaseSlotUpdates(ctx, res)
	}
	return true, nil
}

func (h *Handler) treasureOffer(args []interface{}) (int, int64, bool) {
	if h.treasure == nil || len(args) < 3 {
		return 0, 0, false
	}
	itemID, gold, ok := h.treasure.TreasureOffer(parseIntVal(args[0]))
	if !ok || parseIntVal(args[1]) != 29 || parseIntVal(args[2]) != itemID {
		return 0, 0, false
	}
	return itemID, gold, true
}

func (h *Handler) BuyTreasureItemSer(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, _ := strconv.ParseInt(ctx.CharacterID, 10, 64)
	tplID, gold, ok := h.treasureOffer(args)
	if !ok {
		if ctx != nil && ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onRedMsg", "Vật phẩm này không có trong Tụ Bảo Bồn")
		}
		return false, nil
	}

	res, err := h.shopService.BuySpecialGoldItem(ctx.Context, charID, tplID, 1, gold)
	if err != nil {
		h.logger.Warn("buyTreasureItemSer failed", zap.Int64("char_id", charID), zap.Error(err))
		return false, nil
	}
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": res.NewMoney})
		sendPurchaseSlotUpdates(ctx, res)
	}
	return true, nil
}

func (h *Handler) BuyCritItem(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, _ := strconv.ParseInt(ctx.CharacterID, 10, 64)
	count := 1
	if len(args) > 0 {
		if v := parseIntVal(args[0]); v > 0 {
			count = v
		}
	}

	res, err := h.shopService.BuySpecialGoldItem(ctx.Context, charID, defaultWingCritTemplateID, count, 10)
	if err != nil {
		h.logger.Warn("buyCritItem failed", zap.Int64("char_id", charID), zap.Error(err))
		return false, nil
	}
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": res.NewMoney})
		sendPurchaseSlotUpdates(ctx, res)
		if h.wingItems != nil {
			feed, crit := h.wingItems.WingGrowthItemNums(ctx.Context, charID)
			_ = ctx.Connection.SendCallback("updateCritItemNum", map[string]interface{}{"num1": feed, "num2": crit})
		}
	}
	return true, nil
}

func (h *Handler) ExchangeAwardToGoldBind(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 || h.accountRepo == nil {
		return false, nil
	}
	charID, _ := strconv.ParseInt(ctx.CharacterID, 10, 64)
	accID, err := uuid.Parse(ctx.AccountID)
	if err != nil {
		return false, nil
	}
	amount := int64(parseIntVal(args[0]))
	res, err := h.shopService.ExchangeAwardToGoldBind(ctx.Context, h.accountRepo, accID, charID, amount)
	if err != nil {
		h.logger.Warn("exchangeAwardToGoldBind failed", zap.Int64("char_id", charID), zap.Error(err))
		return false, nil
	}
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onExAwardPointToGoldBind", float64(res.CostAwardPoints))
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"goldBind": res.NewGoldBind})
	}
	return true, nil
}

func (h *Handler) PMCertExchange(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, _ := strconv.ParseInt(ctx.CharacterID, 10, 64)
	certType := 1
	count := 1
	if len(args) >= 1 {
		certType = parseIntVal(args[0])
	}
	if len(args) >= 2 {
		if v := parseIntVal(args[1]); v > 0 {
			count = v
		}
	}
	res, err := h.shopService.PMCertExchange(ctx.Context, charID, certType, count)
	if err != nil {
		h.logger.Warn("pmCertExchange failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"gold":    res.GoldLeft,
			"pmLevel": res.PMLevel,
			"pmExp":   res.NExp,
		})
	}
	return map[string]interface{}{
		"nExp":     float64(res.NExp),
		"daysLeft": res.DaysLeft,
		"pmLevel":  res.PMLevel,
	}, nil
}

func (h *Handler) PMJewelExchage(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return map[string]interface{}{"flag": false}, nil
	}
	charID, _ := strconv.ParseInt(ctx.CharacterID, 10, 64)
	sid := parseIntVal(args[0])
	targetTplID := parseIntVal(args[1])

	res, err := h.shopService.PMJewelExchange(ctx.Context, charID, sid, targetTplID)
	if err != nil {
		h.logger.Warn("pmJewelExchage failed", zap.Int64("char_id", charID), zap.Error(err))
		return map[string]interface{}{"flag": false}, nil
	}
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onDelCharactorSlot", float64(res.RemovedID), res.RemovedSID)
		if res.AddedItem != nil {
			dto := res.AddedItem.ToDTO()
			_ = ctx.Connection.SendCallback("onCreateItemInstance", dto)
			_ = ctx.Connection.SendCallback("onAddCharactorSlot", dto)
		}
	}
	return map[string]interface{}{
		"flag":     true,
		"finalNum": res.FinalNum,
		"finalNme": res.FinalName,
	}, nil
}
