// Open-sourced by BaoLT

// Ranking handler registers RPC handlers for player ranking queries.
// rankGet returns a correctly-shaped top-10 list for a named category.
// getRankList is a no-op stub until a ranking persistence layer exists.
package ranking

import (
	"context"

	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type RankingStore interface {
	ListCharacterRankings(ctx context.Context, category string, limit int) ([]postgres.CharacterRankRow, error)
}

type Climb func(ctx context.Context) []map[string]interface{}

type Handler struct {
	climb  Climb
	store  RankingStore
	logger *zap.Logger
}

func NewHandler(logger *zap.Logger) *Handler {
	return &Handler{logger: logger}
}

func (h *Handler) SetRankingStore(store RankingStore) {
	h.store = store
}

func (h *Handler) SetClimb(climb Climb) { h.climb = climb }

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("rankGet", h.RankGet)
	dispatcher.Register("getRankList", h.GetRankList)
}
