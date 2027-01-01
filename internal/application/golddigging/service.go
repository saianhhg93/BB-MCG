// Đào Kim Ma Lực: four discounted goods per player, three free refreshes a day, then gold. Every purchase runs under the item lock of the
// character; goods, gold and shelf are given back together when a later step fails.
package golddigging

import (
	"context"
	"math/rand"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/golddigging"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	noteClosed  = appitem.Refusal("Đào Kim Ma Lực hiện chưa mở.")
	noteFailed  = appitem.Refusal("Không thể xử lý yêu cầu, vui lòng thử lại.")
	noteGold    = appitem.Refusal("Không đủ vàng!")
	noteBagFull = appitem.Refusal("Túi đồ đã đầy, hãy dọn bớt rồi thử lại.")
	noteChanged = appitem.Refusal("Món hàng hoặc giá vừa thay đổi, hãy xem lại.")
	noteBought  = appitem.Refusal("Món này đã được mua, hãy đổi món khác.")
	noteBundle  = appitem.Refusal("Chỉ mua trọn bộ khi chưa mua lẻ món nào.")
	noteFewer   = appitem.Refusal("Không còn món nào khác để đổi.")
)

type Store interface {
	Goods(ctx context.Context) ([]domain.Good, error)
	Shelf(ctx context.Context, charID int64) (*domain.Shelf, error)
	SaveShelf(ctx context.Context, charID int64, shelf *domain.Shelf) error
}

type Characters interface {
	GetByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type Ledger interface {
	Room(ctx context.Context, grants ...appitem.BagGrant) error
	Give(ctx context.Context, grant appitem.BagGrant) (*domainitem.Item, error)
	Undo(ctx context.Context) error
}

type Bags interface {
	LockCharacter(charID int64) func()
	OpenLedger(charID int64) *appitem.Ledger
}

type Service struct {
	store  Store
	chars  Characters
	lock   func(charID int64) func()
	open   func(charID int64) Ledger
	Now    func() time.Time
	Roll   func() float64
	logger *zap.Logger
}

type View struct {
	Until time.Time
	Free  int
	Goods []domain.Good
	Shelf *domain.Shelf
}

type Result struct {
	View   *View
	Gold   int64
	Paid   int
	Ledger Ledger
	Bought []domain.Good
}

func NewService(store Store, chars Characters, bags Bags, logger *zap.Logger) *Service {
	return &Service{
		store: store, chars: chars, lock: bags.LockCharacter,
		open: func(charID int64) Ledger { return bags.OpenLedger(charID) },
		Now:  gametime.Now, Roll: rand.Float64, logger: logger,
	}
}

func (s *Service) IsOpen() bool {
	_, open := domain.OpenUntil(s.Now())
	return open
}

func (s *Service) Look(ctx context.Context, charID int64) (*View, error) {
	defer s.lock(charID)()
	return s.load(ctx, charID)
}

func (s *Service) load(ctx context.Context, charID int64) (*View, error) {
	now := s.Now()
	until, open := domain.OpenUntil(now)
	if !open {
		return nil, noteClosed
	}
	goods, err := s.store.Goods(ctx)
	if err != nil {
		return nil, s.fail("read goods", charID, err)
	}
	if len(goods) < domain.Seats {
		return nil, noteClosed
	}
	shelf, err := s.store.Shelf(ctx, charID)
	if err != nil {
		return nil, s.fail("read shelf", charID, err)
	}
	if shelf == nil {
		shelf = &domain.Shelf{}
	}
	shelf.Roll(gametime.DayKey(now))
	view := &View{Until: until, Goods: goods, Shelf: shelf}
	if !shelf.Holds(view.byID()) {
		shelf.Slots = domain.Fill(goods, s.Roll)
		if err := s.store.SaveShelf(ctx, charID, shelf); err != nil {
			return nil, s.fail("save shelf", charID, err)
		}
	}
	view.Free = max(domain.FreeRefreshes-shelf.FreeUsed, 0)
	return view, nil
}

func (v *View) byID() map[int]domain.Good {
	byID := make(map[int]domain.Good, len(v.Goods))
	for _, good := range v.Goods {
		byID[good.ItemID] = good
	}
	return byID
}

func (v *View) Offers() []domain.Good {
	byID, offers := v.byID(), make([]domain.Good, 0, domain.Seats)
	for _, slot := range v.Shelf.Slots {
		offers = append(offers, byID[slot.ItemID])
	}
	return offers
}

func (v *View) BundlePrice() int {
	total := 0
	for _, offer := range v.Offers() {
		total += offer.Price
	}
	return domain.BundlePrice(total)
}

func (s *Service) fail(step string, charID int64, err error) error {
	s.logger.Error("gold digging: "+step, zap.Int64("char_id", charID), zap.Error(err))
	return noteFailed
}
