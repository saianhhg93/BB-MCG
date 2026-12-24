// ws_notify_rpcs_test.go verifies WebSocket _result suppression for H5 notify-only RPCs.
package rtmp

import (
	"context"
	"sync"
	"testing"

	"go.uber.org/zap"
	rtmpmsg "mcgame-server/pkg/rtmp/message"
)

type capturedResult struct {
	txID   int64
	result interface{}
}

type resultCaptureTransport struct {
	mu      sync.Mutex
	results []capturedResult
}

func (t *resultCaptureTransport) WriteCommand(ctx context.Context, method string, args []interface{}) error {
	return nil
}

func (t *resultCaptureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return nil
}

func (t *resultCaptureTransport) WriteResult(ctx context.Context, txID int64, result interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.results = append(t.results, capturedResult{txID: txID, result: result})
	return nil
}

func (t *resultCaptureTransport) WriteError(ctx context.Context, txID int64, err error) error {
	return nil
}

func (t *resultCaptureTransport) Kind() string {
	return "mock"
}

func (t *resultCaptureTransport) Close() error {
	return nil
}

func TestShouldSuppressWSResult_NotifyOnlyRPCs(t *testing.T) {
	wsSession := &SessionContext{Protocol: "ws"}
	notifyRPCs := []string{
		"battleRoundReady", "battleUpdateCmd", "battleEscaped", "battleReplayEnd",
		"cb", "cbom", "udcr", "udcp", "udcw",
		"sceneLogin", "sceneChange", "createChars", "createNpcs", "createBoss",
		"chooseCharactor", "getShopConfig", "getAstrologicData", "initViewImC",
		"getRepeatSysMsg", "useItem", "equipOn", "equipOff", "moveItem",
		"us", "upMedal", "mazeLeave", "preySoul", "resetTalentSlot", "upTalentStone",
	}
	for _, method := range notifyRPCs {
		if !shouldSuppressWSResult(wsSession, method) {
			t.Fatalf("expected shouldSuppressWSResult(ws, %q) = true", method)
		}
	}
}

func TestShouldSuppressWSResult_PreservesCalledAndDualModeRPCs(t *testing.T) {
	wsSession := &SessionContext{Protocol: "ws"}
	awaitedRPCs := []string{
		"autoTaskCompleteByGold", "battlePlayEnd", "getLoopQuestStartTime",
		"groupAdd", "groupInvite", "reliveUseItem", "setNpcState",
		"sureChangeBind", "sureChangeElement", "sureChangePrefix",
		"sureChangeSoul", "sureChangeWingBind", "sureChangeWingPrefix",
		"toSafe", "unlockMoney",
		"getLineInfo", "getASIInfo", "bloodBagInfo", "gdc", "gdd",
		"upTeacher",
		"proposalToSomeOne", "buySystemItemMulti", "getPetGuardData",
		"buySystemItemClient",
	}
	for _, method := range awaitedRPCs {
		if shouldSuppressWSResult(wsSession, method) {
			t.Fatalf("expected shouldSuppressWSResult(ws, %q) = false for awaited/dual-mode RPC", method)
		}
	}
}

func TestShouldSuppressWSResult_PreservesFlashAndNilSessions(t *testing.T) {
	methods := []string{
		"battleRoundReady", "battleUpdateCmd", "cbom", "sceneLogin",
		"us", "upMedal", "mazeLeave", "preySoul", "resetTalentSlot", "upTalentStone",
	}
	sessions := []*SessionContext{
		nil,
		{},
		{Protocol: "rtmp"},
		{Protocol: "rtmpe"},
	}
	for _, sess := range sessions {
		for _, method := range methods {
			if shouldSuppressWSResult(sess, method) {
				t.Fatalf("expected shouldSuppressWSResult(%+v, %q) = false", sess, method)
			}
		}
	}
}

func TestOnUnknownCommandMessage_WSResultSuppressionBehavior(t *testing.T) {
	dispatcher := NewRPCDispatcher(zap.NewNop())
	dispatcher.Register("battleRoundReady", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		return map[string]interface{}{"success": true}, nil
	})
	dispatcher.Register("battlePlayEnd", func(ctx *RPCContext, args []interface{}) (interface{}, error) {
		return map[string]interface{}{"success": true}, nil
	})

	newTestConn := func(protocol string) (*Connection, *resultCaptureTransport) {
		tr := &resultCaptureTransport{}
		conn := NewConnection(1, &mockConn{}, dispatcher, zap.NewNop())
		conn.SetTransport(tr)
		conn.mutex.Lock()
		conn.session.Protocol = protocol
		conn.mutex.Unlock()
		return conn, tr
	}

	wsConn, wsTr := newTestConn("ws")
	if err := wsConn.OnUnknownCommandMessage(0, &rtmpmsg.CommandMessage{
		CommandName:   "battleRoundReady",
		TransactionID: 122,
		DecodedArgs:   []interface{}{nil, float64(0)},
	}); err != nil {
		t.Fatalf("ws battleRoundReady error: %v", err)
	}
	if len(wsTr.results) != 0 {
		t.Fatalf("expected 0 _result writes for ws battleRoundReady, got %d", len(wsTr.results))
	}

	if err := wsConn.OnUnknownCommandMessage(0, &rtmpmsg.CommandMessage{
		CommandName:   "battlePlayEnd",
		TransactionID: 134,
		DecodedArgs:   []interface{}{nil},
	}); err != nil {
		t.Fatalf("ws battlePlayEnd error: %v", err)
	}
	if len(wsTr.results) != 1 || wsTr.results[0].txID != 134 {
		t.Fatalf("expected 1 _result write (txID=134) for ws battlePlayEnd, got %+v", wsTr.results)
	}

	rtmpConn, rtmpTr := newTestConn("rtmp")
	if err := rtmpConn.OnUnknownCommandMessage(0, &rtmpmsg.CommandMessage{
		CommandName:   "battleRoundReady",
		TransactionID: 122,
		DecodedArgs:   []interface{}{nil, float64(0)},
	}); err != nil {
		t.Fatalf("rtmp battleRoundReady error: %v", err)
	}
	if len(rtmpTr.results) != 1 || rtmpTr.results[0].txID != 122 {
		t.Fatalf("expected 1 _result write (txID=122) for rtmp battleRoundReady, got %+v", rtmpTr.results)
	}
}

func TestShouldSuppressWSResult_FIX24FlashAndH5Parity(t *testing.T) {
	wsSession := &SessionContext{Protocol: "ws"}
	awaitedFIX24 := []string{
		"initCardPlayPanel", "startGame", "changeCard", "getCardAward", "addPlayTime",
		"initPmData", "buyPm", "getVipShopConfig", "getVipShopCharConfig", "buyVipShopItem",
	}
	for _, method := range awaitedFIX24 {
		if shouldSuppressWSResult(wsSession, method) {
			t.Fatalf("expected shouldSuppressWSResult(ws, %q) = false for Responder RPC", method)
		}
	}

	notifyFIX24 := []string{
		"canEnterWbMap", "wbLeaveMap", "getAstrologicData",
		"takeActRankAward", "takeSectionAward", "doPmOperation",
	}
	for _, method := range notifyFIX24 {
		if !shouldSuppressWSResult(wsSession, method) {
			t.Fatalf("expected shouldSuppressWSResult(ws, %q) = true for Notify RPC", method)
		}
	}

	if shouldSuppressWSResult(wsSession, "initPRSPanel") {
		t.Fatalf("expected shouldSuppressWSResult(ws, initPRSPanel) = false for Responder RPC")
	}
	notifyFIX25PRS := []string{
		"addSoulTreeLvl", "activePRSShow", "activePRSShowSpe", "cancelPRSShow",
		"exchangePRSChip", "freePRSCollect", "goldPRSCollect", "goldPRSCollectThree",
		"movePRSChip", "replacePRSShow", "swapPRSChip", "swapPRSChipTimes", "updateActivePRSShow",
	}
	for _, method := range notifyFIX25PRS {
		if !shouldSuppressWSResult(wsSession, method) {
			t.Fatalf("expected shouldSuppressWSResult(ws, %q) = true for PRS Notify RPC", method)
		}
	}
}

func TestFix42PetRPCsNotifyVersusAwaitedOnWS(t *testing.T) {
	wsSession := &SessionContext{Protocol: "ws"}
	for _, method := range []string{
		"petArenaTicket", "petArenaTicketActivity", "petFightConf", "petFightResultActivity", "petArenaFight",
		"petArenaFightActivity", "addPetFightNum", "getPetRankAward", "getPetArenaData", "getPetArenaRank",
		"getPetArenaConf", "getPetConf", "replayPetFight", "challengeNextFloor", "savePPVEConf", "ppLevelUpPetIcon",
		"fillTalentStone",
	} {
		if !shouldSuppressWSResult(wsSession, method) {
			t.Errorf("%s is fire-and-forget on H5", method)
		}
	}
	for _, method := range []string{"clearArenaCD", "clearArenaCDActivity", "getLastPetArenaRank", "getLastPetArenaRankActivity", "ensurePetEat"} {
		if shouldSuppressWSResult(wsSession, method) {
			t.Errorf("%s waits for its result on H5", method)
		}
	}
}
