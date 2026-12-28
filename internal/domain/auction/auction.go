// Domain models and repository contract for the player auction house subsystem.
package auction

import (
	"context"
	"time"
)

const (
	StatusActive    = 0
	StatusSold      = 1
	StatusCancelled = 2
	StatusExpired   = 3

	AuctionTypeMoney    = 1
	AuctionTypeGold     = 2
	AuctionTypeExchange = 3
)

type Auction struct {
	ID             int64
	SellerID       int64
	SellerName     string
	TemplateID     int
	StackCount     int
	ItemProperties map[string]interface{}
	StartPrice     int64
	BuyoutPrice    int64
	CurrentBid     int64
	CurrencyType   int
	BidderID       int64
	BidderName     string
	BidCount       int
	CreatedAt      time.Time
	ExpiresAt      time.Time
	Status         int
}

type SearchFilter struct {
	Kind      int
	Type      int
	LevelLow  int
	LevelHigh int
	Name      string
	Exchange  int
	SellerID  int64
}

type CreateRequest struct {
	AuctionType int
	SlotID      int64
	PetID       int64
	Type        int
	TemplateID  int
	StackNum    int
	NowMoney    int64
	MaxMoney    int64
	NowGold     int64
	MaxGold     int64
	DurationHrs int
	Wants       []interface{}
}

type PlaceBidParams struct {
	AuctionID          int64
	BidderID           int64
	BidAmount          int64
	ExpectedPrevBid    int64
	ExpectedPrevBidder int64
	RefundTitle        string
	RefundContent      string
}

type PlaceBidResult struct {
	OK            bool
	RejectCode    string
	NewCurrentBid int64
	NewBidderID   int64
	NewBidCount   int
	PrevBidderID  int64
	PrevBidAmount int64
	RefundMailID  int64
}

type SettleParams struct {
	AuctionID          int64
	Mode               string
	ActorID            int64
	ExpectedPrevBidder int64
	ExpectedPrevBid    int64
	DeliverItemByMail  bool
	ItemTitle          string
	ItemContent        string
	SellerTitle        string
	SellerContent      string
	RefundTitle        string
	RefundContent      string
}

type SettleResult struct {
	OK            bool
	RejectCode    string
	NewStatus     int
	FinalPrice    int64
	NetProceeds   int64
	WinnerID      int64
	SellerID      int64
	PrevBidderID  int64
	PrevBidAmount int64
	ItemMailID    int64
	SellerMailID  int64
	RefundMailID  int64
}

type Repository interface {
	ListActive(ctx context.Context, limit int) ([]*Auction, error)
	ListActiveBySeller(ctx context.Context, sellerID int64) ([]*Auction, error)
	GetActiveByID(ctx context.Context, auctionID int64) (*Auction, error)
	GetByID(ctx context.Context, auctionID int64) (*Auction, error)
	ListExpiredActiveIDs(ctx context.Context, limit int) ([]int64, error)
	GetCharacterNames(ctx context.Context, ids []int64) (map[int64]string, error)
	Create(ctx context.Context, a *Auction) (int64, error)
	ExecuteLocked(ctx context.Context, auctionID int64, fn func(locked *Auction) (newStatus int, err error)) (*Auction, error)
	PlaceBid(ctx context.Context, p PlaceBidParams) (*PlaceBidResult, error)
	Settle(ctx context.Context, p SettleParams) (*SettleResult, error)
}
