// Unit tests for mini-game RTMP handlers verifying all 52 RPC registrations and safe dispatches.
package minigame

import (
	"testing"

	appminigame "mcgame-server/internal/application/minigame"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestMinigameHandlersRegistrationAndDispatch(t *testing.T) {
	dispatcher := rtmp.NewRPCDispatcher(zap.NewNop())
	svc := appminigame.NewService(nil, nil, nil, nil, nil, zap.NewNop())
	h := NewHandler(svc, nil)
	h.RegisterHandlers(dispatcher)

	methods := []string{
		"getDuiduipengGameInfo", "buyTimesDuiduipengGame", "checkMatchDuiduipengGame", "minusDuiduipengGame", "getDuiduipengGameAward",
		"getSudokuGameInfo", "buyTimesSudokuGame", "moveTileSudokuGame", "getSudokuGameAward",
		"addSmallGameTime", "getSmallGameAward", "getSmallGameStepAward", "saveSmallGame",
		"horseCrash", "horseRaceGo", "horseRaceGetAward", "horseRaceGetRankAward",
		"monopolyGo", "monopolyBoxAward", "monopolyStartAward",
		"diabetesBuy", "diaBetesGetAward", "diabetesGetRankAward", "diabetesMoveBox", "diabetesRefresh", "summerGameDiabetes",
		"wastelandChangeBox", "wastelandGetAward", "wastelandGetRankAward", "wastelandSetBox", "summerGameWasteland",
		"xcdsDiabetesBuy", "xcdsEndThisRound", "XCDSGetAward", "XCDSMoveBox", "XCDSOpenShop", "XCDSRefresh", "XCDSStartNewRound",
		"tripleTownEnter", "tripleTownChangeTurn", "tripleTownSyncTrunInfo", "tripleTownTakeAward", "hulaEntraHole",
		"getQuestionList", "selAnswer", "subAnswer", "submitQuestion", "subQuestionApply", "dropQuestion", "answerMQDT", "completeMQDT",
		"initCardPlayPanel", "startGame", "changeCard", "getCardAward", "addPlayTime",
	}

	conn := rtmp.NewConnection(9, nil, dispatcher, zap.NewNop())
	for _, m := range methods {
		if _, err := dispatcher.Dispatch(conn, m, nil); err != nil {
			t.Fatalf("Dispatch(%q) failed: %v", m, err)
		}
	}
}
