// RTMP handlers for equipment Sublimation, Restrain, QiLing, and ChongZhu operations.
package item

import (
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) SublimeEquip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 3 {
		return nil, nil
	}
	equID, okEqu := parseFlexibleInt64(args[0])
	dustID, _ := parseFlexibleInt64(args[1])
	autoBuy, _ := parseFlexibleBool(args[2])
	if !okEqu || equID <= 0 {
		return nil, nil
	}
	return h.execSublime(ctx, charID, equID, dustID, autoBuy)
}

func (h *Handler) OnValidateSublime(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 2 {
		return nil, nil
	}
	equID, okEqu := parseFlexibleInt64(args[0])
	dustID, _ := parseFlexibleInt64(args[1])
	if !okEqu || equID <= 0 {
		return nil, nil
	}
	return h.execSublime(ctx, charID, equID, dustID, true)
}

func (h *Handler) execSublime(ctx *rtmp.RPCContext, charID, equID, dustID int64, autoBuy bool) (interface{}, error) {
	res, err := h.itemService.SublimeEquip(ctx.Context, charID, equID, dustID, autoBuy)
	if err != nil {
		h.refuseAdvanced(ctx, "sublimeEquip", ledgerOf(res), err)
		return nil, nil
	}
	if res.NeedConfirm > 0 {
		if ctx != nil && ctx.Connection != nil {
			_ = h.sendCallback(ctx.Connection, "validateSublime", float64(equID), float64(dustID), res.NeedConfirm)
		}
		return nil, nil
	}
	h.pushAdvanced(ctx, charID, res.Ledger, res.Wallet, res.Equip)
	out := map[string]interface{}{
		"itemId":  float64(res.Equip.ID),
		"flagStr": res.FlagStr,
	}
	if res.DustRemaining != nil {
		out["num"] = *res.DustRemaining
	}
	return out, nil
}

func (h *Handler) RestrainEquip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 4 {
		return nil, nil
	}
	equID, okEqu := parseFlexibleInt64(args[0])
	dustID, _ := parseFlexibleInt64(args[1])
	elem, okElem := parseFlexibleInt64(args[2])
	autoBuy, _ := parseFlexibleBool(args[3])
	if !okEqu || !okElem || equID <= 0 {
		return nil, nil
	}
	return h.execRestrain(ctx, charID, equID, dustID, int(elem), autoBuy)
}

func (h *Handler) OnValidateRestrain(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 2 {
		return nil, nil
	}
	equID, okEqu := parseFlexibleInt64(args[0])
	elem, okElem := parseFlexibleInt64(args[1])
	if !okEqu || !okElem || equID <= 0 {
		return nil, nil
	}
	return h.execRestrain(ctx, charID, equID, 0, int(elem), true)
}

func (h *Handler) execRestrain(ctx *rtmp.RPCContext, charID, equID, dustID int64, elem int, autoBuy bool) (interface{}, error) {
	res, err := h.itemService.RestrainEquip(ctx.Context, charID, equID, dustID, elem, autoBuy)
	if err != nil {
		h.refuseAdvanced(ctx, "restrainEquip", ledgerOf(res), err)
		return nil, nil
	}
	if res.NeedConfirm > 0 {
		if ctx != nil && ctx.Connection != nil {
			_ = h.sendCallback(ctx.Connection, "validateRestrain", float64(equID), elem)
		}
		return nil, nil
	}
	h.pushAdvanced(ctx, charID, res.Ledger, res.Wallet, res.Equip)
	out := map[string]interface{}{
		"itemId":  float64(res.Equip.ID),
		"flagStr": res.FlagStr,
	}
	if res.DustRemaining != nil {
		out["num"] = *res.DustRemaining
	}
	return out, nil
}

func (h *Handler) GetQiLingProp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil {
		return rtmp.NullResult, nil
	}
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 1 {
		return rtmp.NullResult, nil
	}
	equID, ok := parseFlexibleInt64(args[0])
	if !ok || equID <= 0 {
		return rtmp.NullResult, nil
	}
	props, err := h.itemService.GetQiLingProp(ctx.Context, charID, equID)
	if err != nil || len(props) == 0 {
		return rtmp.NullResult, nil
	}
	return props, nil
}

func (h *Handler) UpdateQiLingProp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 1 {
		return true, nil
	}
	equID, ok := parseFlexibleInt64(args[0])
	if !ok || equID <= 0 {
		return true, nil
	}
	autoBuy := false
	if len(args) >= 2 {
		if s, okStr := args[1].(string); okStr && s == "auto" {
			autoBuy = true
		}
	}
	res, err := h.itemService.UpdateQiLingProp(ctx.Context, charID, equID, autoBuy)
	if err != nil {
		h.refuseAdvanced(ctx, "updateQiLingProp", qiLingLedgerOf(res), err)
		return true, nil
	}
	h.pushAdvanced(ctx, charID, res.Ledger, res.Wallet, res.Equip)
	if ctx != nil && ctx.Connection != nil {
		_ = h.sendCallback(ctx.Connection, "onQiLingRes", res.Props)
	}
	return true, nil
}

func (h *Handler) GetChongZhuProp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.GetQiLingProp(ctx, args)
}

func (h *Handler) UpdateChongZhu(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil || len(args) < 1 {
		return true, nil
	}
	equID, ok := parseFlexibleInt64(args[0])
	if !ok || equID <= 0 {
		return true, nil
	}
	var locks [3]bool
	for i := 0; i < 3; i++ {
		if len(args) > 1+i {
			if s, okStr := args[1+i].(string); okStr && s == "lock" {
				locks[i] = true
			}
		}
	}
	autoBuy := false
	if len(args) >= 5 {
		if s, okStr := args[4].(string); okStr && s == "auto" {
			autoBuy = true
		}
	}
	res, err := h.itemService.UpdateChongZhu(ctx.Context, charID, equID, locks, autoBuy)
	if err != nil {
		h.refuseAdvanced(ctx, "updateChongZhu", qiLingLedgerOf(res), err)
		return true, nil
	}
	h.pushAdvanced(ctx, charID, res.Ledger, res.Wallet, res.Equip)
	if ctx != nil && ctx.Connection != nil {
		_ = h.sendCallback(ctx.Connection, "onChongZhuRes", map[string]interface{}{
			"cz":  res.Props,
			"use": res.Props,
		})
	}
	return true, nil
}

func ledgerOf(res *appitem.SublimeResult) *appitem.Ledger {
	if res == nil {
		return nil
	}
	return res.Ledger
}

func qiLingLedgerOf(res *appitem.QiLingResult) *appitem.Ledger {
	if res == nil {
		return nil
	}
	return res.Ledger
}

func (h *Handler) refuseAdvanced(ctx *rtmp.RPCContext, method string, ledger *appitem.Ledger, err error) {
	h.logger.Warn("Advanced equipment step refused", zap.String("method", method), zap.String("char_id", ctx.CharacterID), zap.Error(err))
	if ledger != nil {
		rtmputils.SendLedger(ctx.Connection, ledger, h.itemDTO)
	}
	h.notify(ctx, appitem.RefusalText(err, noticeCraftFailed))
}

func (h *Handler) pushAdvanced(ctx *rtmp.RPCContext, charID int64, ledger *appitem.Ledger, wallet map[string]interface{}, gear *domainitem.Item) {
	if ctx.Connection == nil {
		return
	}
	rtmputils.SendLedger(ctx.Connection, ledger, h.itemDTO)
	if len(wallet) > 0 {
		_ = h.sendCallback(ctx.Connection, "onUPP", wallet)
	}
	_ = h.sendCallback(ctx.Connection, "onAddCharactorSlot", h.itemDTO(gear))
	h.refreshWornGear(ctx, charID, gear)
}
