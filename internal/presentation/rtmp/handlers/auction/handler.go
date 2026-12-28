// RTMP RPC handlers for auction house operations (auctionSearch, addAuction, addAuctionMoreByPM, cancelAuction, auctionExchange, closeAuction).
package auction

import (
	"context"
	"math"
	"strconv"
	"time"

	appauction "mcgame-server/internal/application/auction"
	domainauction "mcgame-server/internal/domain/auction"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type Handler struct {
	service    *appauction.Service
	logger     *zap.Logger
	callbackFn func(conn *rtmp.Connection, method string, args ...interface{}) error
}

func NewHandler(service *appauction.Service, logger *zap.Logger) *Handler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Handler{service: service, logger: logger}
}

func (h *Handler) sendCallback(conn *rtmp.Connection, method string, args ...interface{}) error {
	if h.callbackFn != nil {
		return h.callbackFn(conn, method, args...)
	}
	if conn == nil {
		return nil
	}
	return conn.SendCallback(method, args...)
}

func (h *Handler) BuildMyAuctionList(ctx context.Context, sellerID int64) (map[string]interface{}, error) {
	rows, err := h.service.ListBySeller(ctx, sellerID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]interface{}, len(rows))
	for _, r := range rows {
		out[strconv.FormatInt(r.Auction.ID, 10)] = rowToDTO(r)
	}
	return out, nil
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("auctionSearch", h.AuctionSearch)
	dispatcher.Register("addAuction", h.AddAuction)
	dispatcher.Register("addAuctionMoreByPM", h.AddAuctionMoreByPM)
	dispatcher.Register("cancelAuction", h.CancelAuction)
	dispatcher.Register("auctionExchange", h.AuctionExchange)
	dispatcher.Register("closeAuction", h.CloseAuction)
}

func (h *Handler) AuctionSearch(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	argMap := map[string]interface{}{}
	if len(args) > 0 {
		if m, ok := args[0].(map[string]interface{}); ok {
			argMap = m
		}
	}

	filter := domainauction.SearchFilter{
		Kind:      int(int64Arg(argMap["kind"])),
		Type:      int(int64Arg(argMap["type"])),
		LevelLow:  int(int64Arg(argMap["levelLow"])),
		LevelHigh: int(int64Arg(argMap["levelHigh"])),
		Name:      stringArg(argMap["name"]),
		Exchange:  int(int64Arg(argMap["exchange"])),
	}

	ver, rows, err := h.service.Search(ctx.Context, filter)
	if err != nil {
		h.logger.Error("auctionSearch failed", zap.Error(err))
		return map[string]interface{}{
			"arg":     argMap,
			"version": float64(1),
			"list":    map[string]interface{}{},
		}, nil
	}

	listMap := make(map[string]interface{}, len(rows))
	for _, r := range rows {
		listMap[strconv.FormatInt(r.Auction.ID, 10)] = rowToDTO(r)
	}

	return map[string]interface{}{
		"arg":     argMap,
		"version": float64(ver),
		"list":    listMap,
	}, nil
}

func (h *Handler) AddAuction(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 1 {
		return false, nil
	}
	payload, okMap := args[0].(map[string]interface{})
	if !okMap {
		return false, nil
	}
	return h.processCreate(ctx, charID, payload), nil
}

func (h *Handler) AddAuctionMoreByPM(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 1 {
		return false, nil
	}
	batchMap, okMap := args[0].(map[string]interface{})
	if !okMap {
		return false, nil
	}
	allOK := true
	for _, raw := range batchMap {
		entry, okEntry := raw.(map[string]interface{})
		if !okEntry {
			continue
		}
		if !h.processCreate(ctx, charID, entry) {
			allOK = false
		}
	}
	return allOK, nil
}

func (h *Handler) processCreate(ctx *rtmp.RPCContext, charID int64, payload map[string]interface{}) bool {
	var wants []interface{}
	if rawWants, ok := payload["wants"].([]interface{}); ok {
		wants = rawWants
	}
	req := domainauction.CreateRequest{
		AuctionType: int(int64Arg(payload["auctionType"])),
		SlotID:      int64Arg(payload["slotId"]),
		PetID:       int64Arg(payload["petId"]),
		Type:        int(int64Arg(payload["type"])),
		TemplateID:  int(int64Arg(payload["itemId"])),
		StackNum:    int(int64Arg(payload["stackNum"])),
		NowMoney:    int64Arg(payload["nowMoney"]),
		MaxMoney:    int64Arg(payload["maxMoney"]),
		NowGold:     int64Arg(payload["nowGold"]),
		MaxGold:     int64Arg(payload["maxGold"]),
		DurationHrs: int(int64Arg(payload["duration"])),
		Wants:       wants,
	}

	res, err := h.service.CreateAuction(ctx.Context, charID, req)
	if err != nil {
		h.logger.Warn("addAuction failed", zap.Int64("char_id", charID), zap.Error(err))
		return false
	}

	if ctx != nil && ctx.Connection != nil {
		if res.RemovedSID > 0 && req.SlotID > 0 {
			_ = h.sendCallback(ctx.Connection, "onDelCharactorSlot", float64(req.SlotID), res.RemovedSID)
		}
		if res.Seller != nil {
			_ = h.sendCallback(ctx.Connection, "onUPP", map[string]interface{}{
				"money":     res.Seller.Money,
				"moneyBind": res.Seller.MoneyBind,
				"gold":      res.Seller.Gold,
			})
		}
		if res.Row != nil {
			dto := rowToDTO(res.Row)
			if res.OriginalItemID > 0 {
				clearDTO := make(map[string]interface{}, len(dto))
				for k, v := range dto {
					clearDTO[k] = v
				}
				clearDTO["itemId"] = float64(res.OriginalItemID)
				_ = h.sendCallback(ctx.Connection, "onAddAuction", clearDTO)
			}
			_ = h.sendCallback(ctx.Connection, "onAddAuction", dto)
		}
	}
	return true
}

func (h *Handler) CancelAuction(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 1 {
		return false, nil
	}
	auctionID, okID := parseInt64Arg(args[0])
	if !okID {
		return false, nil
	}
	if _, err := h.service.CancelAuction(ctx.Context, charID, auctionID); err != nil {
		h.logger.Info("cancelAuction rejected", zap.Int64("char_id", charID), zap.Int64("auction_id", auctionID), zap.Error(err))
		if ctx != nil && ctx.Connection != nil {
			_ = h.sendCallback(ctx.Connection, "onSystemMidMsgOrNote", "Không thể hủy đấu giá này.")
		}
		return false, nil
	}
	if ctx != nil && ctx.Connection != nil {
		_ = h.sendCallback(ctx.Connection, "onDelAuction", float64(auctionID))
	}
	return true, nil
}

func (h *Handler) AuctionExchange(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, ok := parseCharID(ctx)
	if !ok || len(args) < 1 {
		return map[string]interface{}{"flag": false, "info": "Yêu cầu không hợp lệ."}, nil
	}
	auctionID, okID := parseInt64Arg(args[0])
	if !okID {
		return map[string]interface{}{"flag": false, "info": "Mã đấu giá không hợp lệ."}, nil
	}

	res, err := h.service.Buyout(ctx.Context, charID, auctionID)
	if err != nil {
		return map[string]interface{}{"flag": false, "info": err.Error()}, nil
	}

	if ctx != nil && ctx.Connection != nil {
		if res.Buyer != nil {
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
				"money": res.Buyer.Money,
				"gold":  res.Buyer.Gold,
			})
		}
		if res.GrantedItem != nil {
			dto := res.GrantedItem.ToDTO()
			if res.GrantedItem.ItemType == domainitem.ItemTypeEquipment {
				_ = ctx.Connection.SendCallback("onCreateEquiptInst", dto)
			} else {
				_ = ctx.Connection.SendCallback("onCreateItemInstance", dto)
			}
			_ = ctx.Connection.SendCallback("onAddCharactorSlot", dto)
		}
	}

	return map[string]interface{}{
		"flag": true,
		"id":   float64(auctionID),
	}, nil
}

func (h *Handler) CloseAuction(_ *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return nil, nil
}

func rowToDTO(r *appauction.ListedRow) map[string]interface{} {
	a := r.Auction
	var nowMoney, maxMoney, nowGold, maxGold int64
	switch a.CurrencyType {
	case domainauction.AuctionTypeGold:
		nowGold = a.CurrentBid
		maxGold = a.BuyoutPrice
	case domainauction.AuctionTypeMoney:
		nowMoney = a.CurrentBid
		maxMoney = a.BuyoutPrice
	}
	var wants interface{} = []interface{}{}
	if w, ok := a.ItemProperties["wants"]; ok && w != nil {
		wants = w
	}
	clientTableType := 28
	if r.IsEquipment {
		clientTableType = 18
	}
	synthID, _ := domainauction.EncodeSyntheticItemID(a.ID)
	hoursLeft := math.Ceil(time.Until(a.ExpiresAt).Hours())
	if hoursLeft < 0 {
		hoursLeft = 0
	}
	return map[string]interface{}{
		"id":          float64(a.ID),
		"sellerId":    float64(a.SellerID),
		"wn":          a.SellerName,
		"pn":          a.BidderName,
		"name":        r.ItemName,
		"auctionType": a.CurrencyType,
		"nowMoney":    float64(nowMoney),
		"maxMoney":    float64(maxMoney),
		"nowGold":     float64(nowGold),
		"maxGold":     float64(maxGold),
		"itemKind":    r.ItemKind,
		"itemType":    r.ItemType,
		"type":        clientTableType,
		"tid":         a.TemplateID,
		"itemId":      float64(synthID),
		"stackNum":    a.StackCount,
		"reqLevel":    r.ReqLevel,
		"color":       r.DisplayColor,
		"colorCode":   int64(r.ColorCode),
		"wants":       wants,
		"lastTime":    hoursLeft,
		"endTime":     float64(a.ExpiresAt.UnixMilli()),
	}
}

func parseCharID(ctx *rtmp.RPCContext) (int64, bool) {
	if ctx == nil || ctx.CharacterID == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

func parseInt64Arg(v interface{}) (int64, bool) {
	switch x := v.(type) {
	case float64:
		return int64(x), true
	case int:
		return int64(x), true
	case int64:
		return x, true
	case string:
		n, err := strconv.ParseInt(x, 10, 64)
		return n, err == nil
	}
	return 0, false
}

func int64Arg(v interface{}) int64 {
	n, _ := parseInt64Arg(v)
	return n
}

func stringArg(v interface{}) string {
	s, _ := v.(string)
	return s
}
