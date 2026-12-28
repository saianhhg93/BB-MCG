// Application service for auction search, seller listings, and synthetic active item lookups.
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
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type PlayerPersister interface {
	SavePlayer(ctx context.Context, charID int64) error
}

type UserError struct {
	Code    string
	Message string
}

func (e *UserError) Error() string {
	return e.Message
}

func UserMessage(err error) string {
	var ue *UserError
	if errors.As(err, &ue) && ue.Message != "" {
		return ue.Message
	}
	return "Thao tác đấu giá thất bại, vui lòng thử lại."
}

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

type BidResult struct {
	Row    *ListedRow
	Bidder *domainchar.Character
}

type BuyoutResult struct {
	Auction         *domainauction.Auction
	Buyer           *domainchar.Character
	GrantedItem     *domainitem.Item
	DeliveredByMail bool
}

type Service struct {
	repo         domainauction.Repository
	charRepo     domainchar.Repository
	itemService  *appitem.Service
	mailService  *appmail.Service
	gameData     *gamedata.Manager
	persister    PlayerPersister
	logger       *zap.Logger
	recheckDelay time.Duration
	version      atomic.Int64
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

func (s *Service) SetPlayerPersister(p PlayerPersister) {
	s.persister = p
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
