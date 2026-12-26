// Open-sourced by BaoLT

// Rune panel RPC handler.
// Inbound: getRuneBagData, exchangeRune, runeMove, arrangeRuneBag.
// Outbound: updateRuneChipBag (push after chip-bag mutations),
// onRuneBagUpdate (push of the full runeInfo after a bag move/arrange).
package rune

import (
	"context"

	apprune "mcgame-server/internal/application/rune"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type characterReader interface {
	GetByID(ctx context.Context, characterID int64) (*domainchar.Character, error)
}

type Handler struct {
	logger      *zap.Logger
	service     *apprune.Service
	charService characterReader
	itemService rtmputils.StatRefreshService
	petService  rtmputils.ActivePetReader
}

func NewHandler(service *apprune.Service, logger *zap.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) SetCharacterService(svc characterReader) {
	h.charService = svc
}

func (h *Handler) SetItemService(svc rtmputils.StatRefreshService) {
	h.itemService = svc
}

func (h *Handler) SetPetService(svc rtmputils.ActivePetReader) {
	h.petService = svc
}

func (h *Handler) pushStatRefresh(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	rtmputils.SendActivePetStats(ctx.Context, ctx.Connection, h.petService, charID)
	if h.charService == nil || h.itemService == nil {
		return
	}
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
	rtmputils.SendInitViewProp(ctx, h.itemService, char)
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getRuneBagData", h.GetRuneBagData)
	dispatcher.Register("exchangeRune", h.ExchangeRune)
	dispatcher.Register("runeMove", h.RuneMove)
	dispatcher.Register("arrangeRuneBag", h.ArrangeRuneBag)
	dispatcher.Register("runeSet", h.RuneSet)
	dispatcher.Register("runeRemove", h.RuneRemove)
	dispatcher.Register("runeUpLvl", h.RuneUpLvl)
	dispatcher.Register("runeResolve", h.RuneResolve)
}
