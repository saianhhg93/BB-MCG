// RTMP handler registry and shared helpers for Phase 6C events, welfare, and stub replacements (81 RPCs).
package phase6events

import (
	"context"
	"strconv"
	"strings"

	appp6 "mcgame-server/internal/application/phase6events"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

type characterLoader interface {
	GetByID(ctx context.Context, characterID int64) (*domainchar.Character, error)
}

type Handler struct {
	service     *appp6.Service
	itemService rtmputils.StatRefreshService
	chars       characterLoader
}

func NewHandler(service *appp6.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) SetItemService(svc rtmputils.StatRefreshService) {
	h.itemService = svc
}

func (h *Handler) SetCharacterService(loader characterLoader) {
	h.chars = loader
}

func (h *Handler) pushStatRefresh(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.itemService == nil || h.chars == nil {
		return
	}
	char, err := h.chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
	rtmputils.SendInitViewProp(ctx, h.itemService, char)
}

func (h *Handler) RegisterHandlers(d *rtmp.RPCDispatcher) {
	d.Register("buyWaWaGameCoin", h.BuyWaWaGameCoin)
	d.Register("playWaWaGame", h.PlayWaWaGame)
	d.Register("exchangeWaWaItem", h.ExchangeWaWaItem)
	d.Register("getWaWaAward", h.GetWaWaAward)
	d.Register("resetWaWaGameItem", h.ResetWaWaGameItem)
	d.Register("getLimitData", h.GetLimitData)
	d.Register("initAnniTablePanelData", h.InitAnniTablePanelData)
	d.Register("playAnniTurnTable", h.PlayAnniTurnTable)
	d.Register("getAnniTurnTableAward", h.GetAnniTurnTableAward)
	d.Register("getLoginAward", h.GetLoginAward)
	d.Register("checkLuckyTime", h.CheckLuckyTime)

	d.Register("buyJuHuaSuanAll", h.BuyJuHuaSuanAll)
	d.Register("buyJuHuaSuanOne", h.BuyJuHuaSuanOne)
	d.Register("getJuHuaSuanOne", h.GetJuHuaSuanOne)
	d.Register("getManagePlanInfo", h.GetManagePlanInfo)
	d.Register("getFirstAward", h.GetFirstAward)
	d.Register("buyManagePlan", h.BuyManagePlan)
	d.Register("takeManagePlanAward", h.TakeManagePlanAward)
	d.Register("buyManJiuJianItem", h.BuyManJiuJianItem)
	d.Register("buyManJiuJianSpecialItem", h.BuyManJiuJianSpecialItem)
	d.Register("playManJiuJianTurnTableAll", h.PlayManJiuJianTurnTableAll)
	d.Register("playManJiuJianTurnTableOne", h.PlayManJiuJianTurnTableOne)

	d.Register("buyMonthWelfareItem", h.BuyMonthWelfareItem)
	d.Register("gainMonthlyWelfare", h.GainMonthlyWelfare)
	d.Register("getAllMonthWelfareItem", h.GetAllMonthWelfareItem)
	d.Register("getMonthWelfareBag", h.GetMonthWelfareBag)
	d.Register("getMonthWelfareZK", h.GetMonthWelfareZK)
	d.Register("getSingleMonthWelfareItem", h.GetSingleMonthWelfareItem)
	d.Register("monthWelfareBagSort", h.MonthWelfareBagSort)
	d.Register("playMonthWelfareTurnTableAll", h.PlayMonthWelfareTurnTableAll)
	d.Register("playMonthWelfareTurnTableOne", h.PlayMonthWelfareTurnTableOne)

	d.Register("buyRebateEverydayItem", h.BuyRebateEverydayItem)
	d.Register("getRebateEveryday", h.GetRebateEveryday)
	d.Register("exchangeMoJinChip", h.ExchangeMoJinChip)
	d.Register("exchangeMoJinChipGroup", h.ExchangeMoJinChipGroup)
	d.Register("getMoJinLuckyBox", h.GetMoJinLuckyBox)
	d.Register("buyGroupon", h.BuyGroupon)
	d.Register("getAllGrouponGift", h.GetAllGrouponGift)
	d.Register("getGrouponMoney", h.GetGrouponMoney)
	d.Register("addQxWish", h.AddQxWish)
	d.Register("checkEmptyBagNumWhenQxWish", h.CheckEmptyBagNumWhenQxWish)
	d.Register("getQxWishes", h.GetQxWishes)
	d.Register("getVDAYWishes", h.GetVDAYWishes)

	d.Register("getMYTCDataView", h.GetMYTCDataView)
	d.Register("activeMYTCItem", h.ActiveMYTCItem)
	d.Register("buyMYyanliao", h.BuyMYYanLiao)
	d.Register("updateMYTCItem", h.UpdateMYTCItem)
	d.Register("getTXKCData", h.GetTXKCData)
	d.Register("buyTXKCEXP", h.BuyTXKCEXP)
	d.Register("openTXKCAdvanceCourse", h.OpenTXKCAdvanceCourse)
	d.Register("openTXKCShop", h.OpenTXKCShop)
	d.Register("takeTXKCAdvanAward", h.TakeTXKCAdvanAward)
	d.Register("takeTXKCDailyQuest", h.TakeTXKCDailyQuest)
	d.Register("takeTXKCFreeAward", h.TakeTXKCFreeAward)
	d.Register("TXKCGetProgressEXP", h.TXKCGetProgressEXP)
	d.Register("getMCZDData", h.GetMCZDData)
	d.Register("getMCZDConf", h.GetMCZDConf)
	d.Register("updateMCZDConf", h.UpdateMCZDConf)
	d.Register("startFightMCZD", h.StartFightMCZD)
	d.Register("replayMCZDFight", h.ReplayMCZDFight)
	d.Register("MCZDAddMoreTime", h.MCZDAddMoreTime)

	d.Register("takeConsumeAward", h.TakeConsumeAward)
	d.Register("takeStageConsumeAward", h.TakeStageConsumeAward)
	d.Register("takeFeastGift", h.TakeFeastGift)
	d.Register("takeActRankAward", h.TakeActRankAward)
	d.Register("takeSectionAward", h.TakeSectionAward)
	d.Register("getActAwardInfo", h.GetActAwardInfo)
	d.Register("getGameGift", h.GetGameGift)
	d.Register("getRedEnvelope", h.GetRedEnvelope)
	d.Register("getReturnGift", h.GetReturnGift)
	d.Register("getReturnReward", h.GetReturnReward)
	d.Register("getStoneToGoldAward", h.GetStoneToGoldAward)
	d.Register("buyTreasureBowl", h.BuyTreasureBowl)
	d.Register("freshCharTreasureBowl", h.FreshCharTreasureBowl)
	d.Register("initTreasureBowlMsgArr", h.InitTreasureBowlMsgArr)
	d.Register("initTreasureBowlWithList", h.InitTreasureBowlWithList)
	d.Register("extractCardActivityExtract", h.ExtractCardActivityExtract)
	d.Register("extractCardActivityGetAward", h.ExtractCardActivityGetAward)
	d.Register("playHappyFrontLine", h.PlayHappyFrontLine)
	d.Register("initPPCHESData", h.InitPPCHESData)
	d.Register("getPPCHESItem", h.GetPPCHESItem)
	d.Register("addDragonBallNum", h.AddDragonBallNum)
	d.Register("onAddNeedDragonBall", h.OnAddNeedDragonBall)

	d.Register("getDailyOnlineAct", h.GetDailyOnlineAct)
	d.Register("getActivityInfo", h.GetActivityInfo)
	d.Register("product", h.Product)

	d.Register("getASIInfo", h.GetASIInfo)
	d.Register("ASISignIn", h.ASISignIn)
	d.Register("ASIReSignIn", h.ASIReSignIn)
	d.Register("getASIBigAward", h.GetASIBigAward)
	h.registerPanelInitHandlers(d)
	h.registerWorldCupHandlers(d)
}

func charIDFromCtx(ctx *rtmp.RPCContext) (int64, bool) {
	if ctx == nil || ctx.Connection == nil {
		return 0, false
	}
	id := ctx.Connection.GetCharacterID()
	return id, id > 0
}

func sendCharUPP(ctx *rtmp.RPCContext, c *domainchar.Character) {
	if ctx == nil || ctx.Connection == nil || c == nil {
		return
	}
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
		"gold":      c.Gold,
		"goldBind":  c.GoldBind,
		"moneyBind": c.MoneyBind,
		"exp":       c.CumulativeExpCapped(),
	})
}

func parseIntArg(v interface{}) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(t))
		return n
	default:
		return 0
	}
}

func parseInt64Arg(v interface{}) int64 {
	switch t := v.(type) {
	case int:
		return int64(t)
	case int64:
		return t
	case float64:
		return int64(t)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(t), 10, 64)
		return n
	default:
		return 0
	}
}

func parseBoolArg(v interface{}) bool {
	b, _ := v.(bool)
	return b
}

func parseStringArg(v interface{}) string {
	s, _ := v.(string)
	return s
}
