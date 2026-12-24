// What follows a soul call: the refusal notice (the soul calls have no responder, so a returned error never reaches
// the player) and, when a pet gained, lost or levelled a gem, its recalculated and saved stats.
package soul

import (
	"context"
	"strconv"

	appsoul "mcgame-server/internal/application/soul"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type petStatService interface {
	GetPetDetail(ctx context.Context, charID int64, petID int64) (*domainpet.Pet, error)
	Save(ctx context.Context, pet *domainpet.Pet) error
}

type petCallbacks struct {
	handler *Handler
	conn    *rtmp.Connection
}

func (c petCallbacks) SendCallback(method string, args ...interface{}) error {
	return c.handler.sendCallback(c.conn, method, args...)
}

func (h *Handler) SetPetService(service petStatService) {
	h.pets = service
}

func (h *Handler) fail(ctx *rtmp.RPCContext, err error) (interface{}, error) {
	if message, ok := appsoul.RefusalMessage(err); ok {
		_ = h.sendCallback(ctx.Connection, "onSystemMidMsgOrNote", message)
	}
	return rtmp.ErrorToResponse(err), nil
}

func (h *Handler) refreshPet(ctx *rtmp.RPCContext, charID, petID int64) {
	if h.pets == nil || petID <= 0 {
		return
	}
	pet, err := h.pets.GetPetDetail(ctx.Context, charID, petID)
	if err != nil || pet == nil {
		h.logger.Warn("soul: pet refresh failed", zap.Int64("pet_id", petID), zap.Error(err))
		return
	}
	if err := h.pets.Save(ctx.Context, pet); err != nil {
		h.logger.Warn("soul: pet save failed", zap.Int64("pet_id", petID), zap.Error(err))
	}
	rtmputils.SendPetStats(petCallbacks{handler: h, conn: ctx.Connection}, pet)
}

func parseFloatArg(value any) (float64, error) {
	if text, ok := value.(string); ok {
		return strconv.ParseFloat(text, 64)
	}
	if number, ok := value.(float64); ok {
		return number, nil
	}
	whole, err := parseInt64Arg(value)
	return float64(whole), err
}
