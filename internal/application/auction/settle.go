// Atomic auction buyout (D3/D4/D8), cancel (D6), and expired sweeper (D7) backed by player.settle_auction.
package auction

import (
	"context"
	"math"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainauction "mcgame-server/internal/domain/auction"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"

	"go.uber.org/zap"
)

func (s *Service) CancelAuction(ctx context.Context, sellerID, auctionID int64) (*domainauction.Auction, error) {
	a, err := s.repo.GetByID(ctx, auctionID)
	if err != nil {
		return nil, err
	}
	if a == nil {
		s.logger.Info("auction cancel rejected: not found", zap.Int64("char_id", sellerID), zap.Int64("auction_id", auctionID))
		return nil, mapRejectCode("not_found")
	}

	res, err := s.repo.Settle(ctx, domainauction.SettleParams{
		AuctionID:   auctionID,
		Mode:        "cancel",
		ActorID:     sellerID,
		ItemTitle:   "Hủy đấu giá",
		ItemContent: "Vật phẩm đấu giá đã được hoàn trả.",
	})
	if err != nil {
		return nil, err
	}
	if !res.OK {
		s.logger.Info("auction cancel rejected", zap.Int64("char_id", sellerID), zap.Int64("auction_id", auctionID), zap.String("code", res.RejectCode))
		return nil, mapRejectCode(res.RejectCode)
	}
	a.Status = res.NewStatus
	s.version.Add(1)
	return a, nil
}

func (s *Service) SweepExpired(ctx context.Context, batchSize int) (int, error) {
	if s == nil || s.repo == nil {
		return 0, nil
	}
	if batchSize <= 0 {
		batchSize = 50
	}
	ids, err := s.repo.ListExpiredActiveIDs(ctx, batchSize)
	if err != nil {
		return 0, err
	}
	processed := 0
	for _, auctionID := range ids {
		res, settleErr := s.repo.Settle(ctx, domainauction.SettleParams{
			AuctionID:     auctionID,
			Mode:          "expire",
			ItemTitle:     "Kết thúc đấu giá",
			ItemContent:   "Vật phẩm từ phiên đấu giá đã kết thúc.",
			SellerTitle:   "Bán đấu giá thành công",
			SellerContent: "Vật phẩm đấu giá đã bán (đã trừ 5% phí sàn).",
		})
		if settleErr != nil {
			s.logger.Error("Failed to settle expired auction",
				zap.Int64("auction_id", auctionID),
				zap.Error(settleErr))
			continue
		}
		if !res.OK {
			s.logger.Info("Skipped expired auction settlement",
				zap.Int64("auction_id", auctionID),
				zap.String("code", res.RejectCode))
			continue
		}
		s.version.Add(1)
		processed++
	}
	return processed, nil
}

func (s *Service) Buyout(ctx context.Context, buyerID, auctionID int64) (*BuyoutResult, error) {
	if auctionID <= 0 {
		return nil, mapRejectCode("not_found")
	}

	unlock := s.lockCharacter(buyerID)
	defer unlock()

	a, err := s.repo.GetActiveByID(ctx, auctionID)
	if err != nil {
		return nil, err
	}
	if a == nil {
		s.logger.Info("auction buyout rejected: not found or inactive", zap.Int64("char_id", buyerID), zap.Int64("auction_id", auctionID))
		return nil, mapRejectCode("not_active")
	}
	if a.SellerID == buyerID {
		s.logger.Info("auction buyout rejected: self buy", zap.Int64("char_id", buyerID), zap.Int64("auction_id", auctionID))
		return nil, mapRejectCode("self_buy")
	}
	if !a.ExpiresAt.After(time.Now()) {
		s.logger.Info("auction buyout rejected: expired", zap.Int64("char_id", buyerID), zap.Int64("auction_id", auctionID))
		return nil, mapRejectCode("expired")
	}
	if a.CurrencyType != domainauction.AuctionTypeMoney && a.CurrencyType != domainauction.AuctionTypeGold {
		s.logger.Info("auction buyout rejected: unsupported currency", zap.Int64("char_id", buyerID), zap.Int64("auction_id", auctionID))
		return nil, mapRejectCode("invalid_currency")
	}
	if a.BuyoutPrice <= 0 {
		s.logger.Info("auction buyout rejected: no buyout price", zap.Int64("char_id", buyerID), zap.Int64("auction_id", auctionID))
		return nil, mapRejectCode("no_buyout")
	}
	if a.CurrencyType == domainauction.AuctionTypeGold && a.BuyoutPrice > math.MaxInt32 {
		s.logger.Info("auction buyout rejected: gold overflow", zap.Int64("char_id", buyerID), zap.Int64("auction_id", auctionID))
		return nil, mapRejectCode("amount_overflow")
	}

	expectedPrevBidder := int64(0)
	expectedPrevBid := int64(0)
	charge := a.BuyoutPrice
	if a.BidderID == buyerID {
		expectedPrevBidder = buyerID
		expectedPrevBid = a.CurrentBid
		charge = a.BuyoutPrice - a.CurrentBid
		if charge < 0 {
			charge = 0
		}
	}

	buyer, err := s.charRepo.FindByID(ctx, buyerID)
	if err != nil || buyer == nil {
		return nil, &UserError{Code: "buyer_not_found", Message: "Không tìm thấy thông tin nhân vật."}
	}
	basicCurr := auctionCurrencyToBasic(a.CurrencyType)
	if charge > 0 {
		if _, err := buyer.DeductBasicCurrency(basicCurr, charge); err != nil {
			s.logger.Info("auction buyout rejected: insufficient balance", zap.Int64("char_id", buyerID), zap.Int64("auction_id", auctionID), zap.Int64("charge", charge))
			return nil, &UserError{Code: "insufficient_balance", Message: "Không đủ tiền để mua ngay."}
		}
		if err := s.charRepo.Update(ctx, buyer); err != nil {
			return nil, err
		}
		if err := s.persistPlayer(ctx, buyerID); err != nil {
			s.refundCurrencyDelta(ctx, buyerID, basicCurr, charge)
			return nil, err
		}
	}

	deliverByMail := true
	if s.itemService != nil {
		if freeSlots, slotErr := s.itemService.GetBagRemainingSlots(ctx, buyerID); slotErr == nil && freeSlots > 0 {
			deliverByMail = false
		}
	}

	settleRes, sqlErr := s.repo.Settle(ctx, domainauction.SettleParams{
		AuctionID:          auctionID,
		Mode:               "buyout",
		ActorID:            buyerID,
		ExpectedPrevBidder: expectedPrevBidder,
		ExpectedPrevBid:    expectedPrevBid,
		DeliverItemByMail:  deliverByMail,
		ItemTitle:          "Mua đấu giá thành công",
		ItemContent:        "Túi đầy hoặc chuyển qua thư: vật phẩm đấu giá bạn đã mua.",
		SellerTitle:        "Bán đấu giá thành công",
		SellerContent:      "Vật phẩm đấu giá đã bán (đã trừ 5% phí sàn).",
		RefundTitle:        "Hoàn tiền đấu giá",
		RefundContent:      "Vật phẩm đấu giá đã có người mua ngay. Tiền đặt của bạn được hoàn lại đầy đủ.",
	})
	if sqlErr != nil {
		if isDefinitePreCommitError(sqlErr) {
			s.refundCurrencyDelta(ctx, buyerID, basicCurr, charge)
			return nil, sqlErr
		}
		latest, rErr := s.recheckAuctionByID(ctx, auctionID)
		if rErr != nil {
			s.logger.Error("Uncertain auction buyout state; refusing blind refund",
				zap.Int64("char_id", buyerID),
				zap.Int64("auction_id", auctionID),
				zap.Int("currency", basicCurr),
				zap.Int64("amount", charge),
				zap.Error(sqlErr),
				zap.NamedError("recheck_err", rErr))
			return nil, pendingReconciliationError()
		}
		if latest != nil && latest.Status == domainauction.StatusSold && latest.BidderID == buyerID {
			a.Status = latest.Status
			a.CurrentBid = latest.CurrentBid
			a.BidderID = latest.BidderID
			s.version.Add(1)
			granted, mailed := s.deliverBoughtItem(ctx, buyerID, auctionID, a, deliverByMail)
			return &BuyoutResult{Auction: a, Buyer: buyer, GrantedItem: granted, DeliveredByMail: mailed}, nil
		}
		s.refundCurrencyDelta(ctx, buyerID, basicCurr, charge)
		return nil, sqlErr
	}
	if !settleRes.OK {
		s.logger.Info("auction buyout rejected by db", zap.Int64("char_id", buyerID), zap.Int64("auction_id", auctionID), zap.String("code", settleRes.RejectCode))
		s.refundCurrencyDelta(ctx, buyerID, basicCurr, charge)
		return nil, mapRejectCode(settleRes.RejectCode)
	}

	a.Status = settleRes.NewStatus
	a.CurrentBid = settleRes.FinalPrice
	a.BidderID = settleRes.WinnerID
	s.version.Add(1)
	granted, mailed := s.deliverBoughtItem(ctx, buyerID, auctionID, a, deliverByMail)
	return &BuyoutResult{
		Auction:         a,
		Buyer:           buyer,
		GrantedItem:     granted,
		DeliveredByMail: mailed,
	}, nil
}

func (s *Service) deliverBoughtItem(ctx context.Context, buyerID, auctionID int64, a *domainauction.Auction, alreadyMailed bool) (*domainitem.Item, bool) {
	if alreadyMailed {
		return nil, true
	}
	wantQty := a.StackCount
	if wantQty <= 0 {
		wantQty = 1
	}
	var granted *domainitem.Item
	added := 0
	cleanProps, meta := domainitem.ExtractTransferMeta(a.ItemProperties)
	if s.itemService != nil {
		itemType := s.resolveItemType(a.TemplateID)
		if meta.HasItemType {
			itemType = meta.ItemType
		}
		spec := appitem.TransferredItemSpec{
			TemplateID:      a.TemplateID,
			ItemType:        itemType,
			StackCount:      wantQty,
			IsBound:         false,
			ColorCode:       meta.ColorCode,
			HasStarLevel:    meta.HasStarLevel,
			StarLevel:       meta.StarLevel,
			HasEnchantLevel: meta.HasEnchantLv,
			EnchantLevel:    meta.EnchantLevel,
			Durability:      meta.Durability,
			MaxDurability:   meta.MaxDurability,
			Properties:      cleanProps,
		}
		it, n, err := s.itemService.GrantTransferredItem(ctx, buyerID, spec)
		granted = it
		added = n
		if err == nil && added >= wantQty {
			return granted, false
		}
		if err != nil {
			s.logger.Warn("GrantTransferredItem partial or failed on buyout; mailing remainder",
				zap.Int64("auction_id", auctionID),
				zap.Int64("buyer_id", buyerID),
				zap.Int("want_qty", wantQty),
				zap.Int("added_qty", added),
				zap.Error(err))
		}
	}
	missing := wantQty - added
	if missing <= 0 {
		return granted, false
	}
	if s.mailService != nil {
		att := []domainmail.Attachment{{
			SlotIndex:  0,
			TemplateID: a.TemplateID,
			StackCount: missing,
			IsBound:    false,
			Properties: domainitem.StripWantsOnly(a.ItemProperties),
		}}
		if _, err := s.mailService.SendSystemMail(ctx, buyerID, "Mua đấu giá thành công", "Túi đầy hoặc lỗi thêm đồ: phần vật phẩm đấu giá còn thiếu được gửi qua thư.", 0, 0, att); err != nil {
			if _, retryErr := s.mailService.SendSystemMail(ctx, buyerID, "Mua đấu giá thành công", "Túi đầy hoặc lỗi thêm đồ: phần vật phẩm đấu giá còn thiếu được gửi qua thư.", 0, 0, att); retryErr != nil {
				s.logger.Error("Failed to fallback-mail bought auction item",
					zap.Int64("auction_id", auctionID),
					zap.Int64("buyer_id", buyerID),
					zap.Int("missing_qty", missing),
					zap.Error(retryErr))
			}
		}
	}
	return granted, true
}
