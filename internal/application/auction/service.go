// Application service for auction search, listing, cancellation, and concurrency-safe buyout/exchange.
package auction

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"time"

	appitem "mcgame-server/internal/application/item"
	appmail "mcgame-server/internal/application/mail"
	domainauction "mcgame-server/internal/domain/auction"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type ListedRow struct {
	Auction      *domainauction.Auction
	ItemName     string
	ItemKind     int
	ItemType     int
	ReqLevel     int
	ColorCode    int
	DisplayColor int
	IsEquipment  bool
}

type CreateResult struct {
	Row            *ListedRow
	RemovedSID     int
	OriginalItemID int64
	Seller         *domainchar.Character
}

type BuyoutResult struct {
	Auction     *domainauction.Auction
	Buyer       *domainchar.Character
	GrantedItem *domainitem.Item
}

type Service struct {
	repo        domainauction.Repository
	charRepo    domainchar.Repository
	itemService *appitem.Service
	mailService *appmail.Service
	gameData    *gamedata.Manager
	logger      *zap.Logger
	version     atomic.Int64
}

func NewService(
	repo domainauction.Repository,
	charRepo domainchar.Repository,
	itemService *appitem.Service,
	mailService *appmail.Service,
	gameData *gamedata.Manager,
	logger *zap.Logger,
) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	s := &Service{
		repo:        repo,
		charRepo:    charRepo,
		itemService: itemService,
		mailService: mailService,
		gameData:    gameData,
		logger:      logger,
	}
	s.version.Store(1)
	return s
}

func (s *Service) Search(ctx context.Context, filter domainauction.SearchFilter) (int64, []*ListedRow, error) {
	auctions, err := s.repo.ListActive(ctx, 250)
	if err != nil {
		return 0, nil, err
	}
	s.fillParticipantNames(ctx, auctions)

	nameFilter := strings.ToLower(strings.TrimSpace(filter.Name))
	out := make([]*ListedRow, 0, len(auctions))
	for _, a := range auctions {
		row := s.enrichRow(a)
		if filter.SellerID > 0 && a.SellerID != filter.SellerID {
			continue
		}
		if filter.Type > 0 && row.ItemType != filter.Type {
			continue
		}
		if filter.Kind > 0 && row.ItemKind != filter.Kind {
			continue
		}
		if filter.LevelLow > 0 && row.ReqLevel < filter.LevelLow {
			continue
		}
		if filter.LevelHigh > 0 && row.ReqLevel > filter.LevelHigh {
			continue
		}
		if nameFilter != "" && !strings.Contains(strings.ToLower(row.ItemName), nameFilter) {
			continue
		}
		out = append(out, row)
	}
	return s.version.Load(), out, nil
}

func (s *Service) ListBySeller(ctx context.Context, sellerID int64) ([]*ListedRow, error) {
	auctions, err := s.repo.ListActiveBySeller(ctx, sellerID)
	if err != nil {
		return nil, err
	}
	s.fillParticipantNames(ctx, auctions)
	out := make([]*ListedRow, 0, len(auctions))
	for _, a := range auctions {
		out = append(out, s.enrichRow(a))
	}
	return out, nil
}

func (s *Service) GetActiveAuctionItem(ctx context.Context, auctionID int64) (*domainitem.Item, error) {
	synthID, ok := domainauction.EncodeSyntheticItemID(auctionID)
	if !ok {
		return nil, nil
	}
	a, err := s.repo.GetActiveByID(ctx, auctionID)
	if err != nil || a == nil {
		return nil, err
	}
	cleanProps, meta := domainitem.ExtractTransferMeta(a.ItemProperties)
	itemType := s.resolveItemType(a.TemplateID)
	if meta.HasItemType {
		itemType = meta.ItemType
	}
	colorCode := meta.ColorCode
	if !meta.HasColorCode && itemType == domainitem.ItemTypeEquipment && s.gameData != nil {
		if eq := s.gameData.GetEquipment(a.TemplateID); eq != nil {
			colorCode = int(eq.ColorCode)
			if colorCode <= 0 {
				colorCode = int(eq.Color)
			}
		}
	}
	it := domainitem.NewItem(0, a.TemplateID, itemType, domainitem.SlotTypeBag, 0)
	it.ID = synthID
	it.StackCount = a.StackCount
	it.IsBound = false
	it.ColorCode = colorCode
	if meta.HasStarLevel {
		it.StarLevel = meta.StarLevel
	}
	if meta.HasEnchantLv {
		it.EnchantLevel = meta.EnchantLevel
	}
	if meta.Durability != nil {
		dur := *meta.Durability
		it.Durability = &dur
	}
	if meta.MaxDurability != nil {
		maxDur := *meta.MaxDurability
		it.MaxDurability = &maxDur
	}
	if cleanProps != nil {
		it.Properties = cleanProps
	} else {
		it.Properties = map[string]interface{}{}
	}
	return it, nil
}

func (s *Service) fillParticipantNames(ctx context.Context, auctions []*domainauction.Auction) {
	seen := make(map[int64]struct{}, len(auctions)*2)
	ids := make([]int64, 0, len(auctions)*2)
	for _, a := range auctions {
		if a.SellerID > 0 {
			if _, ok := seen[a.SellerID]; !ok {
				seen[a.SellerID] = struct{}{}
				ids = append(ids, a.SellerID)
			}
		}
		if a.BidderID > 0 {
			if _, ok := seen[a.BidderID]; !ok {
				seen[a.BidderID] = struct{}{}
				ids = append(ids, a.BidderID)
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	names, _ := s.repo.GetCharacterNames(ctx, ids)
	for _, a := range auctions {
		a.SellerName = names[a.SellerID]
		if a.BidderID > 0 {
			a.BidderName = names[a.BidderID]
		}
	}
}

func (s *Service) CreateAuction(ctx context.Context, sellerID int64, req domainauction.CreateRequest) (*CreateResult, error) {
	if req.SlotID <= 0 {
		return nil, errors.New("only inventory items are supported for auction")
	}
	if req.DurationHrs <= 0 {
		req.DurationHrs = 24
	}
	if req.DurationHrs > 72 {
		req.DurationHrs = 72
	}

	seller, err := s.charRepo.FindByID(ctx, sellerID)
	if err != nil || seller == nil {
		return nil, errors.New("seller not found")
	}
	if s.itemService == nil {
		return nil, errors.New("item service unavailable")
	}
	it, err := s.itemService.GetItemByID(ctx, sellerID, req.SlotID)
	if err != nil || it == nil {
		return nil, errors.New("item not found")
	}
	if it.IsBound || it.SlotType == domainitem.SlotTypeEquipped {
		return nil, errors.New("cannot auction bound or equipped item")
	}

	var startPrice, buyoutPrice int64
	currType := domainauction.AuctionTypeMoney
	switch req.AuctionType {
	case domainauction.AuctionTypeGold:
		currType = domainauction.AuctionTypeGold
		startPrice = req.NowGold
		buyoutPrice = req.MaxGold
	case domainauction.AuctionTypeExchange:
		currType = domainauction.AuctionTypeExchange
		startPrice = 0
		buyoutPrice = 0
	default:
		currType = domainauction.AuctionTypeMoney
		startPrice = req.NowMoney
		buyoutPrice = req.MaxMoney
	}
	if currType != domainauction.AuctionTypeExchange {
		if startPrice < 0 || buyoutPrice < 0 || (startPrice <= 0 && buyoutPrice <= 0) {
			return nil, errors.New("invalid auction price")
		}
	}
	if buyoutPrice > 0 && startPrice > buyoutPrice {
		return nil, errors.New("start price exceeds buyout")
	}

	origSeller := seller.Clone()
	listingFee := computeListingFee(currType, startPrice, buyoutPrice, req.DurationHrs)
	feeDeducted := false
	if listingFee > 0 {
		if _, err := seller.DeductBasicCurrency(domainchar.BasicCurrencyMoney, listingFee); err != nil {
			if _, errBind := seller.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, listingFee); errBind != nil {
				return nil, err
			}
		}
		if err := s.charRepo.Update(ctx, seller); err != nil {
			return nil, err
		}
		feeDeducted = true
	}

	removedSID := it.CalculateSID()
	var extra map[string]interface{}
	if len(req.Wants) > 0 {
		extra = map[string]interface{}{"wants": req.Wants}
	}
	props := domainitem.PackTransferProperties(it, extra)
	if _, hasT := props["t"]; !hasT && it.ItemType != domainitem.ItemTypeEquipment && s.gameData != nil {
		if ms := appitem.ResolveItemExpiryMs(it, s.gameData.GetItem(it.TemplateID)); ms > 0 {
			props["t"] = ms
		}
	}

	if _, err := s.itemService.DropItem(ctx, sellerID, it.ID); err != nil {
		if feeDeducted {
			_ = s.charRepo.Update(ctx, origSeller)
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
			err = errors.New("auction id exceeds synthetic range")
		}
	}
	if err != nil {
		_ = s.itemService.RestoreItemAtSlot(ctx, sellerID, it)
		if feeDeducted {
			_ = s.charRepo.Update(ctx, origSeller)
		}
		return nil, err
	}
	s.version.Add(1)
	return &CreateResult{
		Row:            s.enrichRow(a),
		RemovedSID:     removedSID,
		OriginalItemID: it.ID,
		Seller:         seller,
	}, nil
}

func (s *Service) CancelAuction(ctx context.Context, sellerID, auctionID int64) (*domainauction.Auction, error) {
	locked, err := s.repo.ExecuteLocked(ctx, auctionID, func(a *domainauction.Auction) (int, error) {
		if a.SellerID != sellerID {
			return 0, errors.New("not auction owner")
		}
		return domainauction.StatusCancelled, nil
	})
	if err != nil {
		return nil, err
	}
	if locked == nil {
		return nil, errors.New("auction not found or no longer active")
	}
	s.version.Add(1)

	if s.mailService != nil {
		att := []domainmail.Attachment{{
			SlotIndex:  0,
			TemplateID: locked.TemplateID,
			StackCount: locked.StackCount,
			IsBound:    false,
			Properties: domainitem.StripWantsOnly(locked.ItemProperties),
		}}
		if _, mailErr := s.mailService.SendSystemMail(ctx, locked.SellerID, "Hủy đấu giá", "Vật phẩm đấu giá đã được hoàn trả.", 0, 0, att); mailErr != nil {
			if _, retryErr := s.mailService.SendSystemMail(ctx, locked.SellerID, "Hủy đấu giá", "Vật phẩm đấu giá đã được hoàn trả.", 0, 0, att); retryErr != nil {
				s.logger.Error("Failed to return cancelled auction item via mail",
					zap.Int64("auction_id", auctionID),
					zap.Int64("seller_id", locked.SellerID),
					zap.Error(retryErr))
				return nil, retryErr
			}
		}
	}
	return locked, nil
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
		locked, lockErr := s.repo.ExecuteLocked(ctx, auctionID, func(a *domainauction.Auction) (int, error) {
			if !time.Now().After(a.ExpiresAt) {
				return 0, errors.New("auction not yet expired")
			}
			return domainauction.StatusExpired, nil
		})
		if lockErr != nil || locked == nil {
			continue
		}
		s.version.Add(1)
		if s.mailService != nil {
			att := []domainmail.Attachment{{
				SlotIndex:  0,
				TemplateID: locked.TemplateID,
				StackCount: locked.StackCount,
				IsBound:    false,
				Properties: domainitem.StripWantsOnly(locked.ItemProperties),
			}}
			if _, mailErr := s.mailService.SendSystemMail(ctx, locked.SellerID, "Đấu giá hết hạn", "Vật phẩm đấu giá đã hết hạn và được hoàn trả.", 0, 0, att); mailErr != nil {
				if _, retryErr := s.mailService.SendSystemMail(ctx, locked.SellerID, "Đấu giá hết hạn", "Vật phẩm đấu giá đã hết hạn và được hoàn trả.", 0, 0, att); retryErr != nil {
					s.logger.Error("Failed to return expired auction item via mail",
						zap.Int64("auction_id", auctionID),
						zap.Int64("seller_id", locked.SellerID),
						zap.Error(retryErr))
				}
			}
		}
		processed++
	}
	return processed, nil
}

func (s *Service) Buyout(ctx context.Context, buyerID, auctionID int64) (*BuyoutResult, error) {
	var buyerSnapshot *domainchar.Character
	var origBuyer *domainchar.Character
	var buyerUpdated bool
	locked, err := s.repo.ExecuteLocked(ctx, auctionID, func(a *domainauction.Auction) (int, error) {
		if a.SellerID == buyerID {
			return 0, errors.New("cannot buy own auction")
		}
		if time.Now().After(a.ExpiresAt) {
			return 0, errors.New("auction expired")
		}
		if a.CurrencyType == domainauction.AuctionTypeExchange {
			return 0, errors.New("barter exchange requires matching items")
		}
		price := a.BuyoutPrice
		if price <= 0 {
			price = a.StartPrice
		}
		if price <= 0 {
			return 0, errors.New("auction has no buyout price")
		}

		buyer, err := s.charRepo.FindByID(ctx, buyerID)
		if err != nil || buyer == nil {
			return 0, errors.New("buyer not found")
		}
		origBuyer = buyer.Clone()
		basicCurr := domainchar.BasicCurrencyMoney
		if a.CurrencyType == domainauction.AuctionTypeGold {
			basicCurr = domainchar.BasicCurrencyGold
		}
		if _, err := buyer.DeductBasicCurrency(basicCurr, price); err != nil {
			return 0, err
		}
		if err := s.charRepo.Update(ctx, buyer); err != nil {
			return 0, err
		}
		buyerUpdated = true
		buyerSnapshot = buyer
		return domainauction.StatusSold, nil
	})
	if err != nil {
		if buyerUpdated && origBuyer != nil {
			_ = s.charRepo.Update(ctx, origBuyer)
		}
		return nil, err
	}
	if locked == nil {
		if buyerUpdated && origBuyer != nil {
			_ = s.charRepo.Update(ctx, origBuyer)
		}
		return nil, errors.New("auction not found or already sold")
	}
	s.version.Add(1)

	price := locked.BuyoutPrice
	if price <= 0 {
		price = locked.StartPrice
	}
	netProceeds := price - (price * 5 / 100)
	if netProceeds < 1 && price > 0 {
		netProceeds = price
	}

	cleanProps, meta := domainitem.ExtractTransferMeta(locked.ItemProperties)
	var granted *domainitem.Item
	if s.itemService != nil {
		itemType := s.resolveItemType(locked.TemplateID)
		if meta.HasItemType {
			itemType = meta.ItemType
		}
		spec := appitem.TransferredItemSpec{
			TemplateID:    locked.TemplateID,
			ItemType:      itemType,
			StackCount:    locked.StackCount,
			IsBound:       false,
			ColorCode:     meta.ColorCode,
			StarLevel:     meta.StarLevel,
			EnchantLevel:  meta.EnchantLevel,
			Durability:    meta.Durability,
			MaxDurability: meta.MaxDurability,
			Properties:    cleanProps,
		}
		it, addErr := s.itemService.GrantTransferredItem(ctx, buyerID, spec)
		if addErr == nil && it != nil {
			granted = it
		}
	}
	if granted == nil && s.mailService != nil {
		buyerMailAtt := []domainmail.Attachment{{
			SlotIndex:  0,
			TemplateID: locked.TemplateID,
			StackCount: locked.StackCount,
			IsBound:    false,
			Properties: domainitem.StripWantsOnly(locked.ItemProperties),
		}}
		if _, mailErr := s.mailService.SendSystemMail(ctx, buyerID, "Mua đấu giá thành công", "Túi đầy hoặc chuyển qua thư: vật phẩm đấu giá bạn đã mua.", 0, 0, buyerMailAtt); mailErr != nil {
			if _, retryErr := s.mailService.SendSystemMail(ctx, buyerID, "Mua đấu giá thành công", "Túi đầy hoặc chuyển qua thư: vật phẩm đấu giá bạn đã mua.", 0, 0, buyerMailAtt); retryErr != nil {
				s.logger.Error("Failed to deliver buyout item via bag or mail",
					zap.Int64("auction_id", auctionID),
					zap.Int64("buyer_id", buyerID),
					zap.Error(retryErr))
			}
		}
	}

	if s.mailService != nil {
		var moneyProceeds int64
		var goldProceeds int
		if locked.CurrencyType == domainauction.AuctionTypeGold {
			goldProceeds = int(netProceeds)
		} else {
			moneyProceeds = netProceeds
		}
		if _, mailErr := s.mailService.SendSystemMail(ctx, locked.SellerID, "Bán đấu giá thành công", "Vật phẩm đấu giá đã bán (đã trừ 5% phí sàn).", moneyProceeds, goldProceeds, nil); mailErr != nil {
			if _, retryErr := s.mailService.SendSystemMail(ctx, locked.SellerID, "Bán đấu giá thành công", "Vật phẩm đấu giá đã bán (đã trừ 5% phí sàn).", moneyProceeds, goldProceeds, nil); retryErr != nil {
				s.logger.Error("Failed to send auction seller proceeds mail",
					zap.Int64("auction_id", auctionID),
					zap.Int64("seller_id", locked.SellerID),
					zap.Int64("money_proceeds", moneyProceeds),
					zap.Int("gold_proceeds", goldProceeds),
					zap.Error(retryErr))
			}
		}
	}

	return &BuyoutResult{
		Auction:     locked,
		Buyer:       buyerSnapshot,
		GrantedItem: granted,
	}, nil
}
