// Open-sourced by BaoLT

// Title handler core: dependency wiring and registration.
package title

import (
	apptitle "mcgame-server/internal/application/title"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type Handler struct {
	titleService *apptitle.Service
	sceneManager *rtmp.SceneManager
	charRepo     domainchar.Repository
	featureRepo  domainfeature.Repository
	itemService  rtmputils.StatRefreshService
	logger       *zap.Logger
}

func (h *Handler) SetItemService(svc rtmputils.StatRefreshService) {
	h.itemService = svc
}

func (h *Handler) pushStatRefresh(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.itemService == nil || h.charRepo == nil {
		return
	}
	char, err := h.charRepo.FindByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
	rtmputils.SendInitViewProp(ctx, h.itemService, char)
}

func NewHandler(titleService *apptitle.Service, sceneManager *rtmp.SceneManager, logger *zap.Logger) *Handler {
	return &Handler{
		titleService: titleService,
		sceneManager: sceneManager,
		logger:       logger,
	}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("gtl", h.GetTitleList)
	dispatcher.Register("setTitle", h.SetTitle)
	dispatcher.Register("setActTitle", h.SetActTitle)
	dispatcher.Register("setCustomTitle", h.SetCustomTitle)
}
