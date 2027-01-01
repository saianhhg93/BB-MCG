// Rules of Đào Kim Ma Lực: four different goods, published odds, free turns per day, no double purchase, nothing lost on a failure.
package golddigging

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/golddigging"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type world struct {
	goods   []domain.Good
	shelf   *domain.Shelf
	char    domainchar.Character
	now     time.Time
	bag     []int
	full    bool
	saveErr error
	payErr  error
}

func (w *world) Goods(context.Context) ([]domain.Good, error) { return w.goods, nil }

func (w *world) Shelf(context.Context, int64) (*domain.Shelf, error) {
	if w.shelf == nil {
		return nil, nil
	}
	return w.shelf.Clone(), nil
}

func (w *world) SaveShelf(_ context.Context, _ int64, shelf *domain.Shelf) error {
	if w.saveErr == nil {
		w.shelf = shelf.Clone()
	}
	return w.saveErr
}

func (w *world) GetByID(context.Context, int64) (*domainchar.Character, error) {
	char := w.char
	return &char, nil
}

func (w *world) Update(_ context.Context, char *domainchar.Character) error {
	if w.payErr == nil {
		w.char = *char
	}
	return w.payErr
}

type bagLedger struct {
	w     *world
	given int
}

func (l *bagLedger) Room(context.Context, ...appitem.BagGrant) error {
	if l.w.full {
		return errors.New("full")
	}
	return nil
}

func (l *bagLedger) Give(_ context.Context, grant appitem.BagGrant) (*domainitem.Item, error) {
	if !grant.IsBound {
		return nil, errors.New("goods must be bound")
	}
	l.w.bag = append(l.w.bag, grant.TemplateID)
	l.given++
	return nil, nil
}

func (l *bagLedger) Undo(context.Context) error {
	l.w.bag = l.w.bag[:len(l.w.bag)-l.given]
	return nil
}

func newWorld(t *testing.T) (*world, *Service) {
	t.Helper()
	w := &world{now: time.Date(2027, 1, 5, 12, 0, 0, 0, gametime.ICT)}
	w.char.ID, w.char.Gold = 7, 1000
	for i := 1; i <= 6; i++ {
		w.goods = append(w.goods, domain.Good{ItemID: i, Name: "x", Amount: 1, Price: i * 10, Weight: float64(i)})
	}
	domain.Apply([]byte(`{"enabled":true,"start":"2027-01-04T14:00","end":"2027-01-11T00:00"}`))
	t.Cleanup(func() { domain.Apply(nil) })
	return w, &Service{
		store: w, chars: w, lock: func(int64) func() { return func() {} }, open: func(int64) Ledger { return &bagLedger{w: w} },
		Now: func() time.Time { return w.now }, Roll: rand.Float64, logger: zap.NewNop(),
	}
}

func TestShelfAlwaysHasFourDifferentGoodsAtTheGivenOdds(t *testing.T) {
	w, _ := newWorld(t)
	const runs = 60000
	first := map[int]int{}
	for i := 0; i < runs; i++ {
		seen := map[int]bool{}
		slots := domain.Fill(w.goods, rand.Float64)
		for _, slot := range slots {
			seen[slot.ItemID] = true
		}
		if len(seen) != domain.Seats {
			t.Fatalf("repeated goods: %v", slots)
		}
		first[slots[0].ItemID]++
	}
	for _, good := range w.goods {
		want, got := good.Weight/21, float64(first[good.ItemID])/runs
		if math.Abs(want-got) > 0.01 {
			t.Errorf("good %d: %.3f, want %.3f", good.ItemID, got, want)
		}
	}
}

func TestThreeFreeRefreshesThenGoldAndANewDay(t *testing.T) {
	w, s := newWorld(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if _, err := s.RefreshAll(ctx, 7, 0); err != nil {
			t.Fatal(err)
		}
	}
	if w.char.Gold != 1000 {
		t.Fatalf("free refresh cost gold: %d", w.char.Gold)
	}
	if _, err := s.RefreshAll(ctx, 7, 0); err != noteChanged {
		t.Fatalf("a price nobody confirmed was accepted: %v", err)
	}
	if res, err := s.RefreshAll(ctx, 7, 20); err != nil || w.char.Gold != 980 || res.View.Free != 0 {
		t.Fatalf("gold %d, %v", w.char.Gold, err)
	}
	before := w.shelf.Clone()
	if _, err := s.RefreshOne(ctx, 7, 2); err != nil || w.char.Gold != 974 {
		t.Fatalf("gold %d, %v", w.char.Gold, err)
	}
	for i, slot := range w.shelf.Slots {
		if (slot != before.Slots[i]) != (i == 2) {
			t.Fatalf("one refresh changed %v to %v", before.Slots, w.shelf.Slots)
		}
	}
	w.now = w.now.Add(13 * time.Hour)
	if view, err := s.Look(ctx, 7); err != nil || view.Free != 3 {
		t.Fatalf("new day: %+v %v", view, err)
	}
}

func TestBuying(t *testing.T) {
	w, s := newWorld(t)
	ctx := context.Background()
	view, err := s.Look(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	offer := view.Offers()[1]
	if _, err := s.Buy(ctx, 7, 1, offer.ItemID, offer.Price-1); err != noteChanged {
		t.Fatalf("wrong price: %v", err)
	}
	if _, err := s.Buy(ctx, 7, 1, offer.ItemID, offer.Price); err != nil || len(w.bag) != 1 || w.char.Gold != int64(1000-offer.Price) {
		t.Fatalf("bag %v gold %d %v", w.bag, w.char.Gold, err)
	}
	if _, err := s.Buy(ctx, 7, 1, offer.ItemID, offer.Price); err != noteBought {
		t.Fatalf("bought twice: %v", err)
	}
	if _, err := s.BuyAll(ctx, 7, view.BundlePrice()); err != noteBundle {
		t.Fatalf("bundle after a single purchase: %v", err)
	}
	if _, err := s.RefreshAll(ctx, 7, 0); err != nil {
		t.Fatal(err)
	}
	view, _ = s.Look(ctx, 7)
	w.char.Gold, w.bag = 1000, nil
	price, sum := view.BundlePrice(), 0
	for _, good := range view.Offers() {
		sum += good.Price
	}
	if price != int(math.Ceil(float64(sum)*0.9)) {
		t.Fatalf("bundle %d of %d", price, sum)
	}
	if res, err := s.BuyAll(ctx, 7, price); err != nil || len(w.bag) != 4 || w.char.Gold != int64(1000-price) || !res.View.Shelf.Untouched() {
		t.Fatalf("bag %v gold %d %v", w.bag, w.char.Gold, err)
	}
}

func TestNothingIsLostWhenAPurchaseFails(t *testing.T) {
	w, s := newWorld(t)
	ctx := context.Background()
	view, _ := s.Look(ctx, 7)
	offer, before := view.Offers()[0], w.shelf.Clone()
	check := func(name string, want error) {
		t.Helper()
		if _, err := s.Buy(ctx, 7, 0, offer.ItemID, offer.Price); err != want {
			t.Fatalf("%s: %v", name, err)
		}
		if len(w.bag) != 0 || w.shelf.Slots[0] != before.Slots[0] {
			t.Fatalf("%s: bag %v shelf %v", name, w.bag, w.shelf)
		}
	}
	w.full = true
	check("full bag", noteBagFull)
	w.full, w.payErr = false, errors.New("db")
	check("gold not saved", noteFailed)
	w.payErr, w.saveErr = nil, errors.New("db")
	check("shelf not saved", noteFailed)
	if w.char.Gold != 1000 {
		t.Fatalf("gold %d", w.char.Gold)
	}
	w.saveErr, w.char.Gold = nil, int64(offer.Price-1)
	check("poor", noteGold)
}

func TestClosedOutsideItsDatesOrWithTooFewGoods(t *testing.T) {
	w, s := newWorld(t)
	ctx := context.Background()
	w.now = time.Date(2027, 1, 11, 0, 0, 0, 0, gametime.ICT)
	if _, err := s.Look(ctx, 7); err != noteClosed || s.IsOpen() {
		t.Fatalf("after the end: %v", err)
	}
	w.now = w.now.Add(-time.Minute)
	w.goods = w.goods[:3]
	if _, err := s.Look(ctx, 7); err != noteClosed {
		t.Fatalf("three goods: %v", err)
	}
	for _, raw := range []string{"", "{}", `{"enabled":false,"start":"2027-01-04T14:00","end":"2028-01-11T00:00"}`, `{"enabled":true,"start":"x","end":"y"}`} {
		domain.Apply([]byte(raw))
		if s.IsOpen() {
			t.Errorf("open with %q", raw)
		}
	}
}
