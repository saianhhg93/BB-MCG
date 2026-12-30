// Shop handler core: dependency wiring and registration.
package shop

import (
	"context"

	appquest "mcgame-server/internal/application/quest"
	appshop "mcgame-server/internal/application/shop"
	domainauth "mcgame-server/internal/domain/auth"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
	questhandler "mcgame-server/internal/presentation/rtmp/handlers/quest"

	"go.uber.org/zap"
)

type Handler struct {
	logger       *zap.Logger
	shopService  appshop.ShopService
	questService *appquest.Service
	questNotify  *questhandler.QuestNotifyHelper
	accountRepo  domainauth.AccountRepository
	gameData     *gamedata.Manager
	wingItems    WingGrowthCounter
	treasure     TreasureOffers
}

type WingGrowthCounter interface {
	WingGrowthItemNums(ctx context.Context, charID int64) (int, int)
}

type TreasureOffers interface {
	TreasureOffer(idx int) (itemID int, gold int64, ok bool)
}

func (h *Handler) SetTreasureOffers(offers TreasureOffers) {
	h.treasure = offers
}

func (h *Handler) SetWingGrowthCounter(counter WingGrowthCounter) {
	h.wingItems = counter
}

func NewHandler(logger *zap.Logger, shopService appshop.ShopService) *Handler {
	return &Handler{
		logger:      logger,
		shopService: shopService,
	}
}

func (h *Handler) SetQuestService(qs *appquest.Service) {
	h.questService = qs
}

func (h *Handler) SetQuestNotifyHelper(qnh *questhandler.QuestNotifyHelper) {
	h.questNotify = qnh
}

func (h *Handler) SetAccountRepository(accountRepo domainauth.AccountRepository) {
	h.accountRepo = accountRepo
}

func (h *Handler) SetGameDataManager(gd *gamedata.Manager) {
	h.gameData = gd
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getShopConfig", h.GetShopConfig)
	dispatcher.Register("getVipShopConfig", h.GetVipShopConfig)
	dispatcher.Register("getVipShopCharConfig", h.GetVipShopCharConfig)
	dispatcher.Register("getLimitShopConfig", h.GetLimitShopConfig)
	dispatcher.Register("getRemainShopConfig", h.GetRemainShopConfig)
	dispatcher.Register("buyAmountItemClient", h.BuyAmountItemClient)
	dispatcher.Register("buyItemClient", h.BuyItemClient)
	dispatcher.Register("buyWorldCupItem", h.BuyWorldCupItem)
	dispatcher.Register("buyVipShopItem", h.BuyVipShopItem)
	dispatcher.Register("buySystemItemClient", h.BuySystemItemClient)
	dispatcher.Register("sellItem", h.SellItem)
	dispatcher.Register("exchangeItem", h.ExchangeItem)
	dispatcher.Register("shopClosePanel", h.ShopClosePanel)
	dispatcher.Register("unlockMoney", h.UnlockMoney)
	dispatcher.Register("updateLimit", h.UpdateLimit)
	dispatcher.Register("getShopAwardStr", h.GetShopAwardStr)
	dispatcher.Register("changeMoneyType", h.ChangeMoneyType)
	dispatcher.Register("buySystemItemMulti", h.BuySystemItemMulti)
	dispatcher.Register("openShopDirect", h.OpenShopDirect)
	dispatcher.Register("clickShop", h.ClickShop)
	dispatcher.Register("getLimitTimeShop", h.GetLimitTimeShop)
	dispatcher.Register("buyLimitTimeItem", h.BuyLimitTimeItem)
	dispatcher.Register("buyTreasureItemSer", h.BuyTreasureItemSer)
	dispatcher.Register("buyCritItem", h.BuyCritItem)
	dispatcher.Register("exchangeAwardToGoldBind", h.ExchangeAwardToGoldBind)
	dispatcher.Register("pmCertExchange", h.PMCertExchange)
	dispatcher.Register("pmJewelExchage", h.PMJewelExchage)
}

func (h *Handler) checkQuestUpdates(ctx *rtmp.RPCContext, characterID int64) {
	if h.questNotify != nil {
		h.questNotify.PushCollectQuestNpcStates(ctx, characterID)
	}
}
