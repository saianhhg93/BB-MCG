// Regression tests for FIX_28 WebSocket _result suppression on 11 new P1 notify RPCs vs Responders.
package rtmp

import "testing"

func TestShouldSuppressWSResult_FIX28P1RPCs(t *testing.T) {
	wsSession := &SessionContext{Protocol: "ws"}
	notifyOnly := []string{
		"changeRing",
		"dotaGetLossAward",
		"dotaGetRankAward",
		"dotaGetWinAward",
		"getCrossContentionMyState",
		"getCrossContentionServerState",
		"hulaAskBattle",
		"hulaChangeColor",
		"hulaNpcAward",
		"tripleTownNpcBattle",
		"tripleTownNpcSwap",
	}
	for _, m := range notifyOnly {
		if !shouldSuppressWSResult(wsSession, m) {
			t.Fatalf("expected notify-only %q suppressed on WS", m)
		}
	}

	responders := []string{
		"getGuildWarRank",
		"getJXHDList",
		"getJXHDAward",
		"initPlayerWaWaData",
		"initManJiuJianPanelData",
		"initHappyFrontLineData",
		"teamCrossPKBetOne",
		"teamCrossPKGetTeamBetData",
		"teamCrossPKBetGetBasicAward",
		"teamCrossPKBetGetFinalAward",
	}
	for _, m := range responders {
		if shouldSuppressWSResult(wsSession, m) {
			t.Fatalf("expected Responder %q NOT suppressed on WS", m)
		}
	}
}
