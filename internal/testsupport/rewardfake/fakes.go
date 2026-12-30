// Fakes for reward tests: a character store, a feature state store, a bag and a mailbox that can be told to fail. Like
// the real ones they hand out copies, so a change that was never saved is not visible to the next reader.
package rewardfake

import (
	"context"
	"encoding/json"
	"errors"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
	domainmail "mcgame-server/internal/domain/mail"
	domainfeature "mcgame-server/internal/domain/statfeature"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/google/uuid"
)

var ErrDown = errors.New("database is down")

type Chars struct {
	saved    *domainchar.Character
	FailSave bool
}

func NewChars(id int64, setup func(c *domainchar.Character)) *Chars {
	c := domainchar.NewCharacter(uuid.New(), "Tester", 1, 1)
	c.ID, c.Level = id, 100
	if setup != nil {
		setup(c)
	}
	return &Chars{saved: c}
}

func (s *Chars) Now() *domainchar.Character { return s.saved.Clone() }

func (s *Chars) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return s.saved.Clone(), nil
}

func (s *Chars) Update(_ context.Context, c *domainchar.Character) error {
	if s.FailSave {
		return ErrDown
	}
	s.saved = c.Clone()
	return nil
}

func (s *Chars) UpdatePosition(context.Context, int64, domainchar.Position) error { return nil }

type Features struct {
	domainfeature.Repository
	rows     map[string][]byte
	FailLoad bool
	FailSave bool
}

func NewFeatures() *Features { return &Features{rows: map[string][]byte{}} }

func (r *Features) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	if r.FailLoad {
		return nil, ErrDown
	}
	var out []*domainfeature.CharacterFeatureState
	for key, raw := range r.rows {
		st := &domainfeature.CharacterFeatureState{FeatureKey: key}
		if err := json.Unmarshal(raw, &st.State); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, nil
}

func (r *Features) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.FailSave {
		return ErrDown
	}
	raw, err := json.Marshal(st.State)
	r.rows[st.FeatureKey] = raw
	return err
}

func (r *Features) Raw(key string) string { return string(r.rows[key]) }

type Bag struct {
	Full   bool
	Broken bool
	Items  map[int]int
}

func (b *Bag) GrantItems(_ context.Context, _ int64, gifts []rewards.Gift) error {
	switch {
	case b.Broken:
		return ErrDown
	case b.Full:
		return pkgerrors.ErrInventoryFull
	}
	for _, g := range gifts {
		b.Items[g.TemplateID] += g.Qty
	}
	return nil
}

func (b *Bag) ConsumeBagTemplate(_ context.Context, _ int64, templateID, qty int) bool {
	if b.Items[templateID] < qty {
		return false
	}
	b.Items[templateID] -= qty
	return true
}

type Mailbox struct {
	Fail bool
	Sent []domainmail.Attachment
}

func (m *Mailbox) SendSystemMail(_ context.Context, to int64, _, _ string, _ int64, _ int, attachments []domainmail.Attachment) (*domainmail.Mail, error) {
	if m.Fail {
		return nil, ErrDown
	}
	m.Sent = append(m.Sent, attachments...)
	return &domainmail.Mail{RecipientID: to, Attachments: attachments}, nil
}

func (m *Mailbox) Count(templateID int) int {
	n := 0
	for _, a := range m.Sent {
		if a.TemplateID == templateID {
			n += a.StackCount
		}
	}
	return n
}

func Delivery() (*rewards.Delivery, *Bag, *Mailbox) {
	bag, mails := &Bag{Items: map[int]int{}}, &Mailbox{}
	d := rewards.NewDelivery(bag, nil)
	d.SetMailer(mails, nil)
	return d, bag, mails
}
