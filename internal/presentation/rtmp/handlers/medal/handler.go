// Medal (Ấn Chương) RPC handler.
// getMedalInfo and arrangeMedalBag reply via the inline Responder result
// (getMedalInfo -> {medalExp,medalBag,petBuff,charBuff}; arrangeMedalBag -> the
// re-keyed medalBag object). moveMedal uses a null responder and pushes
// onMoveMedal. upMedal and breakMedal reply via the inline Responder _result
// (used by Flash, and "ban" for H5 breakMedal) and additionally push
// onUpMedal / onBreakMedal on WebSocket (H5) sessions with {medalExp, ba, del?}
// so the H5 panel refreshes immediately. The server-award updateMedalInBag push
// is out of scope (see internal/application/medal and the panel-writer research doc).
package medal

import (
	"context"
	"strconv"

	appmedal "mcgame-server/internal/application/medal"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type characterLoader interface {
	GetByID(ctx context.Context, characterID int64) (*domainchar.Character, error)
}

type Handler struct {
	service     *appmedal.Service
	itemService rtmputils.StatRefreshService
	chars       characterLoader
	petService  rtmputils.ActivePetReader
	logger      *zap.Logger
}

func NewHandler(service *appmedal.Service, logger *zap.Logger) *Handler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Handler{service: service, logger: logger}
}

func (h *Handler) SetItemService(svc rtmputils.StatRefreshService) {
	h.itemService = svc
}

func (h *Handler) SetCharacterService(loader characterLoader) {
	h.chars = loader
}

func (h *Handler) SetPetService(svc rtmputils.ActivePetReader) {
	h.petService = svc
}

func (h *Handler) pushPetPropRefresh(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.petService == nil {
		return
	}
	rtmputils.RefreshActivePetProp(ctx.Context, ctx.Connection, h.petService, charID)
}

func (h *Handler) pushStatRefresh(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.itemService == nil || h.chars == nil {
		return
	}
	char, err := h.chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	rtmputils.RefreshAndPushCharacterStats(ctx, h.itemService, char)
}

func (h *Handler) RegisterHandlers(d *rtmp.RPCDispatcher) {
	d.Register("getMedalInfo", h.GetInfo)
	d.Register("moveMedal", h.MoveMedal)
	d.Register("arrangeMedalBag", h.ArrangeBag)
	d.Register("upMedal", h.UpMedal)
	d.Register("breakMedal", h.BreakMedal)
}

func emptyInfo() map[string]interface{} {
	return map[string]interface{}{
		"medalExp": 0,
		"medalBag": map[string]interface{}{},
		"petBuff":  map[string]interface{}{"t": 0},
		"charBuff": map[string]interface{}{"t": 0},
	}
}

func charIDFromCtx(ctx *rtmp.RPCContext) (int64, bool) {
	if ctx == nil || ctx.CharacterID == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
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

func (h *Handler) push(ctx *rtmp.RPCContext, method string, payload interface{}) {
	if ctx == nil || ctx.Connection == nil {
		return
	}
	if err := ctx.Connection.SendCallback(method, payload); err != nil {
		h.logger.Warn("medal push failed", zap.String("method", method), zap.Error(err))
	}
}
