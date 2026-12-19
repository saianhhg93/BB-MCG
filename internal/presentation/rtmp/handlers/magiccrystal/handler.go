// Open-sourced by BaoLT

package magiccrystal

import (
	"context"

	appmagiccrystal "mcgame-server/internal/application/magiccrystal"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type characterLoader interface {
	GetByID(ctx context.Context, characterID int64) (*domainchar.Character, error)
}

type Handler struct {
	logger      *zap.Logger
	service     *appmagiccrystal.Service
	itemService rtmputils.StatRefreshService
	chars       characterLoader
}

func NewHandler(logger *zap.Logger) *Handler {
	return &Handler{logger: logger}
}

func (h *Handler) SetService(service *appmagiccrystal.Service) {
	h.service = service
}

func (h *Handler) SetItemService(svc rtmputils.StatRefreshService) {
	h.itemService = svc
}

func (h *Handler) SetCharacterService(loader characterLoader) {
	h.chars = loader
}

func (h *Handler) pushStatRefresh(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.itemService == nil || h.chars == nil {
		return
	}
	char, err := h.chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
	rtmputils.SendInitViewProp(ctx, h.itemService, char)
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("initMagicCrystalData", h.InitMagicCrystalData)
	dispatcher.Register("MagicCrystalActive", h.MagicCrystalActive)
	dispatcher.Register("MagicCrystalUp", h.MagicCrystalUp)
	dispatcher.Register("MagicCrystalAddPower", h.MagicCrystalAddPower)
	dispatcher.Register("MagicCrystalRecovery", h.MagicCrystalRecovery)
}
