// Messages for a refused rune action. The rune panel replaces its decoInfo with whatever the responder returns, so a
// refused socket answers with the stored state, never with null.
package rune

import (
	"errors"

	appdress "mcgame-server/internal/application/dress"
	apprune "mcgame-server/internal/application/rune"
	"mcgame-server/internal/infrastructure/rtmp"
)

func runeRefusal(err error) string {
	switch {
	case errors.Is(err, appdress.ErrRuneSlotLocked):
		return "Ô Phù Văn chưa mở, hãy nâng cấp Hồn Khí."
	case errors.Is(err, apprune.ErrBagFull):
		return "Túi Phù Văn đã đầy."
	case errors.Is(err, apprune.ErrRuneKindMismatch), errors.Is(err, apprune.ErrRuneInvalidHole):
		return "Phù Văn không hợp với ô này."
	case errors.Is(err, apprune.ErrRuneUpNotEnough):
		return "Điểm exp Phù Văn không đủ."
	case errors.Is(err, apprune.ErrRuneUpMaxed):
		return "Phù Văn đã đạt cấp tối đa."
	case errors.Is(err, apprune.ErrRuneUpEmpty):
		return "Hãy đặt Phù Văn vào ô nâng cấp."
	case errors.Is(err, apprune.ErrRuneNotInBag):
		return "Không tìm thấy Phù Văn trong túi."
	}
	return "Thao tác Phù Văn thất bại, hãy thử lại."
}

func (h *Handler) notify(ctx *rtmp.RPCContext, message string) {
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsgOrNote", message)
	}
}

func (h *Handler) refuseSocket(ctx *rtmp.RPCContext, charID int64, err error) interface{} {
	h.notify(ctx, runeRefusal(err))
	h.pushRuneBagAfterMutation(ctx, charID)
	wire, loadErr := h.service.DecoInfo(ctx.Context, charID)
	if loadErr != nil {
		return nil
	}
	return wire
}
