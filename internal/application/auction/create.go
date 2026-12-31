// Auction listing creation with D9 fee/duration rules, D10 exchange refusal, and delta refund on failure.
package auction

import (
	"context"
	"math"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (s *Service) CreateAuction(ctx context.Context, sellerID int64, req domainauction.CreateRequest) (*CreateResult, error) {
	if req.SlotID <= 0 {
		s.logger.Info("auction create rejected: non-inventory slot", zap.Int64("char_id", sellerID))
		return nil, &UserError{Code: "invalid_slot", Message: "Hiện chỉ hỗ trợ đấu giá vật phẩm trong túi đồ."}
	}
	if req.AuctionType == domainauction.AuctionTypeExchange {
		s.logger.Info("auction create rejected: exchange unsupported", zap.Int64("char_id", sellerID))
		return nil, &UserError{Code: "not_exchange", Message: "Tính năng đổi vật phẩm lấy vật phẩm chưa được hỗ trợ."}
	}
	if req.DurationHrs < 1 || req.DurationHrs > 48 {
		s.logger.Info("auction create rejected: invalid duration", zap.Int64("char_id", sellerID), zap.Int("duration_hrs", req.DurationHrs))
		return nil, &UserError{Code: "invalid_duration", Message: "Thời hạn đấu giá phải từ 1 đến 48 giờ."}
	}

	var startPrice, buyoutPrice int64
	currType := domainauction.AuctionTypeMoney
	switch req.AuctionType {
	case domainauction.AuctionTypeGold:
		currType = domainauction.AuctionTypeGold
		startPrice = req.NowGold
		buyoutPrice = req.MaxGold
	default:
		currType = domainauction.AuctionTypeMoney
		startPrice = req.NowMoney
		buyoutPrice = req.MaxMoney
	}
	if startPrice < 0 || buyoutPrice < 0 || (startPrice <= 0 && buyoutPrice <= 0) {
		return nil, &UserError{Code: "invalid_price", Message: "Giá đấu giá không hợp lệ."}
	}
	if buyoutPrice > 0 && startPrice > buyoutPrice {
		return nil, &UserError{Code: "start_over_buyout", Message: "Giá khởi điểm không được cao hơn giá mua ngay."}
	}
	if currType == domainauction.AuctionTypeGold && (startPrice > math.MaxInt32 || buyoutPrice > math.MaxInt32) {
		s.logger.Info("auction create rejected: gold overflow", zap.Int64("char_id", sellerID), zap.Int64("start", startPrice), zap.Int64("buyout", buyoutPrice))
		return nil, &UserError{Code: "amount_overflow", Message: "Số vàng vượt quá giới hạn cho phép."}
	}

	unlock := s.lockCharacter(sellerID)
	defer unlock()

	seller, err := s.charRepo.FindByID(ctx, sellerID)
	if err != nil || seller == nil {
		return nil, &UserError{Code: "seller_not_found", Message: "Không tìm thấy thông tin nhân vật."}
	}
	if s.itemService == nil {
		return nil, &UserError{Code: "unavailable", Message: "Hệ thống vật phẩm tạm thời không khả dụng."}
	}
	it, err := s.itemService.GetItemByID(ctx, sellerID, req.SlotID)
	if err != nil || it == nil {
		return nil, &UserError{Code: "item_not_found", Message: "Không tìm thấy vật phẩm cần đấu giá."}
	}
	if it.IsBound || it.SlotType == domainitem.SlotTypeEquipped {
		return nil, &UserError{Code: "item_bound", Message: "Không thể đấu giá vật phẩm đang khóa hoặc đang trang bị."}
	}

	if it.Guarded() {
		return nil, pkgerrors.ErrItemGuarded
	}

	beforeRows, err := s.repo.ListActiveBySeller(ctx, sellerID)
	if err != nil {
		return nil, err
	}
	beforeIDs := make(map[int64]struct{}, len(beforeRows))
	for _, r := range beforeRows {
		beforeIDs[r.ID] = struct{}{}
	}

	listingFee := computeListingFee(currType, startPrice, buyoutPrice, req.DurationHrs)
	feeCurr := domainchar.BasicCurrencyMoney
	feeDeducted := false
	if listingFee > 0 {
		if _, err := seller.DeductBasicCurrency(domainchar.BasicCurrencyMoney, listingFee); err != nil {
			feeCurr = domainchar.BasicCurrencyMoneyBind
			if _, errBind := seller.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, listingFee); errBind != nil {
				s.logger.Info("auction create rejected: insufficient fee", zap.Int64("char_id", sellerID), zap.Int64("fee", listingFee))
				return nil, &UserError{Code: "insufficient_fee", Message: "Không đủ bạc để trả phí đăng bán."}
			}
		}
		if err := s.charRepo.Update(ctx, seller); err != nil {
			return nil, err
		}
		if err := s.persistPlayer(ctx, sellerID); err != nil {
			s.refundCurrencyDelta(ctx, sellerID, feeCurr, listingFee)
			return nil, err
		}
		feeDeducted = true
	}

	removedSID := it.CalculateSID()
	props := domainitem.PackTransferProperties(it, nil)
	if _, hasT := props["t"]; !hasT && it.ItemType != domainitem.ItemTypeEquipment && s.gameData != nil {
		if ms := appitem.ResolveItemExpiryMs(it, s.gameData.GetItem(it.TemplateID)); ms > 0 {
			props["t"] = ms
		}
	}

	if _, err := s.itemService.DropItem(ctx, sellerID, it.ID); err != nil {
		if feeDeducted {
			s.refundCurrencyDelta(ctx, sellerID, feeCurr, listingFee)
		}
		return nil, err
	}

	a := &domainauction.Auction{
		SellerID:       sellerID,
		SellerName:     seller.Name,
		TemplateID:     it.TemplateID,
		StackCount:     it.StackCount,
		ItemProperties: props,
		StartPrice:     startPrice,
		BuyoutPrice:    buyoutPrice,
		CurrentBid:     startPrice,
		CurrencyType:   currType,
		ExpiresAt:      time.Now().Add(time.Duration(req.DurationHrs) * time.Hour),
		Status:         domainauction.StatusActive,
	}
	id, err := s.repo.Create(ctx, a)
	if err == nil {
		if _, synthOK := domainauction.EncodeSyntheticItemID(id); !synthOK {
			s.cancelOverflowAuction(ctx, sellerID, id, feeDeducted, feeCurr, listingFee)
			return nil, &UserError{Code: "synth_overflow", Message: "Mã đấu giá đã vượt giới hạn hỗ trợ, vật phẩm đã được hoàn trả qua thư."}
		}
	} else if isDefinitePreCommitError(err) {
		s.restoreOrMailItem(ctx, sellerID, it, props)
		if feeDeducted {
			s.refundCurrencyDelta(ctx, sellerID, feeCurr, listingFee)
		}
		return nil, err
	} else {
		afterRows, rErr := s.recheckSellerAuctions(ctx, sellerID)
		if rErr != nil {
			s.logger.Error("Uncertain auction create state; refusing blind restore/refund",
				zap.Int64("char_id", sellerID),
				zap.Int("template_id", it.TemplateID),
				zap.Int("stack_count", it.StackCount),
				zap.Int("fee_currency", feeCurr),
				zap.Int64("fee", listingFee),
				zap.Error(err),
				zap.NamedError("recheck_err", rErr))
			return nil, pendingReconciliationError()
		}
		var matched *domainauction.Auction
		for _, r := range afterRows {
			if _, existed := beforeIDs[r.ID]; existed {
				continue
			}
			if r.TemplateID == a.TemplateID && r.StackCount == a.StackCount &&
				r.StartPrice == a.StartPrice && r.BuyoutPrice == a.BuyoutPrice &&
				r.CurrencyType == a.CurrencyType {
				matched = r
				break
			}
		}
		if matched == nil {
			s.restoreOrMailItem(ctx, sellerID, it, props)
			if feeDeducted {
				s.refundCurrencyDelta(ctx, sellerID, feeCurr, listingFee)
			}
			return nil, err
		}
		if _, synthOK := domainauction.EncodeSyntheticItemID(matched.ID); !synthOK {
			s.cancelOverflowAuction(ctx, sellerID, matched.ID, feeDeducted, feeCurr, listingFee)
			return nil, &UserError{Code: "synth_overflow", Message: "Mã đấu giá đã vượt giới hạn hỗ trợ, vật phẩm đã được hoàn trả qua thư."}
		}
		a = matched
		a.SellerName = seller.Name
	}

	s.version.Add(1)
	return &CreateResult{
		Row:            s.enrichRow(a),
		RemovedSID:     removedSID,
		OriginalItemID: it.ID,
		Seller:         seller,
	}, nil
}

func (s *Service) cancelOverflowAuction(ctx context.Context, sellerID, auctionID int64, feeDeducted bool, feeCurr int, listingFee int64) {
	if res, cancelErr := s.repo.Settle(ctx, domainauction.SettleParams{
		AuctionID:   auctionID,
		Mode:        "cancel",
		ActorID:     sellerID,
		ItemTitle:   "Hủy đấu giá",
		ItemContent: "Phiên đấu giá vượt giới hạn mã hỗ trợ, vật phẩm đã được hoàn trả qua thư.",
	}); cancelErr != nil || res == nil || !res.OK {
		s.logger.Error("Failed to cancel overflow auction",
			zap.Int64("char_id", sellerID),
			zap.Int64("auction_id", auctionID),
			zap.Error(cancelErr))
	}
	if feeDeducted {
		s.refundCurrencyDelta(ctx, sellerID, feeCurr, listingFee)
	}
}
