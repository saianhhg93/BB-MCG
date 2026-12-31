// changeLock(item id) turns the item guard on or off. The reply {i, n, sid, isLock} is the one the Lezi client reads.
package item

import (
	"strconv"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

func (h *Handler) ChangeLock(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	itemID, ok := parseFlexibleInt64(args[0])
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}
	gear, err := h.itemService.ToggleGuard(ctx.Context, charID, itemID)
	if err != nil {
		h.notify(ctx, appitem.RefusalText(err, "Không thể bảo vệ món này!"))
		return nil, nil
	}
	h.dropPendingChanges(charID)
	state := 0
	if gear.Guarded() {
		state = 1
	}
	return map[string]interface{}{
		"i":      float64(gear.ID),
		"n":      h.itemDTO(gear),
		"sid":    float64(gear.CalculateSID()),
		"isLock": state,
	}, nil
}
