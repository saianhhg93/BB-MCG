// Gold and items in the maze: refreshes, extra charges, the discount shop, the lottery and the health charge.
//
// A trade is all or nothing: gold is taken first, and it comes back with the items if a later step fails.
package maze

import (
	"context"
	"errors"
	"fmt"

	appitem "mcgame-server/internal/application/item"
	appmaze "mcgame-server/internal/application/maze"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

var errPoor = errors.New("not enough gold")

func grantOf(itemID, count int) appitem.BagGrant {
	return appitem.BagGrant{TemplateID: itemID, ItemType: domainitem.ItemTypeConsumable, Count: count, IsBound: true}
}

func (h *Handler) moveGold(ctx context.Context, charID, amount int64) error {
	if amount == 0 {
		return nil
	}
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return errors.Join(errors.New("character not loaded"), err)
	}
	char = char.Clone()
	if amount > 0 {
		char.AddBasicCurrency(domainchar.BasicCurrencyGold, amount)
	} else if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, -amount); err != nil {
		return errPoor
	}
	return h.Chars.Update(ctx, char)
}

func (h *Handler) trade(v *visit, gold int64, goods *appitem.BagGrant, save func() error) bool {
	unlock := h.Items.LockCharacter(v.charID)
	ledger := h.Items.OpenLedger(v.charID)
	err := h.exchange(v, gold, goods, ledger, save)
	unlock()
	switch {
	case errors.Is(err, errPoor):
		note(v.Connection, fmt.Sprintf("Không đủ vàng, cần %d vàng.", gold))
		return false
	case errors.Is(err, pkgerrors.ErrInventoryFull):
		note(v.Connection, "Túi đồ đã đầy, hãy dọn bớt rồi thử lại.")
		return false
	case errors.Is(err, appmaze.ErrGone):
		return false
	case err != nil:
		h.failed(v, "trade not made", err)
		return false
	}
	if goods != nil {
		rtmputils.SendLedgerBagUpdates(v.Context, v.Connection, h.Items, v.charID, ledger.Drain())
	}
	if gold > 0 {
		if char, err := h.Chars.GetByID(v.Context, v.charID); err == nil && char != nil {
			_ = v.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
		}
	}
	return true
}

func (h *Handler) exchange(v *visit, gold int64, goods *appitem.BagGrant, ledger *appitem.Ledger, save func() error) error {
	if goods != nil {
		if err := ledger.Room(v.Context, *goods); err != nil {
			return err
		}
	}
	if err := h.moveGold(v.Context, v.charID, -gold); err != nil {
		return err
	}
	var err error
	if goods != nil {
		_, err = ledger.Give(v.Context, *goods)
	}
	if err == nil {
		err = save()
	}
	if err != nil {
		if undoErr := errors.Join(ledger.Undo(v.Context), h.moveGold(v.Context, v.charID, gold)); undoErr != nil {
			h.Logger.Error("maze trade not undone", zap.Int64("char_id", v.charID), zap.Int64("gold", gold), zap.Error(undoErr))
		}
	}
	return err
}

func (h *Handler) buyCharges(v *visit, skips, recovers int) interface{} {
	if !h.ready(v) || v.walk.End != "" {
		return h.wire(v)
	}
	h.trade(v, int64(skips*appmaze.ExtraSkipGold+recovers*appmaze.ExtraRecover), nil, func() error {
		w, err := h.Maze.AddCharges(v.Context, v.run.ID, skips, recovers)
		if err == nil {
			v.walk = w
		}
		return err
	})
	return h.wire(v)
}

func offersWire() map[string]interface{} {
	out := map[string]interface{}{}
	for i, offer := range appmaze.Offers {
		out[fmt.Sprintf("item%d", i+1)] = map[string]interface{}{
			"itemId": offer.ItemID, "sid": offer.SID, "goldBefore": offer.Before, "goldAfter": offer.After,
		}
	}
	return out
}

func (h *Handler) buyOffer(v *visit, index int) int {
	if index < 1 || index > len(appmaze.Offers) || !h.ready(v) || v.walk.Phase != appmaze.PhaseShop || v.walk.HasBought(index) {
		return 0
	}
	offer := appmaze.Offers[index-1]
	goods := grantOf(offer.ItemID, 1)
	if !h.trade(v, offer.After, &goods, func() error {
		w, err := h.Maze.Buy(v.Context, v.run.ID, index)
		if err == nil {
			v.walk = w
		}
		return err
	}) {
		return 0
	}
	note(v.Connection, fmt.Sprintf("Đã mua %s.", h.itemName(offer.ItemID)))
	if len(v.walk.Bought) == len(appmaze.Offers) {
		h.passShop(v)
	}
	return index
}

func (h *Handler) draw(v *visit) int {
	if !h.ready(v) || v.walk.Phase != appmaze.PhaseLottery {
		return 0
	}
	if !h.roomForAny(v) {
		return 0
	}
	prize, ok := v.walk.DrawSeat(h.Maze.Roll)
	if !ok {
		return 0
	}
	goods := grantOf(prize.ItemID, prize.Count)
	if !h.trade(v, 0, &goods, func() error {
		w, err := h.Maze.Finish(v.Context, v.run.ID, appmaze.PhaseLottery)
		if err == nil {
			v.walk = w
		}
		return err
	}) {
		return 0
	}
	note(v.Connection, fmt.Sprintf("Nhận %s x%d.", h.itemName(prize.ItemID), prize.Count))
	h.goOn(v)
	return prize.Seat
}

func (h *Handler) roomForAny(v *visit) bool {
	defer h.Items.LockCharacter(v.charID)()
	for _, prize := range v.walk.OpenPrizes() {
		err := h.Items.OpenLedger(v.charID).Room(v.Context, grantOf(prize.ItemID, prize.Count))
		if errors.Is(err, pkgerrors.ErrInventoryFull) {
			note(v.Connection, "Túi đồ đã đầy, hãy dọn bớt rồi thử lại.")
			return false
		}
		if err != nil {
			h.failed(v, "bag not read", err)
			return false
		}
	}
	return true
}

func (h *Handler) drop(v *visit, seat int) interface{} {
	out := map[string]interface{}{"index": 0, "dropNum": 0}
	if !h.ready(v) {
		return out
	}
	out["dropNum"] = len(v.walk.Dropped)
	if v.walk.Phase != appmaze.PhaseLottery || !v.walk.CanDrop(seat) {
		return out
	}
	if h.trade(v, v.walk.DropCost(), nil, func() error {
		w, err := h.Maze.Drop(v.Context, v.run.ID, seat)
		if err == nil {
			v.walk = w
		}
		return err
	}) {
		out["index"], out["dropNum"] = seat, len(v.walk.Dropped)
	}
	return out
}

func (h *Handler) recoverCall(v *visit, args []interface{}) interface{} {
	if len(args) == 0 {
		return false
	}
	req, _ := args[0].(map[string]interface{})
	if wanted, _ := req["recover"].(bool); !wanted {
		return false
	}
	return h.ready(v) && v.walk.End == "" && h.heal(v)
}

func (h *Handler) heal(v *visit) bool {
	hurt := false
	if err := h.Battles.ChangeVitals(v.Context, v.charID, func(_ int64, hp, maxHP int) int {
		hurt = hurt || hp < maxHP
		return hp
	}); err != nil {
		h.failed(v, "health not read", err)
		return false
	}
	if !hurt {
		note(v.Connection, "HP của nhân vật và pet đã đầy.")
		return false
	}
	w, err := h.Maze.AddCharges(v.Context, v.run.ID, 0, -1)
	if errors.Is(err, appmaze.ErrNoneLeft) {
		note(v.Connection, "Đã hết lượt Hồi phục, bạn có thể mua thêm.")
		return false
	}
	if err != nil {
		h.failed(v, "health charge not used", err)
		return false
	}
	v.walk = w
	if err := h.Battles.ChangeVitals(v.Context, v.charID, func(_ int64, hp, maxHP int) int { return max(hp, maxHP) }); err != nil {
		if back, undoErr := h.Maze.AddCharges(v.Context, v.run.ID, 0, 1); undoErr == nil {
			v.walk = back
		}
		h.failed(v, "health not restored", err)
		return false
	}
	note(v.Connection, fmt.Sprintf("Đã hồi phục đầy HP. Còn %d lượt.", w.Recovers))
	h.showWalk(v.Connection, w)
	return true
}
