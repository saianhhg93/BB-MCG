// Feather socketing, removal, upgrade, and mixing RTMP handlers.
package wing

import (
	"strconv"

	appwing "mcgame-server/internal/application/wing"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) GetFeatherData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 1 {
		return map[string]interface{}{}, nil
	}
	wingID, ok := toInt64Arg(args[0])
	if !ok {
		return map[string]interface{}{}, nil
	}
	res, opErr := h.wingService.GetFeatherData(ctx.Context, charID, wingID)
	if opErr != nil {
		return map[string]interface{}{}, nil
	}
	return res, nil
}

func (h *Handler) AddWingFeather(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 2 {
		return 0, nil
	}
	wingID, ok := toInt64Arg(args[0])
	if !ok {
		return 0, nil
	}
	rawSets, okMap := args[1].(map[string]interface{})
	if !okMap || rawSets == nil {
		return 0, nil
	}
	sets := make(map[int]appwing.FeatherSlotRef, len(rawSets))
	for k, v := range rawSets {
		holeIdx, parseErr := strconv.Atoi(k)
		if parseErr != nil {
			continue
		}
		sets[holeIdx] = parseSlotRefMap(v)
	}
	count, opErr := h.wingService.AddWingFeather(ctx.Context, charID, wingID, sets)
	if opErr != nil {
		return 0, nil
	}
	if count > 0 {
		h.pushWingStatRefresh(ctx, charID)
	}
	return count, nil
}

func (h *Handler) FeatherDel(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 2 {
		return false, nil
	}
	wingID, ok1 := toInt64Arg(args[0])
	holeIdx, ok2 := toIntArg(args[1])
	if !ok1 || !ok2 {
		return false, nil
	}
	ok, char, opErr := h.wingService.FeatherDel(ctx.Context, charID, wingID, holeIdx)
	if opErr != nil {
		return false, nil
	}
	if ok {
		emitSilverUPP(ctx, char)
		h.pushWingStatRefresh(ctx, charID)
	}
	return ok, nil
}

func (h *Handler) FeatherUpdate(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 4 {
		return map[string]interface{}{"flag": false, "finalNum": 0}, nil
	}
	featherID, ok1 := toInt64Arg(args[0])
	if !ok1 {
		return map[string]interface{}{"flag": false, "finalNum": 0}, nil
	}
	luckID, _ := toInt64Arg(args[1])
	luckBasic, _ := toIntArg(args[2])
	starOnce, _ := toIntArg(args[3])
	tempBagFlag := false
	if len(args) >= 5 {
		tempBagFlag = toBoolArg(args[4])
	}
	res, opErr := h.wingService.FeatherUpdate(ctx.Context, charID, featherID, luckID, luckBasic, starOnce, tempBagFlag)
	if opErr != nil {
		return map[string]interface{}{"flag": false, "finalNum": 0}, nil
	}
	return res, nil
}

func (h *Handler) FeatherMix(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 2 {
		return map[string]interface{}{"f": false, "fid": -1}, nil
	}
	formulaRef := parseSlotRefMap(args[0])
	rawFeathers, _ := args[1].(map[string]interface{})
	featherRefs := make(map[string]appwing.FeatherSlotRef)
	for k, v := range rawFeathers {
		featherRefs[k] = parseSlotRefMap(v)
	}
	var luckyID int64
	var luckyNum int
	var luckyBinded bool
	if len(args) >= 3 {
		luckyID, _ = toInt64Arg(args[2])
	}
	if len(args) >= 4 {
		luckyNum, _ = toIntArg(args[3])
	}
	if len(args) >= 5 {
		luckyBinded = toBoolArg(args[4])
	}
	res, opErr := h.wingService.FeatherMix(ctx.Context, charID, formulaRef, featherRefs, luckyID, luckyNum, luckyBinded)
	if opErr != nil {
		return map[string]interface{}{"f": false, "fid": -1}, nil
	}
	return res, nil
}
