// Wing fusion RTMP handlers. Whatever the outcome, every deleted sub wing slot is cleared and the
// main wing instance is refreshed with callbacks that both the Flash and H5 clients implement.
package wing

import (
	"context"
	"errors"

	appwing "mcgame-server/internal/application/wing"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type fusionFunc func(ctx context.Context, charID, mainID int64, subIDs []int64) (*appwing.FusionOutcome, error)

type callbackSender interface {
	SendCallback(method string, args ...interface{}) error
}

func (h *Handler) WingJoin(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.runFusion(ctx, args, h.wingService.WingJoin)
}

func (h *Handler) WingSeniorJoin(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.runFusion(ctx, args, h.wingService.WingSeniorJoin)
}

func (h *Handler) runFusion(ctx *rtmp.RPCContext, args []interface{}, fuse fusionFunc) (interface{}, error) {
	failed := map[string]interface{}{"f": false}
	charID, err := currentCharID(ctx)
	if err != nil || len(args) < 2 {
		return failed, nil
	}
	mainID, ok := toInt64Arg(args[0])
	if !ok {
		return failed, nil
	}
	outcome, fuseErr := fuse(ctx.Context, charID, mainID, parseIDListArg(args[1]))
	if fuseErr != nil {
		h.log.Warn("Wing fusion rejected",
			zap.Int64("char_id", charID), zap.Int64("main_id", mainID), zap.Error(fuseErr))
	}
	if ctx.Connection != nil {
		if errors.Is(fuseErr, appwing.ErrWingFusionMain) || errors.Is(fuseErr, appwing.ErrWingFusionSubs) ||
			errors.Is(fuseErr, pkgerrors.ErrItemGuarded) {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", fuseErr.Error())
		}
		h.pushFusionSlots(ctx.Connection, outcome)
	}
	if outcome == nil {
		return failed, nil
	}
	if outcome.Response["f"] == true && outcome.Main.SlotType == domainitem.SlotTypeEquipped {
		h.pushWingStatRefresh(ctx, charID)
	}
	return outcome.Response, nil
}

func (h *Handler) pushFusionSlots(sender callbackSender, outcome *appwing.FusionOutcome) {
	if outcome == nil {
		return
	}
	for _, removed := range outcome.Removed {
		_ = sender.SendCallback("onDelCharactorSlot", float64(removed.ID), float64(removed.SID))
	}
	for _, restored := range outcome.Restored {
		_ = sender.SendCallback("onAddCharactorSlot", h.wingService.ClientDTO(restored))
	}
	if outcome.Main != nil && len(outcome.Removed) > 0 {
		_ = sender.SendCallback("onChangeEquiptInst", h.wingService.ClientDTO(outcome.Main))
	}
}
