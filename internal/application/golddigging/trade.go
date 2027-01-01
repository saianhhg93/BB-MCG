// Refreshing and buying. The client sends the price it showed, so a price changed meanwhile is never charged unseen. A shelf bought empty
// is filled again at no cost.
package golddigging

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/golddigging"
	domainitem "mcgame-server/internal/domain/item"
)

func (s *Service) RefreshAll(ctx context.Context, charID int64, seenPrice int) (*Result, error) {
	defer s.lock(charID)()
	view, err := s.load(ctx, charID)
	if err != nil {
		return nil, err
	}
	price, next := domain.RefreshAll, view.Shelf.Clone()
	if view.Free > 0 {
		price = 0
		next.FreeUsed++
	}
	if price != seenPrice {
		return nil, noteChanged
	}
	next.Slots = domain.Fill(view.Goods, s.Roll)
	return s.settle(ctx, charID, view, next, price, nil)
}

func (s *Service) RefreshOne(ctx context.Context, charID int64, seat int) (*Result, error) {
	defer s.lock(charID)()
	view, err := s.load(ctx, charID)
	if err != nil {
		return nil, err
	}
	if seat < 0 || seat >= domain.Seats {
		return nil, noteChanged
	}
	taken := make(map[int]bool, domain.Seats)
	for _, slot := range view.Shelf.Slots {
		taken[slot.ItemID] = true
	}
	id, ok := domain.Draw(view.Goods, taken, s.Roll)
	if !ok {
		return nil, noteFewer
	}
	next := view.Shelf.Clone()
	next.Slots[seat] = domain.Slot{ItemID: id}
	return s.settle(ctx, charID, view, next, domain.RefreshOne, nil)
}

func (s *Service) Buy(ctx context.Context, charID int64, seat, itemID, seenPrice int) (*Result, error) {
	defer s.lock(charID)()
	view, err := s.load(ctx, charID)
	if err != nil {
		return nil, err
	}
	if seat < 0 || seat >= domain.Seats {
		return nil, noteChanged
	}
	offer := view.Offers()[seat]
	if offer.ItemID != itemID || offer.Price != seenPrice {
		return nil, noteChanged
	}
	if view.Shelf.Slots[seat].Bought {
		return nil, noteBought
	}
	next := view.Shelf.Clone()
	next.Slots[seat].Bought = true
	return s.settle(ctx, charID, view, next, offer.Price, []domain.Good{offer})
}

func (s *Service) BuyAll(ctx context.Context, charID int64, seenPrice int) (*Result, error) {
	defer s.lock(charID)()
	view, err := s.load(ctx, charID)
	if err != nil {
		return nil, err
	}
	if !view.Shelf.Untouched() {
		return nil, noteBundle
	}
	price := view.BundlePrice()
	if price != seenPrice {
		return nil, noteChanged
	}
	next := view.Shelf.Clone()
	for i := range next.Slots {
		next.Slots[i].Bought = true
	}
	return s.settle(ctx, charID, view, next, price, view.Offers())
}

func (s *Service) settle(ctx context.Context, charID int64, view *View, next *domain.Shelf, price int, goods []domain.Good) (*Result, error) {
	ctx = context.WithoutCancel(ctx)
	if next.SoldOut() {
		next.Slots = domain.Fill(view.Goods, s.Roll)
	}
	char, err := s.chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, s.fail("read character", charID, err)
	}
	if char.Gold < int64(price) {
		return nil, noteGold
	}
	ledger, grants := s.open(charID), make([]appitem.BagGrant, 0, len(goods))
	for _, good := range goods {
		grants = append(grants, appitem.BagGrant{TemplateID: good.ItemID, ItemType: domainitem.ItemTypeConsumable, Count: good.Amount, IsBound: true})
	}
	if len(grants) > 0 {
		if err := ledger.Room(ctx, grants...); err != nil {
			return nil, noteBagFull
		}
	}
	for _, grant := range grants {
		if _, err := ledger.Give(ctx, grant); err != nil {
			s.undo(ctx, charID, ledger)
			return &Result{Ledger: ledger}, s.fail("give item", charID, err)
		}
	}
	if err := s.pay(ctx, char, price); err != nil {
		s.undo(ctx, charID, ledger)
		return &Result{Ledger: ledger}, err
	}
	if err := s.store.SaveShelf(ctx, charID, next); err != nil {
		if refund := s.pay(ctx, char, -price); refund != nil {
			_ = s.fail("refund gold", charID, refund)
		}
		s.undo(ctx, charID, ledger)
		return &Result{Ledger: ledger}, s.fail("save shelf", charID, err)
	}
	view.Shelf, view.Free = next, max(domain.FreeRefreshes-next.FreeUsed, 0)
	return &Result{View: view, Gold: char.Gold, Paid: price, Ledger: ledger, Bought: goods}, nil
}

func (s *Service) pay(ctx context.Context, char *domainchar.Character, price int) error {
	if price == 0 {
		return nil
	}
	before := char.Gold
	char.Gold -= int64(price)
	if err := s.chars.Update(ctx, char); err != nil {
		char.Gold = before
		return s.fail("save gold", char.ID, err)
	}
	return nil
}

func (s *Service) undo(ctx context.Context, charID int64, ledger Ledger) {
	if err := ledger.Undo(ctx); err != nil {
		_ = s.fail("take goods back", charID, err)
	}
}
