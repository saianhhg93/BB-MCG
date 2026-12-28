// In-memory PlaceBid and Settle simulation helpers for auction application unit tests.
package auction

import (
	"context"
	"time"

	domainauction "mcgame-server/internal/domain/auction"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"
)

func (r *memAuctionRepo) attachMailRepo(m *memAuctionMailRepo) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.mailRepo = m
}

func (r *memAuctionRepo) PlaceBid(_ context.Context, p domainauction.PlaceBidParams) (*domainauction.PlaceBidResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.auctions[p.AuctionID]
	if !ok {
		return &domainauction.PlaceBidResult{RejectCode: "not_found"}, nil
	}
	if a.Status != domainauction.StatusActive {
		return &domainauction.PlaceBidResult{RejectCode: "not_active"}, nil
	}
	if !a.ExpiresAt.After(time.Now()) {
		return &domainauction.PlaceBidResult{RejectCode: "expired"}, nil
	}
	if a.SellerID == p.BidderID {
		return &domainauction.PlaceBidResult{RejectCode: "self_bid"}, nil
	}
	if a.BuyoutPrice > 0 && p.BidAmount >= a.BuyoutPrice {
		return &domainauction.PlaceBidResult{RejectCode: "use_buyout"}, nil
	}
	step := int64(10)
	if a.CurrencyType == domainauction.AuctionTypeGold {
		step = 1
	}
	if p.BidAmount < a.CurrentBid+step {
		return &domainauction.PlaceBidResult{RejectCode: "bid_too_low"}, nil
	}
	prevBidder := a.BidderID
	prevBid := a.CurrentBid
	a.CurrentBid = p.BidAmount
	a.BidderID = p.BidderID
	a.BidCount++
	var refundMailID int64
	if prevBidder > 0 && prevBidder != p.BidderID && prevBid > 0 && r.mailRepo != nil {
		var money int64
		var gold int
		if a.CurrencyType == domainauction.AuctionTypeGold {
			gold = int(prevBid)
		} else {
			money = prevBid
		}
		refundMailID, _ = r.mailRepo.Create(context.Background(), &domainmail.Mail{
			RecipientID: prevBidder,
			SenderName:  "Hệ Thống",
			MailType:    domainmail.MailTypeSystem,
			Title:       p.RefundTitle,
			Content:     p.RefundContent,
			Money:       money,
			Gold:        gold,
		})
	}
	return &domainauction.PlaceBidResult{
		OK:            true,
		NewCurrentBid: a.CurrentBid,
		NewBidderID:   a.BidderID,
		NewBidCount:   a.BidCount,
		PrevBidderID:  prevBidder,
		PrevBidAmount: prevBid,
		RefundMailID:  refundMailID,
	}, nil
}

func (r *memAuctionRepo) Settle(_ context.Context, p domainauction.SettleParams) (*domainauction.SettleResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.auctions[p.AuctionID]
	if !ok {
		return &domainauction.SettleResult{RejectCode: "not_found"}, nil
	}
	if a.Status != domainauction.StatusActive {
		return &domainauction.SettleResult{RejectCode: "not_active"}, nil
	}
	attProps := domainitem.StripWantsOnly(a.ItemProperties)
	prevBidder := a.BidderID
	prevBid := a.CurrentBid

	switch p.Mode {
	case "buyout":
		if a.SellerID == p.ActorID {
			return &domainauction.SettleResult{RejectCode: "self_buy"}, nil
		}
		if !a.ExpiresAt.After(time.Now()) {
			return &domainauction.SettleResult{RejectCode: "expired"}, nil
		}
		if a.BuyoutPrice <= 0 {
			return &domainauction.SettleResult{RejectCode: "no_buyout"}, nil
		}
		price := a.BuyoutPrice
		net := price - (price * 5 / 100)
		if net < 1 && price > 0 {
			net = price
		}
		a.Status = domainauction.StatusSold
		a.CurrentBid = price
		a.BidderID = p.ActorID
		if r.mailRepo != nil {
			if prevBidder > 0 && prevBidder != p.ActorID && prevBid > 0 {
				var m int64
				var g int
				if a.CurrencyType == domainauction.AuctionTypeGold {
					g = int(prevBid)
				} else {
					m = prevBid
				}
				_, _ = r.mailRepo.Create(context.Background(), &domainmail.Mail{
					RecipientID: prevBidder, SenderName: "Hệ Thống", MailType: domainmail.MailTypeSystem,
					Title: p.RefundTitle, Content: p.RefundContent, Money: m, Gold: g,
				})
			}
			var m int64
			var g int
			if a.CurrencyType == domainauction.AuctionTypeGold {
				g = int(net)
			} else {
				m = net
			}
			_, _ = r.mailRepo.Create(context.Background(), &domainmail.Mail{
				RecipientID: a.SellerID, SenderName: "Hệ Thống", MailType: domainmail.MailTypeSystem,
				Title: p.SellerTitle, Content: p.SellerContent, Money: m, Gold: g,
			})
			if p.DeliverItemByMail {
				_, _ = r.mailRepo.Create(context.Background(), &domainmail.Mail{
					RecipientID: p.ActorID, SenderName: "Hệ Thống", MailType: domainmail.MailTypeSystem,
					Title: p.ItemTitle, Content: p.ItemContent, HasAttachments: true,
					Attachments: []domainmail.Attachment{{TemplateID: a.TemplateID, StackCount: a.StackCount, Properties: attProps}},
				})
			}
		}
		return &domainauction.SettleResult{OK: true, NewStatus: a.Status, FinalPrice: price, NetProceeds: net, WinnerID: p.ActorID, SellerID: a.SellerID, PrevBidderID: prevBidder, PrevBidAmount: prevBid}, nil
	case "cancel":
		if a.SellerID != p.ActorID {
			return &domainauction.SettleResult{RejectCode: "not_owner"}, nil
		}
		if a.BidCount > 0 || a.BidderID > 0 {
			return &domainauction.SettleResult{RejectCode: "has_bids"}, nil
		}
		a.Status = domainauction.StatusCancelled
		if r.mailRepo != nil {
			_, _ = r.mailRepo.Create(context.Background(), &domainmail.Mail{
				RecipientID: a.SellerID, SenderName: "Hệ Thống", MailType: domainmail.MailTypeSystem,
				Title: p.ItemTitle, Content: p.ItemContent, HasAttachments: true,
				Attachments: []domainmail.Attachment{{TemplateID: a.TemplateID, StackCount: a.StackCount, Properties: attProps}},
			})
		}
		return &domainauction.SettleResult{OK: true, NewStatus: a.Status, SellerID: a.SellerID}, nil
	case "expire":
		if a.ExpiresAt.After(time.Now()) {
			return &domainauction.SettleResult{RejectCode: "not_expired"}, nil
		}
		if a.BidderID > 0 && a.BidCount > 0 {
			price := a.CurrentBid
			net := price - (price * 5 / 100)
			if net < 1 && price > 0 {
				net = price
			}
			a.Status = domainauction.StatusSold
			if r.mailRepo != nil {
				_, _ = r.mailRepo.Create(context.Background(), &domainmail.Mail{
					RecipientID: a.BidderID, SenderName: "Hệ Thống", MailType: domainmail.MailTypeSystem,
					Title: p.ItemTitle, Content: p.ItemContent, HasAttachments: true,
					Attachments: []domainmail.Attachment{{TemplateID: a.TemplateID, StackCount: a.StackCount, Properties: attProps}},
				})
				var m int64
				var g int
				if a.CurrencyType == domainauction.AuctionTypeGold {
					g = int(net)
				} else {
					m = net
				}
				_, _ = r.mailRepo.Create(context.Background(), &domainmail.Mail{
					RecipientID: a.SellerID, SenderName: "Hệ Thống", MailType: domainmail.MailTypeSystem,
					Title: p.SellerTitle, Content: p.SellerContent, Money: m, Gold: g,
				})
			}
			return &domainauction.SettleResult{OK: true, NewStatus: a.Status, FinalPrice: price, NetProceeds: net, WinnerID: a.BidderID, SellerID: a.SellerID}, nil
		}
		a.Status = domainauction.StatusExpired
		if r.mailRepo != nil {
			_, _ = r.mailRepo.Create(context.Background(), &domainmail.Mail{
				RecipientID: a.SellerID, SenderName: "Hệ Thống", MailType: domainmail.MailTypeSystem,
				Title: p.ItemTitle, Content: p.ItemContent, HasAttachments: true,
				Attachments: []domainmail.Attachment{{TemplateID: a.TemplateID, StackCount: a.StackCount, Properties: attProps}},
			})
		}
		return &domainauction.SettleResult{OK: true, NewStatus: a.Status, SellerID: a.SellerID}, nil
	}
	return &domainauction.SettleResult{RejectCode: "invalid_mode"}, nil
}
