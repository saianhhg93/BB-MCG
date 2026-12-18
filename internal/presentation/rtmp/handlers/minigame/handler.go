// Mini-game RTMP handler registration and shared helpers (52 RPCs).
package minigame

import (
	"context"

	appminigame "mcgame-server/internal/application/minigame"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

type DailyTaskRecorder interface {
	RecordTask(ctx context.Context, charID int64, taskID string, countDelta int) error
}

type Handler struct {
	service          *appminigame.Service
	sceneManager     *rtmp.SceneManager
	transporter      rtmputils.SceneTransporter
	dailyActRecorder DailyTaskRecorder
}

func NewHandler(service *appminigame.Service, sceneManager *rtmp.SceneManager) *Handler {
	return &Handler{service: service, sceneManager: sceneManager}
}

func (h *Handler) SetSceneTransporter(t rtmputils.SceneTransporter) {
	h.transporter = t
}

func (h *Handler) SetDailyActRecorder(r DailyTaskRecorder) {
	h.dailyActRecorder = r
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getDuiduipengGameInfo", h.GetDuiduipengGameInfo)
	dispatcher.Register("buyTimesDuiduipengGame", h.BuyTimesDuiduipengGame)
	dispatcher.Register("checkMatchDuiduipengGame", h.CheckMatchDuiduipengGame)
	dispatcher.Register("minusDuiduipengGame", h.MinusDuiduipengGame)
	dispatcher.Register("getDuiduipengGameAward", h.GetDuiduipengGameAward)

	dispatcher.Register("getSudokuGameInfo", h.GetSudokuGameInfo)
	dispatcher.Register("buyTimesSudokuGame", h.BuyTimesSudokuGame)
	dispatcher.Register("moveTileSudokuGame", h.MoveTileSudokuGame)
	dispatcher.Register("getSudokuGameAward", h.GetSudokuGameAward)

	dispatcher.Register("addSmallGameTime", h.AddSmallGameTime)
	dispatcher.Register("getSmallGameAward", h.GetSmallGameAward)
	dispatcher.Register("getSmallGameStepAward", h.GetSmallGameStepAward)
	dispatcher.Register("saveSmallGame", h.SaveSmallGame)

	dispatcher.Register("horseCrash", h.HorseCrash)
	dispatcher.Register("horseRaceGo", h.HorseRaceGo)
	dispatcher.Register("horseRaceGetAward", h.HorseRaceGetAward)
	dispatcher.Register("horseRaceGetRankAward", h.HorseRaceGetRankAward)

	dispatcher.Register("monopolyGo", h.MonopolyGo)
	dispatcher.Register("monopolyBoxAward", h.MonopolyBoxAward)
	dispatcher.Register("monopolyStartAward", h.MonopolyStartAward)

	dispatcher.Register("diabetesBuy", h.DiabetesBuy)
	dispatcher.Register("diaBetesGetAward", h.DiaBetesGetAward)
	dispatcher.Register("diabetesGetRankAward", h.DiabetesGetRankAward)
	dispatcher.Register("diabetesMoveBox", h.DiabetesMoveBox)
	dispatcher.Register("diabetesRefresh", h.DiabetesRefresh)
	dispatcher.Register("summerGameDiabetes", h.SummerGameDiabetes)

	dispatcher.Register("wastelandChangeBox", h.WastelandChangeBox)
	dispatcher.Register("wastelandGetAward", h.WastelandGetAward)
	dispatcher.Register("wastelandGetRankAward", h.WastelandGetRankAward)
	dispatcher.Register("wastelandSetBox", h.WastelandSetBox)
	dispatcher.Register("summerGameWasteland", h.SummerGameWasteland)

	dispatcher.Register("getXCDSData", h.GetXCDSData)
	dispatcher.Register("XCDSGetRank", h.XCDSGetRank)
	dispatcher.Register("xcdsDiabetesBuy", h.XCDSDiabetesBuy)
	dispatcher.Register("xcdsEndThisRound", h.XCDSEndThisRound)
	dispatcher.Register("XCDSGetAward", h.XCDSGetAward)
	dispatcher.Register("XCDSMoveBox", h.XCDSMoveBox)
	dispatcher.Register("XCDSOpenShop", h.XCDSOpenShop)
	dispatcher.Register("XCDSRefresh", h.XCDSRefresh)
	dispatcher.Register("XCDSStartNewRound", h.XCDSStartNewRound)

	dispatcher.Register("tripleTownEnter", h.TripleTownEnter)
	dispatcher.Register("tripleTownChangeTurn", h.TripleTownChangeTurn)
	dispatcher.Register("tripleTownSyncTrunInfo", h.TripleTownSyncTrunInfo)
	dispatcher.Register("tripleTownTakeAward", h.TripleTownTakeAward)
	dispatcher.Register("tripleTownNpcBattle", h.TripleTownNpcBattle)
	dispatcher.Register("tripleTownNpcSwap", h.TripleTownNpcSwap)
	dispatcher.Register("hulaEntraHole", h.HulaEntraHole)
	dispatcher.Register("hulaAskBattle", h.HulaAskBattle)
	dispatcher.Register("hulaChangeColor", h.HulaChangeColor)
	dispatcher.Register("hulaNpcAward", h.HulaNpcAward)

	dispatcher.Register("getQuestionList", h.GetQuestionList)
	dispatcher.Register("selAnswer", h.SelAnswer)
	dispatcher.Register("subAnswer", h.SubAnswer)
	dispatcher.Register("submitQuestion", h.SubmitQuestion)
	dispatcher.Register("subQuestionApply", h.SubQuestionApply)
	dispatcher.Register("dropQuestion", h.DropQuestion)
	dispatcher.Register("answerMQDT", h.AnswerMQDT)
	dispatcher.Register("completeMQDT", h.CompleteMQDT)
	dispatcher.Register("initCardPlayPanel", h.InitCardPlayPanel)
	dispatcher.Register("startGame", h.StartGame)
	dispatcher.Register("changeCard", h.ChangeCard)
	dispatcher.Register("getCardAward", h.GetCardAward)
	dispatcher.Register("addPlayTime", h.AddPlayTime)
	h.registerPanelHandlers(dispatcher)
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
	case float32:
		return int(t)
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
	case float32:
		return int64(t)
	default:
		return 0
	}
}

func parseBoolArg(v interface{}) bool {
	switch t := v.(type) {
	case bool:
		return t
	case int:
		return t != 0
	case float64:
		return t != 0
	default:
		return false
	}
}

func parseStringArg(v interface{}) string {
	s, _ := v.(string)
	return s
}
