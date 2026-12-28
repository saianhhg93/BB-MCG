// RTMP RPC handlers for auction bidding, buyout, and disabled barter exchange.
package auction

import (
	"math"

	appauction "mcgame-server/internal/application/auction"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) AuctionBid(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 2 {
		return map[string]interface{}{"flag": false, "info": "Yêu cầu ra giá không hợp lệ."}, nil
	}
	auctionID, okID := parseStrictPositiveInt64(args[0])
	bidAmount, okBid := parseStrictPositiveInt64(args[1])
	if !okID || !okBid {
		h.logger.Info("auctionBid rejected: invalid numeric args", zap.Int64("char_id", charID), zap.Any("raw_id", args[0]), zap.Any("raw_bid", args[1]))
		return map[string]interface{}{"flag": false, "info": "Số tiền ra giá không hợp lệ."}, nil
	}

	res, err := h.service.PlaceBid(ctx.Context, charID, auctionID, bidAmount)
	if err != nil {
		h.logger.Info("auctionBid rejected", zap.Int64("char_id", charID), zap.Int64("auction_id", auctionID), zap.Error(err))
		return map[string]interface{}{"flag": false, "info": appauction.UserMessage(err)}, nil
	}

	if ctx != nil && ctx.Connection != nil && res.Bidder != nil {
		_ = h.sendCallback(ctx.Connection, "onUPP", map[string]interface{}{
			"money": res.Bidder.Money,
			"gold":  res.Bidder.Gold,
		})
	}
	return map[string]interface{}{
		"flag":        true,
		"info":        "Ra giá thành công!",
		"auctionData": rowToDTO(res.Row),
	}, nil
}

func (h *Handler) AuctionBidMax(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 1 {
		return map[string]interface{}{"flag": false, "info": "Yêu cầu mua ngay không hợp lệ."}, nil
	}
	auctionID, okID := parseStrictPositiveInt64(args[0])
	if !okID {
		h.logger.Info("auctionBidMax rejected: invalid auction id", zap.Int64("char_id", charID), zap.Any("raw_id", args[0]))
		return map[string]interface{}{"flag": false, "info": "Mã đấu giá không hợp lệ."}, nil
	}

	res, err := h.service.Buyout(ctx.Context, charID, auctionID)
	if err != nil {
		h.logger.Info("auctionBidMax rejected", zap.Int64("char_id", charID), zap.Int64("auction_id", auctionID), zap.Error(err))
		return map[string]interface{}{"flag": false, "info": appauction.UserMessage(err)}, nil
	}

	if ctx != nil && ctx.Connection != nil {
		if res.Buyer != nil {
			_ = h.sendCallback(ctx.Connection, "onUPP", map[string]interface{}{
				"money": res.Buyer.Money,
				"gold":  res.Buyer.Gold,
			})
		}
		if res.GrantedItem != nil {
			dto := res.GrantedItem.ToDTO()
			if h.itemService != nil {
				dto = h.itemService.BuildClientItemDTO(res.GrantedItem)
			}
			if res.GrantedItem.ItemType == domainitem.ItemTypeEquipment {
				_ = h.sendCallback(ctx.Connection, "onCreateEquiptInst", dto)
			} else {
				_ = h.sendCallback(ctx.Connection, "onCreateItemInstance", dto)
			}
			_ = h.sendCallback(ctx.Connection, "onAddCharactorSlot", dto)
		}
	}

	msg := "Mua ngay thành công!"
	if res.DeliveredByMail {
		msg = "Mua ngay thành công! Vật phẩm đã được gửi qua thư."
	}
	return map[string]interface{}{
		"flag":      true,
		"info":      msg,
		"auctionId": float64(auctionID),
	}, nil
}

func (h *Handler) AuctionExchange(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, _ := parseCharID(ctx)
	var auctionID int64
	if len(args) > 0 {
		auctionID, _ = parseInt64Arg(args[0])
	}
	h.logger.Info("auctionExchange rejected: not supported", zap.Int64("char_id", charID), zap.Int64("auction_id", auctionID))
	return map[string]interface{}{
		"flag": false,
		"code": "not_exchange",
		"info": "Tính năng đổi vật phẩm lấy vật phẩm chưa được hỗ trợ.",
	}, nil
}

func parseStrictPositiveInt64(v interface{}) (int64, bool) {
	const maxSafe = float64((int64(1) << 53) - 1)
	switch x := v.(type) {
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) || math.Trunc(x) != x || x <= 0 || x > maxSafe {
			return 0, false
		}
		return int64(x), true
	case int:
		if x <= 0 {
			return 0, false
		}
		return int64(x), true
	case int64:
		if x <= 0 {
			return 0, false
		}
		return x, true
	default:
		return 0, false
	}
}
