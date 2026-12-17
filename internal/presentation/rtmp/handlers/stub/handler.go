// Open-sourced by BaoLT

// Stub handler core (now 0 remaining stub RPCs after FEAT_08C).
package stub

import (
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type Handler struct {
	logger *zap.Logger
}

func NewHandler(logger *zap.Logger) *Handler {
	return &Handler{logger: logger}
}

func (h *Handler) RegisterHandlers(_ *rtmp.RPCDispatcher) {
}
