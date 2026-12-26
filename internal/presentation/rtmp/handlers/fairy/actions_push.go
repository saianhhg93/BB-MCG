// Open-sourced by BaoLT

// Fairy null-responder RPC actions that push named callbacks plus the skin
// responder-result actions and shared wire helpers.
//
//	changeFairyState -> onUpdateFairy {id,'state',value} + onFairyOn/onFairyOff to the player and the scene
//	delFairy         -> onDelFairy id (+ onFairyOff when it was guarding)
//	fairySkillConfigChange -> stored silently (no push)
//	getFairyResAndList / setFairyResList -> {actFairy,actFairyList}; a refused unlock answers with the unchanged list,
//	                    because the clients replace theirs with whatever comes back
//	setFairyRes -> {type,tid}
package fairy

import (
	"errors"
	"strconv"

	appfairy "mcgame-server/internal/application/fairy"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func skillWire(res *appfairy.SkillResult) map[string]interface{} {
	return map[string]interface{}{
		"flag":   res.Flag,
		"id":     res.ID,
		"sindex": res.Sindex,
		"skill":  res.Skill,
	}
}

func (h *Handler) ChangeState(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	fairyID, ok1 := int64Arg(args, 0)
	newState, ok2 := intArg(args, 1)
	if !ok1 || !ok2 {
		return nil, nil
	}
	res, err := h.service.ChangeState(ctx.Context, charID, fairyID, newState)
	if err != nil {
		h.logger.Warn("changeFairyState failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	for _, restedID := range res.Rested {
		h.push(ctx, "onUpdateFairy", restedID, "state", "0")
	}
	if res.Bound {
		h.pushFairyValue(ctx, res.FairyID, "binded", 1)
	}
	h.push(ctx, "onUpdateFairy", res.FairyID, "state", strconv.Itoa(res.State))
	if res.State == 1 && res.ResCode > 0 {
		h.showFollower(ctx, charID, map[string]interface{}{"resCode": res.ResCode})
	} else {
		h.showFollower(ctx, charID, nil)
	}
	h.pushOwnerStats(ctx, charID)
	return nil, nil
}

func (h *Handler) showFollower(ctx *rtmp.RPCContext, charID int64, visual map[string]interface{}) {
	method, payload := "onFairyOff", interface{}(charID)
	if visual != nil {
		method, payload = "onFairyOn", map[string]interface{}{"cid": charID, "fairy": visual}
	}
	h.push(ctx, method, payload)
	if h.sceneManager == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	if roomID, _ := ctx.Connection.GetSceneInfo(); roomID != 0 {
		h.sceneManager.BroadcastToScene(ctx.Connection.GetChannelID(), roomID, ctx.ConnID, method, payload)
	}
}

func (h *Handler) DelFairy(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	fairyID, ok1 := int64Arg(args, 0)
	if !ok1 {
		return nil, nil
	}
	wasGuarding, err := h.service.Delete(ctx.Context, charID, fairyID)
	if err != nil {
		h.logger.Warn("delFairy failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	h.push(ctx, "onDelFairy", fairyID)
	if wasGuarding {
		h.showFollower(ctx, charID, nil)
		h.pushOwnerStats(ctx, charID)
	}
	return nil, nil
}

func (h *Handler) SkillConfigChange(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	fairyID, ok1 := int64Arg(args, 0)
	config := configArg(args, 1)
	if !ok1 {
		return nil, nil
	}
	if err := h.service.SetSkillConfig(ctx.Context, charID, fairyID, config); err != nil {
		h.logger.Warn("fairySkillConfigChange failed", zap.Int64("char_id", charID), zap.Error(err))
	}
	return nil, nil
}

func (h *Handler) GetResAndList(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return emptySkin(), nil
	}
	res, err := h.service.GetResAndList(ctx.Context, charID)
	if err != nil {
		h.logger.Error("getFairyResAndList failed", zap.Int64("char_id", charID), zap.Error(err))
		return emptySkin(), nil
	}
	return res, nil
}

func (h *Handler) SetRes(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return nil, nil
	}
	tid, ok1 := intArg(args, 0)
	resType, ok2 := intArg(args, 1)
	if !ok1 || !ok2 {
		return nil, nil
	}
	res, err := h.service.SetRes(ctx.Context, charID, tid, resType)
	if err != nil {
		h.logger.Warn("setFairyRes failed", zap.Int64("char_id", charID), zap.Error(err))
		return nil, nil
	}
	if visual := h.service.GuardVisual(ctx.Context, charID); visual != nil {
		h.showFollower(ctx, charID, visual)
	}
	return map[string]interface{}{"type": res.Type, "tid": res.Tid}, nil
}

func (h *Handler) SetResList(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := charIDFromCtx(ctx)
	if !ok {
		return emptySkin(), nil
	}
	tid, _ := intArg(args, 0)
	unlock, err := h.service.SetResList(ctx.Context, charID, tid)
	if err != nil {
		h.logger.Warn("setFairyResList failed", zap.Int64("char_id", charID), zap.Int("tid", tid), zap.Error(err))
		h.push(ctx, "onSystemMidMsg", skinRefusal(err))
		return h.GetResAndList(ctx, nil)
	}
	h.pushItems(ctx, unlock.Changed)
	h.pushSpent(ctx, charID, "gold", unlock.Gold, unlock.GoldLeft)
	return unlock.State, nil
}

func skinRefusal(err error) string {
	switch {
	case errors.Is(err, appfairy.ErrInsufficientGold):
		return "Tiền vàng không đủ."
	case errors.Is(err, appfairy.ErrItemNotFound):
		return "Không đủ vật phẩm"
	case errors.Is(err, appfairy.ErrSkinOwned):
		return "Bạn đã có ngoại hình này rồi."
	case errors.Is(err, appfairy.ErrSkinNotOnSale):
		return "Ngoại hình này không bán."
	default:
		return "Kích hoạt ngoại hình thất bại."
	}
}

func emptySkin() map[string]interface{} {
	return map[string]interface{}{"actFairy": 0, "actFairyList": ""}
}
