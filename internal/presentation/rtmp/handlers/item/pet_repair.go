// repairPetEqu(petId, itemId, mode) and repairPetEquAll(petId, mode): Flash repairs worn pet gear with these
// fire-and-forget calls and reads the new silver balance from onUPP.
package item

import (
	"context"
	"errors"
	"strconv"

	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) RepairPetEqu(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	itemRef := petRepairID(args[1])
	if itemRef <= 0 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	return h.repairPetGear(ctx, args[0], itemRef)
}

func (h *Handler) RepairPetEquAll(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	return h.repairPetGear(ctx, args[0], 0)
}

func petRepairID(arg interface{}) int64 {
	switch v := arg.(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case int:
		return int64(v)
	case string:
		id, _ := strconv.ParseInt(v, 10, 64)
		return id
	}
	return 0
}

func (h *Handler) repairPetGear(ctx *rtmp.RPCContext, petArg interface{}, itemRef int64) (interface{}, error) {
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}
	reqCtx := ctx.Context
	if reqCtx == nil {
		reqCtx = context.Background()
	}
	if h.petService == nil {
		return nil, pkgerrors.ErrSystemError
	}
	p, err := h.petService.GetPetDetail(reqCtx, characterID, petRepairID(petArg))
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}
	result, err := h.itemService.RepairPetEquipment(reqCtx, characterID, p, itemRef)
	if err != nil {
		if errors.Is(err, pkgerrors.ErrInsufficientFunds) {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không đủ bạc để sửa trang bị pet!")
			return false, nil
		}
		return rtmp.ErrorToResponse(err), nil
	}
	if err := ctx.Connection.SendCallback("onUPP", map[string]interface{}{"money": result.NewMoney}); err != nil {
		h.logger.Warn("Failed to send pet repair money update", zap.Uint32("conn_id", ctx.ConnID), zap.Error(err))
	}
	return map[string]interface{}{"success": true, "cost": result.Cost, "money": result.NewMoney}, nil
}
