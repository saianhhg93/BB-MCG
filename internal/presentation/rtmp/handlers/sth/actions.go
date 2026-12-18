// Secret Treasure Hunt auto-play, dice purchase, trap release, and friend help RTMP actions.
package sth

import (
	"strconv"

	appsth "mcgame-server/internal/application/sth"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) GetSecretTreasureHuntLiJiGold(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return true, nil
	}
	goldCost := h.service.GetLiJiGold(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("onSetSecTreaHuntGold", goldCost)
	return true, nil
}

func (h *Handler) AutoPlaySecretTreasureHunt(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 1 {
		return true, nil
	}
	count, ok := parseSTHInt(args[0])
	if !ok {
		return true, nil
	}
	step, started := h.service.StartAutoPlay(ctx.Context, ctx.Connection.GetCharacterID(), count)
	if !started {
		_ = ctx.Connection.SendCallback("onSTHSysMidNote", 15)
		return true, nil
	}
	_ = ctx.Connection.SendCallback("onSetSecTreaHuntAutoPlay", true)
	_ = ctx.Connection.SendCallback("onSecTreaHuntAutoPlay", step)
	return true, nil
}

func (h *Handler) AutoPlaySecretTreasureHuntLiJi(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return true, nil
	}
	char, _, errCode := h.service.AutoLiJiFinish(ctx.Context, ctx.Connection.GetCharacterID())
	if errCode > 0 {
		_ = ctx.Connection.SendCallback("onSTHSysMidNote", errCode)
		return true, nil
	}
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"gold":      char.Gold,
			"moneyBind": char.MoneyBind,
			"exp":       char.CumulativeExpCapped(),
		})
	}
	_ = ctx.Connection.SendCallback("onSetSecTreaHuntAutoPlay", false)
	return true, nil
}

func (h *Handler) AutoSecretTeasureHuntComplete(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return true, nil
	}
	step, more := h.service.AutoStepComplete(ctx.Context, ctx.Connection.GetCharacterID())
	if step > 0 {
		_ = ctx.Connection.SendCallback("onSecTreaHuntAutoPlay", step)
	}
	if !more {
		_ = ctx.Connection.SendCallback("onSetSecTreaHuntAutoPlay", false)
	}
	return true, nil
}

func (h *Handler) StopAutoPlaySecretTreasureHunt(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return true, nil
	}
	h.service.StopAutoPlay(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("onSetSecTreaHuntAutoPlay", false)
	return true, nil
}

func (h *Handler) BuySecTreaHuntSZ(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	diceType, ok1 := parseSTHInt(args[0])
	count, ok2 := parseSTHInt(args[1])
	if !ok1 || !ok2 {
		return nil, nil
	}
	char, szObj, errCode := h.service.BuyDice(ctx.Context, ctx.Connection.GetCharacterID(), diceType, count)
	if errCode > 0 {
		_ = ctx.Connection.SendCallback("onSTHSysMidNote", errCode)
		return nil, nil
	}
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	if szObj != nil {
		_ = ctx.Connection.SendCallback("onSetSecTreaHuntSZnum", szObj)
	}
	return nil, nil
}

func (h *Handler) FriendSecTreaHuntJiechu(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	h.service.ReleaseTrapByFriend(ctx.Context, ctx.Connection.GetCharacterID())
	_ = ctx.Connection.SendCallback("onSetSecTreaHuntCanPlay", true, 0)
	_ = ctx.Connection.SendCallback("onSTHSysMidNote", 30)
	return nil, nil
}

func (h *Handler) GetTreaHuntJiechuGold(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSetSecTreaHuntJieChuGold", appsth.STHJiechuGold)
	}
	return nil, nil
}

func (h *Handler) SecTreaHuntGoldJiechu(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil {
		return nil, nil
	}
	char, errCode := h.service.ReleaseTrapByGold(ctx.Context, ctx.Connection.GetCharacterID())
	if errCode > 0 {
		_ = ctx.Connection.SendCallback("onSTHSysMidNote", errCode)
		return nil, nil
	}
	if char != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	_ = ctx.Connection.SendCallback("onSetSecTreaHuntCanPlay", true, 0)
	return nil, nil
}

func (h *Handler) SetSTHIfCheck(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.service == nil || len(args) < 2 {
		return nil, nil
	}
	diceType, ok := parseSTHInt(args[0])
	if !ok {
		return nil, nil
	}
	checked := false
	switch v := args[1].(type) {
	case bool:
		checked = v
	case int:
		checked = v != 0
	case float64:
		checked = v != 0
	}
	obj := h.service.SetCheck(ctx.Context, ctx.Connection.GetCharacterID(), diceType, checked)
	_ = ctx.Connection.SendCallback("onSetSecTreaHuntIfCheck", obj)
	return nil, nil
}

func (h *Handler) STHCancelTrip(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || len(args) < 2 {
		return nil, nil
	}
	fromID, ok := parseSTHInt64(args[0])
	if !ok || fromID <= 0 {
		return nil, nil
	}
	accepted := false
	switch v := args[1].(type) {
	case bool:
		accepted = v
	case int:
		accepted = v != 0
	case int64:
		accepted = v != 0
	case float64:
		accepted = v != 0
	}
	if accepted && h.rtmpServer != nil {
		if fromConn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(fromID, 10)); fromConn != nil {
			_ = fromConn.SendCallback("STHcancelTripResult")
		}
	}
	return nil, nil
}

func (h *Handler) STHForHelp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || len(args) < 1 || h.rtmpServer == nil {
		return nil, nil
	}
	targetID, ok := parseSTHInt64(args[0])
	if !ok || targetID <= 0 {
		return nil, nil
	}
	selfID := ctx.Connection.GetCharacterID()
	requesterName := "Hảo hữu"
	if h.service != nil {
		requesterName = h.service.GetCharName(ctx.Context, selfID)
	}
	if targetConn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(targetID, 10)); targetConn != nil {
		_ = targetConn.SendCallback("OnSTHForHelp", requesterName, float64(selfID))
	}
	return nil, nil
}
