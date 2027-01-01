// Types and contracts for campaign and legacy giftcode redemption.
package giftcode

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
)

const (
	ReasonOK                 = "ok"
	ReasonNotFound           = "not_found"
	ReasonInactive           = "inactive"
	ReasonNotStarted         = "not_started"
	ReasonExpired            = "expired"
	ReasonAlreadyRedeemed    = "already_redeemed"
	ReasonPlayerLimitReached = "player_limit_reached"
	ReasonExhausted          = "exhausted"
)

type RewardRow struct {
	RewardType string                 `json:"reward_type"`
	Amount     int64                  `json:"amount"`
	Payload    map[string]interface{} `json:"payload"`
}

type CampaignPreview struct {
	OK         bool
	Reason     string
	CampaignID int64
	CodeID     int64
	Rewards    []RewardRow
}

type CampaignRedeem struct {
	OK           bool
	Reason       string
	RedemptionID int64
	CampaignID   int64
	CodeID       int64
	Rewards      []RewardRow
}

type LegacyReward struct {
	OK        bool
	Reason    string
	MoneyBind int64
	GoldBind  int64
	ItemID    int
	ItemQty   int
}

type Repository interface {
	PreviewCampaignCode(ctx context.Context, code string, charID int64) (*CampaignPreview, error)
	RedeemCampaignCode(ctx context.Context, code string, charID int64) (*CampaignRedeem, error)
	RefundCampaignRedemption(ctx context.Context, redemptionID int64) (bool, error)
	PreviewLegacyCode(ctx context.Context, code string, charID int64) (*LegacyReward, error)
	RedeemLegacyCode(ctx context.Context, code string, charID int64) (*LegacyReward, error)
	RefundLegacyCode(ctx context.Context, code string, charID int64) (bool, error)
}

type CharacterStore interface {
	GetByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Save(ctx context.Context, char *domainchar.Character) error
}

type ItemService interface {
	LockCharacter(charID int64) func()
	EnsureBagCapacityForRewards(ctx context.Context, charID int64, specs []appitem.BagRewardSpec) error
	ResolveTable29ItemType(templateID int) (domainitem.ItemType, bool)
	GrantRewardItemStacks(ctx context.Context, charID int64, templateID int, itemType domainitem.ItemType, count int, isBound bool) ([]appitem.GrantedStack, error)
	RollbackGrantedStacks(ctx context.Context, charID int64, stacks []appitem.GrantedStack) error
	BuildClientItemDTO(it *domainitem.Item) map[string]interface{}
	NotifyItemCollected(ctx context.Context, charID int64, templateID int, count int)
}

type PlayerSaver interface {
	SavePlayer(ctx context.Context, charID int64) error
}

type TemplateLookup interface {
	GetEquipment(id int) *models.EquiptTemplateTemplate
	GetItem(id int) *models.ItemTemplateTemplate
}

type GuildContribSync interface {
	SyncMemberContributionDelta(ctx context.Context, charID int64, normalDelta, donateDelta int64, countInTotal bool) error
}

type CurrencyGrant struct {
	ClientKey string
	Label     string
	Delta     int64
	Total     float64
}

type ItemGrant struct {
	Item      *domainitem.Item
	DTO       map[string]interface{}
	TableType int
	AddedQty  int
	Name      string
	Kind      int
	ColorCode int
}

type RedeemResult struct {
	Code       string
	Message    string
	Character  *domainchar.Character
	Currencies []CurrencyGrant
	Items      []ItemGrant
	ExpGained  int64
	LeveledUp  bool
}

type RefusalError struct {
	Reason  string
	Message string
}

func (e *RefusalError) Error() string {
	return e.Message
}

func ReasonMessage(reason string) string {
	switch reason {
	case ReasonInactive:
		return "Mã quà tặng hiện chưa được kích hoạt hoặc đã đóng."
	case ReasonNotStarted:
		return "Mã quà tặng chưa đến thời gian sử dụng."
	case ReasonExpired:
		return "Mã quà tặng đã hết hạn sử dụng."
	case ReasonAlreadyRedeemed:
		return "Bạn đã sử dụng mã quà tặng này rồi."
	case ReasonPlayerLimitReached:
		return "Bạn đã đạt giới hạn số lần nhận thưởng của sự kiện này."
	case ReasonExhausted:
		return "Mã quà tặng đã hết lượt sử dụng."
	default:
		return "Mã quà tặng không tồn tại hoặc không hợp lệ."
	}
}
