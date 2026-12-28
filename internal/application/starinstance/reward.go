// Open-sourced by BaoLT

// Reward formulas for Tinh Giới Thập Nhị Cung wins, and the delivery of Tinh Toái: bag first, mail when the bag refuses.
package starinstance

import (
	"context"
	"errors"

	appstar "mcgame-server/internal/application/star"
	domainmail "mcgame-server/internal/domain/mail"

	"go.uber.org/zap"
)

type ItemGranter interface {
	GrantItem(ctx context.Context, charID int64, templateID, qty int) error
}

type ItemMailer interface {
	SendSystemMail(ctx context.Context, recipientID int64, title, content string, money int64, gold int, attachments []domainmail.Attachment) (*domainmail.Mail, error)
}

func StarPntForLevel(level int) int {
	return level * 10
}

func ShardsForLevel(level int, newRecord bool) int {
	if newRecord {
		return level * 2
	}
	return level
}

func (s *Service) SetShardDelivery(bag ItemGranter, mail ItemMailer) {
	s.bag, s.mail = bag, mail
}

func (s *Service) giveShards(ctx context.Context, charID int64, sid, qty int) {
	itemID := appstar.SpeedUpItemID(sid)
	if itemID == 0 || s.bag == nil {
		return
	}
	err := s.bag.GrantItem(ctx, charID, itemID, qty)
	if err == nil {
		return
	}
	if s.mail != nil {
		_, mailErr := s.mail.SendSystemMail(ctx, charID, "Tinh Toái", "Túi đồ không nhận được Tinh Toái của trận Tinh Cung vừa thắng, hệ thống gửi qua thư.", 0, 0,
			[]domainmail.Attachment{{TemplateID: itemID, StackCount: qty}})
		if mailErr == nil {
			return
		}
		err = errors.Join(err, mailErr)
	}
	s.logger.Error("star_instance: shards not delivered", zap.Int64("char_id", charID), zap.Int("item_id", itemID), zap.Int("qty", qty), zap.Error(err))
}
