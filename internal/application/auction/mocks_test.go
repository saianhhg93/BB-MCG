// In-memory thread-safe mock repositories for auction application service tests.
package auction

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type memAuctionRepo struct {
	mu       sync.Mutex
	nextID   int64
	auctions map[int64]*domainauction.Auction
	names    map[int64]string
	mailRepo *memAuctionMailRepo
}

func newMemAuctionRepo(names map[int64]string) *memAuctionRepo {
	return &memAuctionRepo{nextID: 1, auctions: make(map[int64]*domainauction.Auction), names: names}
}

func (r *memAuctionRepo) ListActive(_ context.Context, _ int) ([]*domainauction.Auction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	var out []*domainauction.Auction
	for _, a := range r.auctions {
		if a.Status == domainauction.StatusActive && a.ExpiresAt.After(now) {
			cp := *a
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *memAuctionRepo) ListActiveBySeller(_ context.Context, sellerID int64) ([]*domainauction.Auction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainauction.Auction
	for _, a := range r.auctions {
		if a.Status == domainauction.StatusActive && a.SellerID == sellerID {
			cp := *a
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *memAuctionRepo) GetActiveByID(_ context.Context, auctionID int64) (*domainauction.Auction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.auctions[auctionID]
	if !ok || a.Status != domainauction.StatusActive {
		return nil, nil
	}
	cp := *a
	return &cp, nil
}

func (r *memAuctionRepo) GetByID(_ context.Context, auctionID int64) (*domainauction.Auction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.auctions[auctionID]
	if !ok {
		return nil, nil
	}
	cp := *a
	return &cp, nil
}

func (r *memAuctionRepo) ListExpiredActiveIDs(_ context.Context, limit int) ([]int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	var ids []int64
	for _, a := range r.auctions {
		if a.Status == domainauction.StatusActive && !a.ExpiresAt.After(now) {
			ids = append(ids, a.ID)
			if limit > 0 && len(ids) >= limit {
				break
			}
		}
	}
	return ids, nil
}

func (r *memAuctionRepo) GetCharacterNames(_ context.Context, ids []int64) (map[int64]string, error) {
	out := make(map[int64]string, len(ids))
	for _, id := range ids {
		if name, ok := r.names[id]; ok {
			out[id] = name
		}
	}
	return out, nil
}

func (r *memAuctionRepo) Create(_ context.Context, a *domainauction.Auction) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.nextID
	r.nextID++
	cp := *a
	cp.ID = id
	cp.CreatedAt = time.Now()
	r.auctions[id] = &cp
	a.ID = id
	return id, nil
}

func (r *memAuctionRepo) ExecuteLocked(_ context.Context, auctionID int64, fn func(locked *domainauction.Auction) (int, error)) (*domainauction.Auction, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.auctions[auctionID]
	if !ok || a.Status != domainauction.StatusActive {
		return nil, nil
	}
	cp := *a
	newStatus, err := fn(&cp)
	if err != nil {
		return nil, err
	}
	a.Status = newStatus
	cp.Status = newStatus
	return &cp, nil
}

type memAuctionMailRepo struct {
	mu     sync.Mutex
	nextID int64
	mails  []*domainmail.Mail
}

func (r *memAuctionMailRepo) ListByRecipient(_ context.Context, id int64) ([]*domainmail.Mail, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainmail.Mail
	for _, m := range r.mails {
		if m.RecipientID == id {
			out = append(out, m)
		}
	}
	return out, nil
}

func (r *memAuctionMailRepo) GetByID(_ context.Context, _, _ int64) (*domainmail.Mail, error) {
	return nil, nil
}

func (r *memAuctionMailRepo) CountByRecipient(_ context.Context, id int64) (int, error) {
	list, _ := r.ListByRecipient(context.Background(), id)
	return len(list), nil
}

func (r *memAuctionMailRepo) Create(_ context.Context, m *domainmail.Mail) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	m.ID = r.nextID
	r.mails = append(r.mails, m)
	return m.ID, nil
}

func (r *memAuctionMailRepo) MarkRead(_ context.Context, _, _ int64) (time.Time, error) {
	return time.Now(), nil
}

func (r *memAuctionMailRepo) ClaimWithLock(_ context.Context, _, _ int64, _ func(*domainmail.Mail) error) (*domainmail.Mail, error) {
	return nil, nil
}

func (r *memAuctionMailRepo) Delete(_ context.Context, _, _ int64) (bool, error) {
	return false, nil
}

type memAucCharRepo struct {
	mu    sync.Mutex
	chars map[int64]*domainchar.Character
}

func newMemAucCharRepo(chars ...*domainchar.Character) *memAucCharRepo {
	m := make(map[int64]*domainchar.Character, len(chars))
	for _, c := range chars {
		cp := *c
		m[c.ID] = &cp
	}
	return &memAucCharRepo{chars: m}
}

func (r *memAucCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.chars[id]
	if !ok {
		return nil, nil
	}
	cp := *c
	return &cp, nil
}

func (r *memAucCharRepo) FindByAccountID(_ context.Context, _ uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *memAucCharRepo) FindByMapID(_ context.Context, _ int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *memAucCharRepo) FindByName(_ context.Context, _ string) (*domainchar.Character, error) {
	return nil, nil
}

func (r *memAucCharRepo) Create(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *c
	r.chars[c.ID] = &cp
	return nil
}

func (r *memAucCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *c
	r.chars[c.ID] = &cp
	return nil
}

func (r *memAucCharRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.chars, id)
	return nil
}

func (r *memAucCharRepo) ExistsByName(_ context.Context, _ string) (bool, error) { return false, nil }
func (r *memAucCharRepo) UpdatePosition(_ context.Context, _ int64, _ domainchar.Position) error {
	return nil
}
func (r *memAucCharRepo) UpdateStats(_ context.Context, _ int64, _, _, _ int) error { return nil }
func (r *memAucCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type memAucItemRepo struct {
	mu     sync.Mutex
	nextID int64
	items  map[int64]*domainitem.Item
}

func newMemAucItemRepo() *memAucItemRepo {
	return &memAucItemRepo{nextID: 1, items: make(map[int64]*domainitem.Item)}
}

func (r *memAucItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.items[id]
	if !ok {
		return nil, pkgerrors.ErrItemNotFound
	}
	cp := *it
	return &cp, nil
}

func (r *memAucItemRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == charID {
			cp := *it
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *memAucItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainitem.Item
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st {
			cp := *it
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *memAucItemRepo) FindBySlot(_ context.Context, charID int64, st domainitem.SlotType, idx int) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st && it.SlotIndex == idx {
			cp := *it
			return &cp, nil
		}
	}
	return nil, pkgerrors.ErrItemNotFound
}

func (r *memAucItemRepo) FindEquipped(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	return r.FindByCharacterAndSlotType(context.Background(), charID, domainitem.SlotTypeEquipped)
}

func (r *memAucItemRepo) Create(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *it
	if cp.ID == 0 {
		cp.ID = r.nextID
		r.nextID++
	}
	r.items[cp.ID] = &cp
	it.ID = cp.ID
	return nil
}

func (r *memAucItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[it.ID]; !ok {
		return pkgerrors.ErrItemNotFound
	}
	cp := *it
	r.items[it.ID] = &cp
	return nil
}

func (r *memAucItemRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id)
	return nil
}

func (r *memAucItemRepo) DeleteByCharacterID(_ context.Context, _ int64) error { return nil }
func (r *memAucItemRepo) MoveItem(_ context.Context, id int64, st domainitem.SlotType, idx int) error {
	return nil
}
func (r *memAucItemRepo) UpdateStack(_ context.Context, id int64, stack int) error { return nil }
func (r *memAucItemRepo) FindFirstEmptySlot(_ context.Context, charID int64, st domainitem.SlotType, maxSlots int) (int, error) {
	return 0, nil
}
func (r *memAucItemRepo) CountBySlotType(_ context.Context, _ int64, _ domainitem.SlotType) (int, error) {
	return 0, nil
}

type aucGDRepo struct {
	tables map[string][]json.RawMessage
}

func (r *aucGDRepo) GetByTableAndID(_ context.Context, _ string, _ int) (json.RawMessage, error) {
	return nil, errors.New("na")
}
func (r *aucGDRepo) GetAllByTable(_ context.Context, name string) ([]json.RawMessage, error) {
	return r.tables[name], nil
}
func (r *aucGDRepo) Upsert(_ context.Context, _ string, _ int, _ json.RawMessage) error { return nil }
func (r *aucGDRepo) UpsertBatch(_ context.Context, _ string, _ []gamedata.Record) error {
	return nil
}
func (r *aucGDRepo) DeleteByTableAndID(_ context.Context, _ string, _ int) error { return nil }
func (r *aucGDRepo) DeleteAllByTable(_ context.Context, _ string) error          { return nil }
func (r *aucGDRepo) CountByTable(_ context.Context, _ string) (int, error)       { return 0, nil }
func (r *aucGDRepo) GetTableNames(_ context.Context) ([]string, error) {
	return []string{models.TableItemTemplate}, nil
}

func newTestAuctionGD(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(&aucGDRepo{
		tables: map[string][]json.RawMessage{
			models.TableItemTemplate: {
				json.RawMessage(`{"id":3001,"name":"Dragon Flame Stone","kind":5,"type":3,"req_level":40,"color":4,"gold":10}`),
			},
		},
	}, zap.NewNop())
	if err := mgr.LoadAll(context.Background()); err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	return mgr
}
