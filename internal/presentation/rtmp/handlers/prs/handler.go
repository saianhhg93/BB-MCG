// Open-sourced by BaoLT

// PRS — "Chân Hồn Thần Thú" (Pet Real Soul) RPC handler.
// initPRSPanel returns the Responder result (full prsInfo); mutators push updatePRSPanel,
// onAddMoney/onMinusMoney/onUPP currency updates, updatePRSChipBag/updatePRSExcBag,
// onReplacePRSShow, onGetPRSChip, and onSystemMidMsg on validation errors.
package prs

import (
	"context"
	"strconv"
	"strings"

	appprs "mcgame-server/internal/application/prs"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type PetRefresher interface {
	GetActivePet(ctx context.Context, charID int64) (*domainpet.Pet, error)
}

type Handler struct {
	service    *appprs.Service
	petService PetRefresher
	scene      SceneBroadcaster
	logger     *zap.Logger
}

type SceneBroadcaster interface {
	BroadcastToScene(channelID int, sceneID int, excludeConnID uint32, method string, args ...interface{})
}

func (h *Handler) SetSceneBroadcaster(scene SceneBroadcaster) {
	h.scene = scene
}

func (h *Handler) announceForm(ctx *rtmp.RPCContext, charID int64, prsUseID int) {
	payload := map[string]interface{}{"cid": charID, "prsUseId": prsUseID}
	h.push(ctx, "onReplacePRSShow", payload)
	if h.scene == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	if roomID, _ := ctx.Connection.GetSceneInfo(); roomID > 0 {
		h.scene.BroadcastToScene(ctx.Connection.GetChannelID(), roomID, ctx.ConnID, "onReplacePRSShow", payload)
	}
}

func NewHandler(service *appprs.Service, logger *zap.Logger) *Handler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Handler{service: service, logger: logger}
}

func (h *Handler) SetPetService(petService PetRefresher) {
	h.petService = petService
}

func (h *Handler) refreshActivePetProp(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || h.petService == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	p, err := h.petService.GetActivePet(ctx.Context, charID)
	if err != nil || p == nil {
		return
	}
	dto := p.ToDTO()
	if data, ok := dto["data"].(map[string]interface{}); ok {
		dto = data
	}
	if prop, ok := dto["property"]; ok {
		h.push(ctx, "onRefreshPetProp", map[string]interface{}{
			"id": p.ID,
			"s":  prop,
		})
	}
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
