// Phase 5 migrated combat-misc and stub RPCs: inInstanceMap, ex, gg, gtg, uc.
package combat

import (
	"fmt"
	"strings"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
)

const (
	guildMapTemplateID = 49
	ggExchangeRate     = 10
	gtgRewardMoneyBind = 10000
	ucRewardMoneyBind  = 50000
	ucRewardGoldBind   = 50
)

func (h *Handler) InInstanceMap(_ *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return false, nil
	}
	mapID, ok := parsePhase5Int(args[0])
	if !ok || mapID <= 0 {
		return false, nil
	}
	if mapID == guildMapTemplateID {
		return true, nil
	}
	if h.gameData != nil {
		if tpl := h.gameData.GetMap(mapID); tpl != nil && int(tpl.CopyFlag) == 3 {
			return true, nil
		}
	}
	return false, nil
}

func (h *Handler) LegacyEx(_ *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return nil, nil
}

func (h *Handler) ExchangeAccountPointsToGold(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.charService == nil || h.accountRepo == nil || len(args) < 1 {
		return nil, nil
	}
	amount, ok := parsePhase5Int(args[0])
	if !ok || amount <= 0 {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return nil, nil
	}
	acc, err := h.accountRepo.FindByID(ctx.Context, char.AccountID)
	if err != nil || acc == nil || acc.Gold < amount {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Số điểm tài khoản không đủ để quy đổi.")
		return nil, nil
	}
	acc.Gold -= amount
	if err := h.accountRepo.Update(ctx.Context, acc); err != nil {
		return nil, nil
	}
	if _, added := char.AddBasicCurrency(domainchar.BasicCurrencyGold, int64(amount*ggExchangeRate)); !added {
		return nil, nil
	}
	_ = h.charService.Save(ctx.Context, char)
	_ = ctx.Connection.SendCallback("oExS", amount)
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	return nil, nil
}

func (h *Handler) ClaimSystemGift(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.charService == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return nil, nil
	}
	hasGift := false
	var curState map[string]interface{}
	if h.featureRepo != nil {
		if list, err := h.featureRepo.ListCharacterFeatureStates(ctx.Context, charID); err == nil {
			for _, st := range list {
				if st != nil && st.FeatureKey == domainfeature.FeatureDefenderSocial {
					curState = st.State
					if flag, ok := st.State["pendingGift"].(bool); ok && flag {
						hasGift = true
					}
					break
				}
			}
		}
	}
	if !hasGift {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Hiện không có quà hệ thống khả dụng.")
		return nil, nil
	}
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return nil, nil
	}
	_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, int64(gtgRewardMoneyBind))
	_ = h.charService.Save(ctx.Context, char)
	if h.featureRepo != nil {
		if curState == nil {
			curState = map[string]interface{}{}
		}
		curState["pendingGift"] = false
		_ = h.featureRepo.UpsertCharacterFeatureState(ctx.Context, &domainfeature.CharacterFeatureState{
			CharacterID: charID,
			FeatureKey:  domainfeature.FeatureDefenderSocial,
			State:       curState,
		})
	}
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"moneyBind": char.MoneyBind})
	_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Nhận thành công %d Bạc Khóa từ quà hệ thống.", gtgRewardMoneyBind))
	return nil, nil
}

func (h *Handler) RedeemGiftCodeRPC(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.charService == nil || len(args) < 1 {
		return nil, nil
	}
	rawCode, ok := args[0].(string)
	if !ok {
		return nil, nil
	}
	code := strings.ToUpper(strings.TrimSpace(rawCode))
	if len(code) < 6 || len(code) > 12 {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Mã kích hoạt không hợp lệ.")
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	if charID <= 0 {
		return nil, nil
	}
	if h.giftCodeRepo == nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Hệ thống mã quà tặng tạm bảo trì.")
		return nil, nil
	}
	okRedeem, moneyBind, goldBind, itemID, itemQty, err := h.giftCodeRepo.RedeemGiftCodeV2(ctx.Context, code, charID)
	if err != nil || !okRedeem {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Mã kích hoạt đã được sử dụng hoặc không hợp lệ.")
		return nil, nil
	}
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return nil, nil
	}
	if moneyBind > 0 {
		_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, moneyBind)
	}
	if goldBind > 0 {
		_, _ = char.AddBasicCurrency(domainchar.BasicCurrencyGoldBind, goldBind)
	}
	_ = h.charService.Save(ctx.Context, char)
	if itemID > 0 && itemQty > 0 && h.itemService != nil {
		if added, addErr := h.itemService.AddItemWithBind(ctx.Context, charID, itemID, 2, itemQty, true); addErr == nil && added != nil {
			_ = ctx.Connection.SendCallback("onAddCharactorSlot", added.ToDTO())
		}
	}
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
		"moneyBind": char.MoneyBind,
		"goldBind":  char.GoldBind,
	})
	_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("Đổi mã %s thành công: +%d Bạc Khóa, +%d Vàng Khóa.", code, moneyBind, goldBind))
	return nil, nil
}
