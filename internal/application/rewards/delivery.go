// Delivery hands reward items to a player: into the bag, or by system mail when the bag has no room. The bag either
// takes every gift of one call or none, so the mail never repeats something the player already has. An error means the
// player got nothing and the caller has to give back what it charged or claimed.
package rewards

import (
	"context"
	"errors"
	"fmt"

	domainmail "mcgame-server/internal/domain/mail"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	mailTitle = "Phần thưởng"
	mailBody  = "Túi đồ đã đầy nên phần thưởng được gửi qua thư. Hãy dọn túi rồi nhận đính kèm."
)

type Gift struct {
	TemplateID int
	Qty        int
	Bound      bool
}

type Granter interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
}

type Bag interface {
	GrantItems(ctx context.Context, charID int64, gifts []Gift) error
	ConsumeBagTemplate(ctx context.Context, charID int64, templateID, qty int) bool
}

type Mailer interface {
	SendSystemMail(ctx context.Context, recipientID int64, title, content string, money int64, gold int, attachments []domainmail.Attachment) (*domainmail.Mail, error)
}

type Delivery struct {
	bag    Bag
	mailer Mailer
	notify func(mail *domainmail.Mail)
	logger *zap.Logger
}

func NewDelivery(bag Bag, logger *zap.Logger) *Delivery {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Delivery{bag: bag, logger: logger}
}

func (d *Delivery) SetMailer(mailer Mailer, notify func(mail *domainmail.Mail)) {
	d.mailer, d.notify = mailer, notify
}

func (d *Delivery) ConsumeBagTemplate(ctx context.Context, charID int64, templateID, qty int) bool {
	return d.bag.ConsumeBagTemplate(ctx, charID, templateID, qty)
}

func (d *Delivery) GrantItem(ctx context.Context, charID int64, templateID, qty int) error {
	return d.GrantItems(ctx, charID, []Gift{{TemplateID: templateID, Qty: qty}})
}

func (d *Delivery) GrantItems(ctx context.Context, charID int64, gifts []Gift) error {
	gifts = deliverable(gifts)
	if len(gifts) == 0 {
		return nil
	}
	err := d.bag.GrantItems(ctx, charID, gifts)
	if errors.Is(err, pkgerrors.ErrInventoryFull) {
		err = d.send(ctx, charID, gifts)
	}
	if err != nil {
		d.logger.Error("reward items not delivered", zap.Int64("char_id", charID), zap.Any("gifts", gifts), zap.Error(err))
	}
	return err
}

func (d *Delivery) send(ctx context.Context, charID int64, gifts []Gift) error {
	if d.mailer == nil {
		return pkgerrors.ErrInventoryFull
	}
	attachments := make([]domainmail.Attachment, 0, len(gifts))
	for _, g := range gifts {
		attachments = append(attachments, domainmail.Attachment{TemplateID: g.TemplateID, StackCount: g.Qty, IsBound: g.Bound})
	}
	mail, err := d.mailer.SendSystemMail(ctx, charID, mailTitle, mailBody, 0, 0, attachments)
	if err != nil {
		return fmt.Errorf("bag full and mail not sent: %w", err)
	}
	if d.notify != nil {
		d.notify(mail)
	}
	return nil
}

func Give(ctx context.Context, items Granter, charID int64, gifts ...Gift) error {
	gifts = deliverable(gifts)
	if items == nil || charID <= 0 || len(gifts) == 0 {
		return nil
	}
	if all, ok := items.(interface {
		GrantItems(ctx context.Context, charID int64, gifts []Gift) error
	}); ok {
		return all.GrantItems(ctx, charID, gifts)
	}
	for _, g := range gifts {
		if err := items.GrantItem(ctx, charID, g.TemplateID, g.Qty); err != nil {
			return err
		}
	}
	return nil
}

func deliverable(gifts []Gift) []Gift {
	out := make([]Gift, 0, len(gifts))
	for _, g := range gifts {
		if g.TemplateID > 0 && g.Qty > 0 {
			out = append(out, g)
		}
	}
	return out
}
