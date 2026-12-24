// Open-sourced by BaoLT
// Sub artifact refinement. The ten VIP rounds travel in the push showVipSuccinctPanel {eid, oldPro, resultArr:{vip0..vip9}};
// saving one is onSureSuccinctMW(1, index) and that panel reads the answer only when it carries f.
package magicweapon

import (
	"fmt"

	appitem "mcgame-server/internal/application/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

func (h *Handler) ShowMWInfo(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 1)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	flag, err := h.mwService.SubFlag(ctx.Context, charID, ids[0])
	if err != nil {
		return nil, nil
	}
	return map[string]interface{}{"flag": flagToMap(flag)}, nil
}

func (h *Handler) SucinctMW(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 1)
	if !ok || len(args) < 2 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	keep := parseLockArr(args[1])
	res, err := h.mwService.Refine(ctx.Context, charID, ids[0], keep, boolArg(args, 2), false)
	if err != nil {
		h.refuse(ctx, "succinctMW", res.Outcome, err)
		return nil, nil
	}
	h.push(ctx, res.Outcome)
	return map[string]interface{}{
		"newPro":  flagToMap(res.Rounds[0]),
		"lockArr": []interface{}{keep[0], keep[1], keep[2]},
	}, nil
}

func (h *Handler) SucinctMWByVip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 1)
	if !ok || len(args) < 2 {
		return nil, nil
	}
	res, err := h.mwService.Refine(ctx.Context, charID, ids[0], parseLockArr(args[1]), boolArg(args, 2), true)
	if err != nil {
		h.refuse(ctx, "succinctMWByVip", res.Outcome, err)
		h.showVip(ctx, ids[0], res.Old, nil)
		return nil, nil
	}
	h.push(ctx, res.Outcome)
	rounds := make(map[string]interface{}, len(res.Rounds))
	for i, flag := range res.Rounds {
		rounds[fmt.Sprintf("vip%d", i)] = flagToMap(flag)
	}
	h.showVip(ctx, ids[0], res.Old, rounds)
	return nil, nil
}

func (h *Handler) showVip(ctx *rtmp.RPCContext, itemID int64, old *domainmw.SubFlag, rounds map[string]interface{}) {
	if old == nil || ctx.Connection == nil {
		return
	}
	payload := map[string]interface{}{"eid": itemID, "oldPro": flagToMap(old), "resultArr": nil}
	if rounds != nil {
		payload["resultArr"] = rounds
	}
	_ = ctx.Connection.SendCallback("showVipSuccinctPanel", payload)
}

func (h *Handler) OnSureSuccinctMW(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 1)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	round := 0
	if len(args) >= 2 {
		picked, valid := parseFlexibleInt64(args[1])
		if !valid {
			return nil, pkgerrors.ErrInvalidArgs
		}
		round = int(picked)
	}
	flag, out, err := h.mwService.ConfirmRefine(ctx.Context, charID, ids[0] == 1, round)
	if err != nil {
		h.refuse(ctx, "onSureSuccinctMW", out, err)
		return nil, nil
	}
	if flag == nil {
		return nil, nil
	}
	h.push(ctx, out)
	return map[string]interface{}{"f": true, "flag": flagToMap(flag)}, nil
}

func (h *Handler) ActivateMWPro(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ids, ok := h.idArgs(ctx, args, 2)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	line, out, err := h.mwService.OpenLine(ctx.Context, charID, ids[0], int(ids[1]))
	if err != nil {
		if appitem.RefusalText(err, "") == "Cần kích hoạt 1 dòng thuộc tính" {
			return map[string]interface{}{"f": true, "index": ids[1]}, nil
		}
		h.refuse(ctx, "activateMWPro", out, err)
		return nil, nil
	}
	h.push(ctx, out)
	return map[string]interface{}{"index": ids[1], "flag": lineToMap(line)}, nil
}

func boolArg(args []interface{}, index int) bool {
	if index >= len(args) {
		return false
	}
	value, _ := args[index].(bool)
	return value
}

func parseLockArr(arg interface{}) [3]bool {
	keep := [3]bool{true, true, true}
	list, _ := arg.([]interface{})
	for i := 0; i < len(keep) && i < len(list); i++ {
		if value, ok := list[i].(bool); ok {
			keep[i] = value
		}
	}
	return keep
}

func lineToMap(line *domainmw.SuccinctSlot) map[string]interface{} {
	return map[string]interface{}{"propType": line.PropType, "propVal": line.PropVal}
}

func flagToMap(flag *domainmw.SubFlag) map[string]interface{} {
	out := make(map[string]interface{})
	for i := 0; flag != nil && i < domainmw.SuccinctSlots; i++ {
		if line := flag.Get(i); line != nil {
			out[fmt.Sprintf("succ%d", i)] = lineToMap(line)
		}
	}
	return out
}
