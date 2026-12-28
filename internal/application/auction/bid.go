// Atomic auction bidding service implementing D1-D3, D5, eager DB save, uncertain-commit check, and delta refunds.
package auction

import (
	"context"
	"math"
	"time"

	domainauction "mcgame-server/internal/domain/auction"

	"go.uber.org/zap"
)

func (s *Service) PlaceBid(ctx context.Context, bidderID, auctionID, bidAmount int64) (*BidResult, error) {
	if auctionID <= 0 || bidAmount <= 0 {
		s.logger.Info("auction bid rejected: invalid args", zap.Int64("char_id", bidderID), zap.Int64("auction_id", auctionID), zap.Int64("amount", bidAmount))
		return nil, &UserError{Code: "invalid_bid", Message: "Giá đặt không hợp lệ."}
	}

	unlock := s.lockCharacter(bidderID)
	defer unlock()

	a, err := s.repo.GetActiveByID(ctx, auctionID)
	if err != nil {
		return nil, err
	}
	if a == nil {
		s.logger.Info("auction bid rejected: not found or inactive", zap.Int64("char_id", bidderID), zap.Int64("auction_id", auctionID))
		return nil, mapRejectCode("not_active")
	}
	if !a.ExpiresAt.After(time.Now()) {
		s.logger.Info("auction bid rejected: expired", zap.Int64("char_id", bidderID), zap.Int64("auction_id", auctionID))
		return nil, mapRejectCode("expired")
	}
	if a.SellerID == bidderID {
		s.logger.Info("auction bid rejected: self bid", zap.Int64("char_id", bidderID), zap.Int64("auction_id", auctionID))
		return nil, mapRejectCode("self_bid")
	}
	if a.CurrencyType != domainauction.AuctionTypeMoney && a.CurrencyType != domainauction.AuctionTypeGold {
		s.logger.Info("auction bid rejected: unsupported currency", zap.Int64("char_id", bidderID), zap.Int64("auction_id", auctionID))
		return nil, mapRejectCode("invalid_currency")
	}
	if a.CurrencyType == domainauction.AuctionTypeGold && bidAmount > math.MaxInt32 {
		s.logger.Info("auction bid rejected: gold overflow", zap.Int64("char_id", bidderID), zap.Int64("auction_id", auctionID), zap.Int64("amount", bidAmount))
		return nil, mapRejectCode("amount_overflow")
	}
	if a.BuyoutPrice > 0 && bidAmount >= a.BuyoutPrice {
		s.logger.Info("auction bid rejected: use buyout", zap.Int64("char_id", bidderID), zap.Int64("auction_id", auctionID), zap.Int64("amount", bidAmount))
		return nil, mapRejectCode("use_buyout")
	}
	step := int64(10)
	if a.CurrencyType == domainauction.AuctionTypeGold {
		step = 1
	}
	if bidAmount < a.CurrentBid+step {
		s.logger.Info("auction bid rejected: bid too low", zap.Int64("char_id", bidderID), zap.Int64("auction_id", auctionID), zap.Int64("amount", bidAmount), zap.Int64("current_bid", a.CurrentBid))
		return nil, mapRejectCode("bid_too_low")
	}

	expectedPrevBidder := int64(0)
	expectedPrevBid := int64(0)
	charge := bidAmount
	if a.BidderID == bidderID {
		expectedPrevBidder = bidderID
		expectedPrevBid = a.CurrentBid
		charge = bidAmount - a.CurrentBid
	}

	bidder, err := s.charRepo.FindByID(ctx, bidderID)
	if err != nil || bidder == nil {
		return nil, &UserError{Code: "bidder_not_found", Message: "Không tìm thấy thông tin nhân vật."}
	}
	basicCurr := auctionCurrencyToBasic(a.CurrencyType)
	if _, err := bidder.DeductBasicCurrency(basicCurr, charge); err != nil {
		s.logger.Info("auction bid rejected: insufficient balance", zap.Int64("char_id", bidderID), zap.Int64("auction_id", auctionID), zap.Int64("charge", charge))
		return nil, &UserError{Code: "insufficient_balance", Message: "Không đủ tiền để ra giá."}
	}
	if err := s.charRepo.Update(ctx, bidder); err != nil {
		return nil, err
	}
	if err := s.persistPlayer(ctx, bidderID); err != nil {
		s.refundCurrencyDelta(ctx, bidderID, basicCurr, charge)
		return nil, err
	}

	bidRes, sqlErr := s.repo.PlaceBid(ctx, domainauction.PlaceBidParams{
		AuctionID:          auctionID,
		BidderID:           bidderID,
		BidAmount:          bidAmount,
		ExpectedPrevBid:    expectedPrevBid,
		ExpectedPrevBidder: expectedPrevBidder,
		RefundTitle:        "Hoàn tiền đấu giá",
		RefundContent:      "Giá đặt của bạn đã bị người chơi khác vượt qua. Tiền đấu giá được hoàn lại đầy đủ.",
	})
	if sqlErr != nil {
		if isDefinitePreCommitError(sqlErr) {
			s.refundCurrencyDelta(ctx, bidderID, basicCurr, charge)
			return nil, sqlErr
		}
		latest, rErr := s.recheckAuctionByID(ctx, auctionID)
		if rErr != nil {
			s.logger.Error("Uncertain auction bid state; refusing blind refund",
				zap.Int64("char_id", bidderID),
				zap.Int64("auction_id", auctionID),
				zap.Int("currency", basicCurr),
				zap.Int64("amount", charge),
				zap.Error(sqlErr),
				zap.NamedError("recheck_err", rErr))
			return nil, pendingReconciliationError()
		}
		if latest != nil && latest.Status == domainauction.StatusActive && latest.BidderID == bidderID && latest.CurrentBid == bidAmount {
			a.CurrentBid = latest.CurrentBid
			a.BidderID = latest.BidderID
			a.BidCount = latest.BidCount
			s.fillParticipantNames(ctx, []*domainauction.Auction{a})
			s.version.Add(1)
			return &BidResult{Row: s.enrichRow(a), Bidder: bidder}, nil
		}
		if latest == nil || latest.BidCount == a.BidCount || latest.CurrentBid < bidAmount {
			s.refundCurrencyDelta(ctx, bidderID, basicCurr, charge)
			return nil, sqlErr
		}
		s.logger.Error("Ambiguous auction bid state after recheck; refusing blind refund",
			zap.Int64("char_id", bidderID),
			zap.Int64("auction_id", auctionID),
			zap.Int("currency", basicCurr),
			zap.Int64("amount", charge),
			zap.Int64("latest_bid", latest.CurrentBid),
			zap.Int64("latest_bidder", latest.BidderID),
			zap.Error(sqlErr))
		return nil, pendingReconciliationError()
	}
	if !bidRes.OK {
		s.logger.Info("auction bid rejected by db", zap.Int64("char_id", bidderID), zap.Int64("auction_id", auctionID), zap.String("code", bidRes.RejectCode))
		s.refundCurrencyDelta(ctx, bidderID, basicCurr, charge)
		return nil, mapRejectCode(bidRes.RejectCode)
	}

	a.CurrentBid = bidRes.NewCurrentBid
	a.BidderID = bidRes.NewBidderID
	a.BidCount = bidRes.NewBidCount
	s.fillParticipantNames(ctx, []*domainauction.Auction{a})
	s.version.Add(1)
	return &BidResult{Row: s.enrichRow(a), Bidder: bidder}, nil
}
