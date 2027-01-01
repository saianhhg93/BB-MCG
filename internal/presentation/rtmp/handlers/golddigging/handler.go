// Đào Kim Ma Lực requests, named as in the Lezi client. The panel belongs to our own client extension: every request answers through the
// responder with the whole shelf, and note holds the line to show, a refusal included.
package golddigging

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	app "mcgame-server/internal/application/golddigging"
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"
)

type ItemRows interface {
	BuildClientItemDTO(it *domainitem.Item) map[string]interface{}
}

type Handler struct {
	shelf *app.Service
	items ItemRows
}

func NewHandler(shelf *app.Service, items ItemRows) *Handler {
	return &Handler{shelf: shelf, items: items}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("initTreasureTaojin", h.Look)
	dispatcher.Register("initTreasureTaojinWithList", h.List)
	dispatcher.Register("freshCharTreasureTaojin", h.RefreshAll)
	dispatcher.Register("freshCharTreasureTaojinSingle", h.RefreshOne)
	dispatcher.Register("buyTreasureTaojinItem", h.Buy)
	dispatcher.Register("buyTreasureTaojinItemWithDiscount", h.BuyAll)
}

func (h *Handler) Look(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := characterID(ctx)
	if err != nil {
		return nil, err
	}
	if !h.shelf.IsOpen() {
		return map[string]interface{}{"open": false}, nil
	}
	view, err := h.shelf.Look(requestContext(ctx), charID)
	return answer(view, "", err), nil
}

func (h *Handler) List(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := characterID(ctx)
	if err != nil {
		return nil, err
	}
	view, err := h.shelf.Look(requestContext(ctx), charID)
	if err != nil {
		return answer(nil, "", err), nil
	}
	total := 0.0
	for _, good := range view.Goods {
		total += good.Weight
	}
	rows := make([]interface{}, 0, len(view.Goods))
	for _, good := range view.Goods {
		rows = append(rows, map[string]interface{}{
			"id": good.ItemID, "name": good.Name, "num": good.Amount, "price": good.Price,
			"rate": fmt.Sprintf("%.2f%%", good.Weight*100/total),
		})
	}
	return map[string]interface{}{"open": true, "list": rows}, nil
}

func (h *Handler) RefreshAll(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.trade(ctx, args, 1, func(c context.Context, charID int64, n []int) (*app.Result, error) {
		return h.shelf.RefreshAll(c, charID, n[0])
	})
}

func (h *Handler) RefreshOne(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.trade(ctx, args, 1, func(c context.Context, charID int64, n []int) (*app.Result, error) {
		return h.shelf.RefreshOne(c, charID, n[0])
	})
}

func (h *Handler) Buy(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.trade(ctx, args, 3, func(c context.Context, charID int64, n []int) (*app.Result, error) {
		return h.shelf.Buy(c, charID, n[0], n[1], n[2])
	})
}

func (h *Handler) BuyAll(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.trade(ctx, args, 1, func(c context.Context, charID int64, n []int) (*app.Result, error) {
		return h.shelf.BuyAll(c, charID, n[0])
	})
}

func (h *Handler) trade(ctx *rtmp.RPCContext, args []interface{}, size int, run func(context.Context, int64, []int) (*app.Result, error)) (interface{}, error) {
	charID, err := characterID(ctx)
	if err != nil {
		return nil, err
	}
	numbers, err := wholeNumbers(args, size)
	if err != nil {
		return nil, err
	}
	res, err := run(requestContext(ctx), charID, numbers)
	if res != nil {
		if ledger, ok := res.Ledger.(*appitem.Ledger); ok {
			rtmputils.SendLedger(ctx.Connection, ledger, h.items.BuildClientItemDTO)
		}
	}
	if err != nil {
		view, lookErr := h.shelf.Look(requestContext(ctx), charID)
		if lookErr != nil {
			view = nil
		}
		return answer(view, "", err), nil
	}
	if res.Paid > 0 && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": res.Gold})
	}
	return answer(res.View, tradeNote(res), nil), nil
}

func tradeNote(res *app.Result) string {
	switch {
	case len(res.Bought) == 0:
		return "Đã đổi món mới."
	case len(res.Bought) == 1:
		return fmt.Sprintf("Đã mua %s x%d, tốn %d vàng.", res.Bought[0].Name, res.Bought[0].Amount, res.Paid)
	}
	return fmt.Sprintf("Đã mua trọn bộ %d món, tốn %d vàng.", len(res.Bought), res.Paid)
}

func answer(view *app.View, note string, err error) map[string]interface{} {
	out := map[string]interface{}{"open": view != nil, "note": note}
	if err != nil {
		out["note"] = appitem.RefusalText(err, "Không thể xử lý yêu cầu, vui lòng thử lại.")
	}
	if view == nil {
		return out
	}
	rows := make([]interface{}, 0, len(view.Shelf.Slots))
	for i, offer := range view.Offers() {
		rows = append(rows, map[string]interface{}{
			"id": offer.ItemID, "name": offer.Name, "num": offer.Amount, "price": offer.Price, "bought": view.Shelf.Slots[i].Bought,
		})
	}
	out["rows"], out["free"], out["until"] = rows, view.Free, view.Until.Format("15:04 02/01/2006")
	out["bundle"], out["canBundle"] = view.BundlePrice(), view.Shelf.Untouched()
	return out
}

func characterID(ctx *rtmp.RPCContext) (int64, error) {
	id, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, pkgerrors.ErrUnauthorized
	}
	return id, nil
}

func requestContext(ctx *rtmp.RPCContext) context.Context {
	if ctx.Context != nil {
		return ctx.Context
	}
	return context.Background()
}

func wholeNumbers(args []interface{}, size int) ([]int, error) {
	if len(args) < size {
		return nil, pkgerrors.ErrInvalidArgs
	}
	numbers := make([]int, size)
	for i := range numbers {
		switch v := args[i].(type) {
		case float64:
			numbers[i] = int(v)
		case int:
			numbers[i] = v
		default:
			return nil, errors.Join(pkgerrors.ErrInvalidArgs, fmt.Errorf("argument %d", i))
		}
	}
	return numbers, nil
}
