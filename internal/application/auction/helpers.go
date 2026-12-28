// Helper functions for auction row enrichment, D9 fee calculation, delta currency refunds, and rejection mapping.
package auction

import (
	"context"
	"math"

	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"

	"go.uber.org/zap"
)

func (s *Service) enrichRow(a *domainauction.Auction) *ListedRow {
	_, meta := domainitem.ExtractTransferMeta(a.ItemProperties)
	row := &ListedRow{
		Auction:  a,
		ItemName: "",
		ItemKind: 1,
		ItemType: 28,
	}
	isWing := false
	if meta.HasItemType {
		row.IsEquipment = meta.ItemType == domainitem.ItemTypeEquipment
	}
	if s.gameData != nil {
		if meta.HasItemType {
			if row.IsEquipment {
				if eq := s.gameData.GetEquipment(a.TemplateID); eq != nil {
					row.ItemName = eq.Name
					row.ItemKind = int(eq.Kind)
					row.ItemType = int(eq.Type)
					row.ReqLevel = int(eq.ReqLevel)
					row.ColorCode = int(eq.ColorCode)
					if row.ColorCode <= 0 {
						row.ColorCode = int(eq.Color)
					}
					isWing = int(eq.Kind) == 13
				}
			} else if tpl := s.gameData.GetItem(a.TemplateID); tpl != nil {
				row.ItemName = tpl.Name
				row.ItemKind = int(tpl.Kind)
				row.ItemType = int(tpl.Type)
				row.ReqLevel = int(tpl.ReqLevel)
				row.ColorCode = int(tpl.Color)
			}
		} else if tpl := s.gameData.GetItem(a.TemplateID); tpl != nil {
			row.ItemName = tpl.Name
			row.ItemKind = int(tpl.Kind)
			row.ItemType = int(tpl.Type)
			row.ReqLevel = int(tpl.ReqLevel)
			row.ColorCode = int(tpl.Color)
		} else if eq := s.gameData.GetEquipment(a.TemplateID); eq != nil {
			row.IsEquipment = true
			row.ItemName = eq.Name
			row.ItemKind = int(eq.Kind)
			row.ItemType = int(eq.Type)
			row.ReqLevel = int(eq.ReqLevel)
			row.ColorCode = int(eq.ColorCode)
			if row.ColorCode <= 0 {
				row.ColorCode = int(eq.Color)
			}
			isWing = int(eq.Kind) == 13
		}
	}
	if meta.HasColorCode {
		row.ColorCode = meta.ColorCode
	}
	if row.IsEquipment {
		if isWing {
			wc := row.ColorCode
			if wc < 0 {
				wc = 0
			}
			if wc > 4 {
				wc = 4
			}
			row.DisplayColor = wc
		} else {
			row.DisplayColor = domainitem.EquipmentDisplayColorFromColorCode(row.ColorCode)
		}
	} else {
		row.DisplayColor = row.ColorCode
	}
	return row
}

func (s *Service) resolveItemType(templateID int) domainitem.ItemType {
	if s.gameData != nil {
		if tpl := s.gameData.GetItem(templateID); tpl != nil {
			switch int(tpl.Type) {
			case 1:
				return domainitem.ItemTypeConsumable
			case 2:
				return domainitem.ItemTypeEquipment
			case 3:
				return domainitem.ItemTypeMaterial
			case 4:
				return domainitem.ItemTypeQuest
			}
		}
		if eq := s.gameData.GetEquipment(templateID); eq != nil {
			return domainitem.ItemTypeEquipment
		}
	}
	return domainitem.ItemTypeMaterial
}

func computeListingFee(currType int, startPrice, buyoutPrice int64, durationHrs int) int64 {
	pct := 0.1
	if currType == domainauction.AuctionTypeGold {
		pct = 0.2
	}
	avg := float64(startPrice+buyoutPrice) / 2.0
	return int64(math.Round(avg*pct/100.0 + float64(durationHrs)*5.0))
}

func (s *Service) lockCharacter(charID int64) func() {
	if s.itemService == nil {
		return func() {}
	}
	return s.itemService.LockCharacter(charID)
}

func (s *Service) persistPlayer(ctx context.Context, charID int64) error {
	if s.persister == nil {
		return nil
	}
	return s.persister.SavePlayer(ctx, charID)
}

func (s *Service) refundCurrencyDelta(ctx context.Context, charID int64, curr int, amount int64) {
	if amount <= 0 || s.charRepo == nil {
		return
	}
	latest, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || latest == nil {
		s.logger.Error("Failed to reload character for auction delta refund",
			zap.Int64("char_id", charID),
			zap.Int("currency", curr),
			zap.Int64("amount", amount),
			zap.Error(err))
		return
	}
	latest.AddBasicCurrency(curr, amount)
	if err := s.charRepo.Update(ctx, latest); err != nil {
		s.logger.Error("Failed to apply auction delta refund",
			zap.Int64("char_id", charID),
			zap.Int("currency", curr),
			zap.Int64("amount", amount),
			zap.Error(err))
		return
	}
	if err := s.persistPlayer(ctx, charID); err != nil {
		s.logger.Error("Failed to persist auction delta refund",
			zap.Int64("char_id", charID),
			zap.Int("currency", curr),
			zap.Int64("amount", amount),
			zap.Error(err))
	}
}

func mapRejectCode(code string) *UserError {
	switch code {
	case "not_found":
		return &UserError{Code: code, Message: "Không tìm thấy vật phẩm đấu giá."}
	case "not_active":
		return &UserError{Code: code, Message: "Vật phẩm đấu giá đã kết thúc."}
	case "expired":
		return &UserError{Code: code, Message: "Vật phẩm đấu giá đã hết hạn."}
	case "self_bid":
		return &UserError{Code: code, Message: "Không thể tự ra giá vật phẩm của chính mình."}
	case "self_buy":
		return &UserError{Code: code, Message: "Không thể mua ngay vật phẩm của chính mình."}
	case "no_buyout":
		return &UserError{Code: code, Message: "Không thể mua ngay!"}
	case "use_buyout":
		return &UserError{Code: code, Message: "Giá đặt bằng hoặc cao hơn giá mua ngay, vui lòng bấm Mua ngay."}
	case "bid_too_low":
		return &UserError{Code: code, Message: "Giá đặt phải cao hơn giá hiện tại ít nhất 10 bạc hoặc 1 vàng."}
	case "has_bids":
		return &UserError{Code: code, Message: "Đã có người ra giá, không thể hủy đấu giá."}
	case "not_owner":
		return &UserError{Code: code, Message: "Bạn không phải người bán vật phẩm này."}
	case "amount_overflow":
		return &UserError{Code: code, Message: "Số vàng vượt quá giới hạn cho phép."}
	case "state_changed":
		return &UserError{Code: code, Message: "Trạng thái đấu giá vừa thay đổi, vui lòng thử lại."}
	case "not_expired":
		return &UserError{Code: code, Message: "Đấu giá chưa hết hạn."}
	default:
		return &UserError{Code: code, Message: "Không thể thực hiện thao tác đấu giá."}
	}
}

func auctionCurrencyToBasic(currType int) int {
	if currType == domainauction.AuctionTypeGold {
		return domainchar.BasicCurrencyGold
	}
	return domainchar.BasicCurrencyMoney
}
