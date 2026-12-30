// Bag side of the reward delivery: gives all gifts of one call or none of them, and shows the changed slots to the
// player. Rewards that do not fit are mailed by rewards.Delivery.
package main

import (
	"context"
	"fmt"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/rewards"
	domainmail "mcgame-server/internal/domain/mail"
	mailhandler "mcgame-server/internal/presentation/rtmp/handlers/mail"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

const (
	noteRewardMailed = "Túi đồ đã đầy, phần thưởng được gửi vào hộp thư."
	noteActionUndone = "Có lỗi khi lưu, thao tác đã được hoàn lại. Hãy thử lại sau."
)

func (a phase5ItemAdapter) GrantItem(ctx context.Context, charID int64, templateID, qty int) error {
	if templateID <= 0 || qty <= 0 {
		return nil
	}
	return a.GrantItems(ctx, charID, []rewards.Gift{{TemplateID: templateID, Qty: qty}})
}

func (a phase5ItemAdapter) GrantItems(ctx context.Context, charID int64, gifts []rewards.Gift) error {
	if a.itemSvc == nil || len(gifts) == 0 {
		return nil
	}
	grants := make([]appitem.BagGrant, 0, len(gifts))
	for _, g := range gifts {
		grants = append(grants, appitem.BagGrant{TemplateID: g.TemplateID, ItemType: a.resolveItemType(g.TemplateID), Count: g.Qty, IsBound: g.Bound})
	}
	ledger := a.itemSvc.OpenLedger(charID)
	if err := ledger.Room(ctx, grants...); err != nil {
		return err
	}
	for _, grant := range grants {
		if _, err := ledger.Give(ctx, grant); err != nil {
			if undo := ledger.Undo(ctx); undo != nil {
				err = fmt.Errorf("reward given in part (%v): %w", err, undo)
			}
			rtmputils.SendLedger(a.characterConn(charID), ledger, a.itemSvc.BuildClientItemDTO)
			return err
		}
	}
	rtmputils.SendLedger(a.characterConn(charID), ledger, a.itemSvc.BuildClientItemDTO)
	return nil
}

func (a phase5ItemAdapter) noteNotDelivered(charID int64) {
	if conn := a.characterConn(charID); conn != nil {
		_ = conn.SendCallback("onSystemMidMsg", noteActionUndone)
	}
}

func (a phase5ItemAdapter) mailNotifier(mails *mailhandler.Handler) func(mail *domainmail.Mail) {
	return func(mail *domainmail.Mail) {
		mails.PushNewMail(mail)
		if conn := a.characterConn(mail.RecipientID); conn != nil {
			_ = conn.SendCallback("onSystemMidMsg", noteRewardMailed)
		}
	}
}
