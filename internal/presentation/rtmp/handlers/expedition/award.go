// The three award windows: show what the week has earned so far, and pay it once the week is over.
package expedition

import (
	"errors"

	appexpedition "mcgame-server/internal/application/expedition"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/infrastructure/rtmp"
)

type rpc = func(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error)

func (h *Handler) show(method string, view func(appexpedition.Tally) dict) rpc {
	return func(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
		charID := caller(ctx)
		if charID <= 0 {
			return nil, nil
		}
		tally, err := h.War.Tally(ctx.Context, charID)
		if err != nil {
			note(ctx.Connection, noteFailed)
			return nil, nil
		}
		_ = ctx.Connection.SendCallback(method, dict{"data": view(tally)})
		return nil, nil
	}
}

func (h *Handler) claim(kind string, textNone, textFailed int) rpc {
	return func(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
		charID := caller(ctx)
		if charID <= 0 {
			return nil, nil
		}
		pay, err := h.War.ClaimAward(ctx.Context, charID, kind)
		var refusal appitem.Refusal
		switch {
		case errors.As(err, &refusal):
			note(ctx.Connection, string(refusal))
			return nil, nil
		case err != nil:
			return dict{"flag": false, "data": textFailed}, nil
		case pay == nil:
			return dict{"flag": false, "data": textNone}, nil
		}
		h.showPayout(ctx.Context, ctx.Connection, pay)
		return dict{"flag": true}, nil
	}
}
