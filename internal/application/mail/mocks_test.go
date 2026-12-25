// In-memory thread-safe mock repositories for mail application service tests.
package mail

import (
	"context"
	"errors"
	"sync"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
)

type memMailRepo struct {
	mu     sync.Mutex
	nextID int64
	mails  map[int64]*domainmail.Mail
}

func newMemMailRepo() *memMailRepo {
	return &memMailRepo{
		nextID: 1,
		mails:  make(map[int64]*domainmail.Mail),
	}
}

func (r *memMailRepo) ListByRecipient(_ context.Context, recipientID int64) ([]*domainmail.Mail, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainmail.Mail
	for _, m := range r.mails {
		if m.RecipientID == recipientID {
			cp := *m
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *memMailRepo) GetByID(_ context.Context, mailID, recipientID int64) (*domainmail.Mail, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, ok := r.mails[mailID]
	if !ok || m.RecipientID != recipientID {
		return nil, nil
	}
	cp := *m
	cp.Attachments = append([]domainmail.Attachment(nil), m.Attachments...)
	return &cp, nil
}

func (r *memMailRepo) CountByRecipient(_ context.Context, recipientID int64) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, m := range r.mails {
		if m.RecipientID == recipientID {
			count++
		}
	}
	return count, nil
}

func (r *memMailRepo) Create(_ context.Context, m *domainmail.Mail) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.nextID
	r.nextID++
	cp := *m
	cp.ID = id
	cp.CreatedAt = time.Now()
	cp.Attachments = append([]domainmail.Attachment(nil), m.Attachments...)
	r.mails[id] = &cp
	m.ID = id
	m.CreatedAt = cp.CreatedAt
	return id, nil
}

func (r *memMailRepo) MarkRead(_ context.Context, mailID, recipientID int64) (time.Time, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, ok := r.mails[mailID]
	if !ok || m.RecipientID != recipientID {
		return time.Time{}, errors.New("not found")
	}
	now := time.Now()
	m.IsRead = true
	m.ReadAt = &now
	return now, nil
}

func (r *memMailRepo) ClaimWithLock(_ context.Context, mailID, recipientID int64, fn func(locked *domainmail.Mail) error) (*domainmail.Mail, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, ok := r.mails[mailID]
	if !ok || m.RecipientID != recipientID || m.AttachmentsClaimed {
		return nil, nil
	}
	cp := *m
	cp.Attachments = append([]domainmail.Attachment(nil), m.Attachments...)
	if fn != nil {
		if err := fn(&cp); err != nil {
			return nil, err
		}
	}
	m.AttachmentsClaimed = true
	cp.AttachmentsClaimed = true
	return &cp, nil
}

func (r *memMailRepo) Delete(_ context.Context, mailID, recipientID int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	m, ok := r.mails[mailID]
	if !ok || m.RecipientID != recipientID {
		return false, nil
	}
	delete(r.mails, mailID)
	return true, nil
}

type memCharRepo struct {
	mu    sync.Mutex
	chars map[int64]*domainchar.Character
}

func newMemCharRepo(list ...*domainchar.Character) *memCharRepo {
	m := make(map[int64]*domainchar.Character, len(list))
	for _, c := range list {
		cp := *c
		m[c.ID] = &cp
	}
	return &memCharRepo{chars: m}
}

func (r *memCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.chars[id]
	if !ok {
		return nil, nil
	}
	cp := *c
	return &cp, nil
}

func (r *memCharRepo) FindByAccountID(_ context.Context, _ uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *memCharRepo) FindByMapID(_ context.Context, _ int) ([]*domainchar.Character, error) {
	return nil, nil
}

func (r *memCharRepo) FindByName(_ context.Context, name string) (*domainchar.Character, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.chars {
		if c.Name == name {
			cp := *c
			return &cp, nil
		}
	}
	return nil, nil
}

func (r *memCharRepo) Create(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *c
	r.chars[c.ID] = &cp
	return nil
}

func (r *memCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *c
	r.chars[c.ID] = &cp
	return nil
}

func (r *memCharRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.chars, id)
	return nil
}

func (r *memCharRepo) ExistsByName(_ context.Context, name string) (bool, error) {
	c, _ := r.FindByName(context.Background(), name)
	return c != nil, nil
}
func (r *memCharRepo) UpdatePosition(_ context.Context, _ int64, _ domainchar.Position) error {
	return nil
}
func (r *memCharRepo) UpdateStats(_ context.Context, _ int64, _, _, _ int) error { return nil }
func (r *memCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type memItemRepo struct {
	mu     sync.Mutex
	nextID int64
	items  map[int64]*domainitem.Item
}

func newMemItemRepo() *memItemRepo {
	return &memItemRepo{nextID: 1, items: make(map[int64]*domainitem.Item)}
}

func (r *memItemRepo) FindByID(_ context.Context, id int64) (*domainitem.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.items[id]
	if !ok {
		return nil, pkgerrors.ErrItemNotFound
	}
	cp := *it
	return &cp, nil
}

func (r *memItemRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainitem.Item, error) {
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

func (r *memItemRepo) FindByCharacterAndSlotType(_ context.Context, charID int64, st domainitem.SlotType) ([]*domainitem.Item, error) {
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

func (r *memItemRepo) FindBySlot(_ context.Context, charID int64, st domainitem.SlotType, idx int) (*domainitem.Item, error) {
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

func (r *memItemRepo) FindEquipped(_ context.Context, charID int64) ([]*domainitem.Item, error) {
	return r.FindByCharacterAndSlotType(context.Background(), charID, domainitem.SlotTypeEquipped)
}

func (r *memItemRepo) Create(_ context.Context, it *domainitem.Item) error {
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

func (r *memItemRepo) Update(_ context.Context, it *domainitem.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[it.ID]; !ok {
		return pkgerrors.ErrItemNotFound
	}
	cp := *it
	r.items[it.ID] = &cp
	return nil
}

func (r *memItemRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, id)
	return nil
}

func (r *memItemRepo) DeleteByCharacterID(_ context.Context, charID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, it := range r.items {
		if it.CharacterID == charID {
			delete(r.items, id)
		}
	}
	return nil
}

func (r *memItemRepo) MoveItem(_ context.Context, id int64, st domainitem.SlotType, idx int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.items[id]
	if !ok {
		return pkgerrors.ErrItemNotFound
	}
	it.SlotType = st
	it.SlotIndex = idx
	return nil
}

func (r *memItemRepo) UpdateStack(_ context.Context, id int64, stack int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	it, ok := r.items[id]
	if !ok {
		return pkgerrors.ErrItemNotFound
	}
	it.StackCount = stack
	return nil
}

func (r *memItemRepo) FindFirstEmptySlot(_ context.Context, charID int64, st domainitem.SlotType, maxSlots int) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	used := make(map[int]struct{})
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st {
			used[it.SlotIndex] = struct{}{}
		}
	}
	for i := 0; i < maxSlots; i++ {
		if _, ok := used[i]; !ok {
			return i, nil
		}
	}
	return -1, errors.New("full")
}

func (r *memItemRepo) CountBySlotType(_ context.Context, charID int64, st domainitem.SlotType) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, it := range r.items {
		if it.CharacterID == charID && it.SlotType == st {
			count++
		}
	}
	return count, nil
}
