// RTMP RPC handlers for initDecoratePanel, activeDecoShow, updateActiveDecoShow, addDecoHoleLevelTenTimes, and changeShowLvl.
package dress

import (
	"strconv"

	appdress "mcgame-server/internal/application/dress"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) InitDecoratePanel(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || h.decoHoleService == nil {
		return nil, nil
	}
	state, err := h.decoHoleService.GetDecoHoleState(ctx.Context, charID)
	if err != nil {
		h.logger.Warn("initDecoratePanel failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onInitDecoratePanel", appdress.DecoHoleStateToWire(charID, state))
	}
	return nil, nil
}

func (h *Handler) EquipDecoShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || len(args) < 2 || h.decoHoleService == nil {
		return nil, nil
	}
	showID, okShow := toInt64(args[0])
	pos, okPos := toInt64(args[1])
	if !okShow || !okPos || pos < 1 || pos > 4 {
		return nil, nil
	}
	state, err := h.decoHoleService.EquipDecoShow(ctx.Context, charID, int(showID), int(pos))
	if err != nil {
		h.logger.Warn("equipDecoShow failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	wire := appdress.DecoHoleStateToWire(charID, state)
	h.broadcastDecoToggle(ctx, charID, int(pos), true, wire)
	h.pushStatRefresh(ctx, charID)
	return wire, nil
}

func (h *Handler) EquipOffDecoShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || len(args) < 2 || h.decoHoleService == nil {
		return nil, nil
	}
	showID, okShow := toInt64(args[0])
	pos, okPos := toInt64(args[1])
	if !okShow || !okPos || pos < 1 || pos > 4 {
		return nil, nil
	}
	state, err := h.decoHoleService.EquipOffDecoShow(ctx.Context, charID, int(showID), int(pos))
	if err != nil {
		h.logger.Warn("equipOffDecoShow failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	wire := appdress.DecoHoleStateToWire(charID, state)
	if hole := state.Positions[int(pos)]; hole != nil && hole.Did == 0 {
		h.broadcastDecoToggle(ctx, charID, int(pos), false, wire)
	}
	h.pushStatRefresh(ctx, charID)
	return wire, nil
}

func (h *Handler) HideDecoShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || len(args) < 1 || h.decoHoleService == nil {
		return nil, nil
	}
	pos, okPos := toInt64(args[0])
	if !okPos || pos < 1 || pos > 4 {
		return nil, nil
	}
	state, err := h.decoHoleService.HideDecoShow(ctx.Context, charID, int(pos))
	if err != nil {
		h.logger.Warn("hideDecoShow failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	wire := appdress.DecoHoleStateToWire(charID, state)
	h.broadcastDecoToggle(ctx, charID, int(pos), false, wire)
	return wire, nil
}

func (h *Handler) ShowDecoShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || len(args) < 1 || h.decoHoleService == nil {
		return nil, nil
	}
	pos, okPos := toInt64(args[0])
	if !okPos || pos < 1 || pos > 4 {
		return nil, nil
	}
	state, err := h.decoHoleService.ShowDecoShow(ctx.Context, charID, int(pos))
	if err != nil {
		h.logger.Warn("showDecoShow failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	wire := appdress.DecoHoleStateToWire(charID, state)
	if hole := state.Positions[int(pos)]; hole != nil && hole.Did > 0 {
		h.broadcastDecoToggle(ctx, charID, int(pos), true, wire)
	}
	return wire, nil
}

func (h *Handler) ActiveDecoShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || len(args) < 2 || h.decoHoleService == nil {
		return nil, nil
	}
	showID, okShow := toInt64(args[0])
	pos, okPos := toInt64(args[1])
	if !okShow || !okPos {
		return nil, nil
	}
	res, err := h.decoHoleService.ActiveDecoShow(ctx.Context, charID, int(showID), int(pos))
	if err != nil {
		h.logger.Warn("activeDecoShow failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	if res.GoldSpent > 0 && ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": res.GoldAfter})
	}
	h.pushStatRefresh(ctx, charID)
	wire := appdress.DecoHoleStateToWire(charID, res.State)
	if hole := res.State.Positions[int(pos)]; hole.Visible() && hole.Did == showID {
		h.broadcastDecoToggle(ctx, charID, int(pos), true, wire)
	}
	return wire, nil
}

func (h *Handler) UpdateActiveDecoShow(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || h.decoHoleService == nil {
		return nil, nil
	}
	expired := map[int][]int{}
	if len(args) > 0 {
		if rawMap, okMap := args[0].(map[string]interface{}); okMap {
			for posKey, rawShows := range rawMap {
				pos, err := strconv.Atoi(posKey)
				if err != nil {
					continue
				}
				if showsMap, okS := rawShows.(map[string]interface{}); okS {
					for showKey := range showsMap {
						if sid, errS := strconv.Atoi(showKey); errS == nil && sid > 0 {
							expired[pos] = append(expired[pos], sid)
						}
					}
				}
			}
		}
	}
	res, err := h.decoHoleService.UpdateActiveDecoShow(ctx.Context, charID, expired)
	if err != nil {
		h.logger.Warn("updateActiveDecoShow failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	wire := appdress.DecoHoleStateToWire(charID, res.State)
	for _, pos := range res.RemovedPositions {
		h.broadcastDecoToggle(ctx, charID, pos, false, wire)
	}
	return wire, nil
}

func (h *Handler) AddDecoHoleLevelTenTimes(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || len(args) < 1 || h.decoHoleService == nil {
		return nil, nil
	}
	pos, okPos := toInt64(args[0])
	if !okPos || pos < 1 || pos > 4 {
		return nil, nil
	}
	res, err := h.decoHoleService.AddDecoHoleLevelTenTimes(ctx.Context, charID, int(pos))
	if err != nil {
		h.logger.Warn("addDecoHoleLevelTenTimes failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	if res.SpentDecoSilver > 0 && ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onAddMoney", float64(charID), "decoSilver", float64(-res.SpentDecoSilver), float64(res.DecoSilverAfter))
	}
	h.pushStatRefresh(ctx, charID)
	return h.broadcastUpgradedDeco(ctx, charID, int(pos), res.State), nil
}

func (h *Handler) broadcastUpgradedDeco(ctx *rtmp.RPCContext, charID int64, pos int, state *appdress.DecoHoleState) map[string]interface{} {
	wire := appdress.DecoHoleStateToWire(charID, state)
	if state != nil && state.Positions[pos].Visible() {
		h.broadcastDecoToggle(ctx, charID, pos, true, wire)
	}
	return wire
}

func (h *Handler) ChangeShowLvl(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := h.characterID(ctx)
	if !ok || len(args) < 2 || h.decoHoleService == nil {
		return nil, nil
	}
	showLvl, okLvl := toInt64(args[0])
	pos, okPos := toInt64(args[1])
	if !okLvl || !okPos || pos < 1 || pos > 4 {
		return nil, nil
	}
	res, err := h.decoHoleService.ChangeShowLvl(ctx.Context, charID, int(showLvl), int(pos))
	if err != nil {
		h.logger.Warn("changeShowLvl failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	wire := appdress.DecoHoleStateToWire(charID, res.State)
	if res.ShouldBroadcast {
		h.broadcastDecoToggle(ctx, charID, int(pos), true, wire)
	}
	return wire, nil
}

func (h *Handler) broadcastDecoToggle(ctx *rtmp.RPCContext, charID int64, pos int, on bool, wire map[string]interface{}) {
	var cb string
	switch pos {
	case 1:
		cb = "onDecoHead"
	case 2:
		cb = "onDecoLight"
	case 3:
		cb = "onDecoFoot"
	case 4:
		cb = "onDecoBottom"
	default:
		return
	}
	if on {
		cb += "On"
	} else {
		cb += "Off"
	}
	payload := map[string]interface{}{
		"cid":      float64(charID),
		"decoInfo": wire,
	}
	h.sendAppearanceCallbackToSelfAndScene(ctx, cb, payload)
}

func (h *Handler) pushStatRefresh(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.characters == nil || h.itemService == nil {
		return
	}
	char, err := h.characters.GetCharacter(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	bonuses := h.itemService.AggregateEquipmentStats(ctx.Context, charID)
	rtmputils.SendExpAndLevelUpCallbacksWithEquipment(ctx.Connection, char, 0, false, &bonuses)
	_ = ctx.Connection.SendCallback("onInitViewProp", domainchar.BuildViewPropertiesWithEquipment(char, bonuses))
}
