// Empty compatibility shell after FEAT_08C migrated all 392 onlinecompat RPCs to domain packages.
package onlinecompat

import (
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type Handler struct {
	logger *zap.Logger
}

func NewHandler(logger *zap.Logger) *Handler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Handler{logger: logger}
}

func (h *Handler) RegisterHandlers(_ *rtmp.RPCDispatcher) {
}
