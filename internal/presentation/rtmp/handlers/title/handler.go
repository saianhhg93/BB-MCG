// Open-sourced by BaoLT

// Title handler core: dependency wiring and registration.
package title

import (
	apptitle "mcgame-server/internal/application/title"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type Handler struct {
	titleService *apptitle.Service
	sceneManager *rtmp.SceneManager
	charRepo     domainchar.Repository
	featureRepo  domainfeature.Repository
	logger       *zap.Logger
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
