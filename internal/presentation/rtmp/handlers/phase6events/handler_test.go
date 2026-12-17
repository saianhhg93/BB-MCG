// Unit tests verifying all 81 Phase 6C phase6events RPC handler registrations and dispatches.
package phase6events

import (
	"testing"

	appp6 "mcgame-server/internal/application/phase6events"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestPhase6EventsHandlersRegistrationAndDispatch(t *testing.T) {
	d := rtmp.NewRPCDispatcher(zap.NewNop())
	svc := appp6.NewService(nil, nil, nil, nil, nil, zap.NewNop())
	h := NewHandler(svc)
	h.RegisterHandlers(d)

	methods := []string{
		"buyWaWaGameCoin", "playWaWaGame", "exchangeWaWaItem", "getWaWaAward", "resetWaWaGameItem", "getLimitData",
		"initAnniTablePanelData", "playAnniTurnTable", "getAnniTurnTableAward", "getCardAward", "getLoginAward", "checkLuckyTime",
		"buyJuHuaSuanAll", "buyJuHuaSuanOne", "getJuHuaSuanOne", "buyManagePlan", "takeManagePlanAward",
		"buyManJiuJianItem", "buyManJiuJianSpecialItem", "playManJiuJianTurnTableAll", "playManJiuJianTurnTableOne",
		"buyMonthWelfareItem", "gainMonthlyWelfare", "getAllMonthWelfareItem", "getMonthWelfareBag", "getMonthWelfareZK",
		"getSingleMonthWelfareItem", "monthWelfareBagSort", "playMonthWelfareTurnTableAll", "playMonthWelfareTurnTableOne",
		"buyRebateEverydayItem", "getRebateEveryday", "exchangeMoJinChip", "exchangeMoJinChipGroup", "getMoJinLuckyBox",
		"getAllGrouponGift", "getGrouponMoney", "addQxWish", "checkEmptyBagNumWhenQxWish", "getQxWishes", "getVDAYWishes",
		"activeMYTCItem", "buyMYyanliao", "updateMYTCItem",
		"buyTXKCEXP", "openTXKCAdvanceCourse", "openTXKCShop", "takeTXKCAdvanAward", "takeTXKCDailyQuest", "takeTXKCFreeAward", "TXKCGetProgressEXP",
		"getMCZDConf", "updateMCZDConf", "startFightMCZD", "replayMCZDFight", "MCZDAddMoreTime",
		"takeConsumeAward", "takeStageConsumeAward", "takeFeastGift", "takeActRankAward", "takeSectionAward", "getActAwardInfo",
		"getGameGift", "getRedEnvelope", "getReturnGift", "getReturnReward", "getStoneToGoldAward",
		"freshCharTreasureBowl", "initTreasureBowlMsgArr", "initTreasureBowlWithList",
		"extractCardActivityExtract", "extractCardActivityGetAward", "playHappyFrontLine", "initPPCHESData", "getPPCHESItem",
		"addDragonBallNum", "onAddNeedDragonBall", "addPlayTime",
		"getDailyOnlineAct", "getActivityInfo", "product",
		"getASIInfo", "ASISignIn", "ASIReSignIn", "getASIBigAward",
	}

	conn := rtmp.NewConnection(12, nil, d, zap.NewNop())
	for _, m := range methods {
		if _, err := d.Dispatch(conn, m, nil); err != nil {
			t.Fatalf("Dispatch(%q) failed: %v", m, err)
		}
	}
}
