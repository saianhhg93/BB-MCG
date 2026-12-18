// Open-sourced by BaoLT

// PRS — "Chân Hồn Thần Thú" (Pet Real Soul) RPC handler.
// initPRSPanel returns the Responder result (full prsInfo); mutators push updatePRSPanel,
// onAddMoney/onMinusMoney/onUPP currency updates, updatePRSChipBag/updatePRSExcBag,
// onReplacePRSShow, onGetPRSChip, and onSystemMidMsg on validation errors.
package prs

import (
	"strconv"
	"strings"

	appprs "mcgame-server/internal/application/prs"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type Handler struct {
	service *appprs.Service
	logger  *zap.Logger
}

func NewHandler(service *appprs.Service, logger *zap.Logger) *Handler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Handler{service: service, logger: logger}
}

func (h *Handler) RegisterHandlers(d *rtmp.RPCDispatcher) {
	d.Register("initPRSPanel", h.InitPanel)
	d.Register("addSoulTreeLvl", h.AddSoulTreeLvl)
	d.Register("replacePRSShow", h.ReplaceShow)
	d.Register("cancelPRSShow", h.CancelShow)
	d.Register("activePRSShow", h.ActiveShow)
	d.Register("activePRSShowSpe", h.ActiveShowSpe)
	d.Register("movePRSChip", h.MoveChip)
	d.Register("exchangePRSChip", h.ExchangeChip)
	d.Register("updateActivePRSShow", h.UpdateActiveShow)
	d.Register("freePRSCollect", h.FreeCollect)
	d.Register("goldPRSCollect", h.GoldCollect)
	d.Register("goldPRSCollectThree", h.GoldCollectThree)
	d.Register("swapPRSChip", h.SwapChip)
	d.Register("swapPRSChipTimes", h.SwapChipTimes)
}

func emptyPanel() map[string]interface{} {
	return map[string]interface{}{
		"tid":         "1",
		"actArr":      map[string]interface{}{},
		"actLimitObj": map[string]interface{}{},
		"useSid":      0,
		"chipBag":     map[string]interface{}{},
		"excBag":      map[string]interface{}{},
		"isShow":      0,
	}
}

func charIDFromCtx(ctx *rtmp.RPCContext) (int64, bool) {
	if ctx == nil {
		return 0, false
	}
	if ctx.CharacterID != "" {
		if id, err := strconv.ParseInt(ctx.CharacterID, 10, 64); err == nil && id > 0 {
			return id, true
		}
	}
	if ctx.Connection != nil {
		if id := ctx.Connection.GetCharacterID(); id > 0 {
			return id, true
		}
		if sess := ctx.Connection.GetSession(); sess != nil && sess.CharacterID != "" {
			if id, err := strconv.ParseInt(sess.CharacterID, 10, 64); err == nil && id > 0 {
				return id, true
			}
		}
	}
	return 0, false
}

func intArg(args []interface{}, idx int) (int, bool) {
	if idx < 0 || idx >= len(args) {
		return 0, false
	}
	switch v := args[idx].(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	case int64:
		return int(v), true
	case string:
		n, err := strconv.Atoi(v)
		if err != nil {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

func expiredShowIDs(args []interface{}) []int {
	if len(args) == 0 {
		return nil
	}
	m, ok := args[0].(map[string]interface{})
	if !ok {
		return nil
	}
	ids := make([]int, 0, len(m))
	for key, val := range m {
		if id, ok := intArg([]interface{}{val}, 0); ok && id > 0 {
			ids = append(ids, id)
			continue
		}
		if id, err := strconv.Atoi(key); err == nil && id > 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

func (h *Handler) pushError(ctx *rtmp.RPCContext, err error) {
	if err == nil {
		return
	}
	msg := strings.TrimSpace(strings.TrimPrefix(err.Error(), "prs:"))
	if msg == "" {
		return
	}
	h.push(ctx, "onSystemMidMsg", msg)
}

func (h *Handler) pushMinusCurrency(ctx *rtmp.RPCContext, charID int64, key string, spent, balance int64) {
	if ctx == nil || ctx.Connection == nil || spent <= 0 {
		return
	}
	if err := ctx.Connection.SendCallback("onMinusMoney", float64(charID), key, float64(spent), float64(balance)); err != nil {
		h.logger.Warn("prs onMinusMoney failed", zap.String("key", key), zap.Error(err))
	}
}

func (h *Handler) pushAddCurrency(ctx *rtmp.RPCContext, charID int64, key string, gained, balance int64) {
	if ctx == nil || ctx.Connection == nil || gained <= 0 {
		return
	}
	if err := ctx.Connection.SendCallback("onAddMoney", float64(charID), key, float64(gained), float64(balance)); err != nil {
		h.logger.Warn("prs onAddMoney failed", zap.String("key", key), zap.Error(err))
	}
}

func (h *Handler) pushUPP(ctx *rtmp.RPCContext, fields map[string]interface{}) {
	if len(fields) == 0 {
		return
	}
	h.push(ctx, "onUPP", fields)
}
