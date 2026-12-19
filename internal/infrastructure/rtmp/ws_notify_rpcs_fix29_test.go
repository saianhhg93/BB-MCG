// Regression tests for FIX_29 WebSocket _result suppression on WorldCup notify RPCs vs Responders.
package rtmp

import "testing"

func TestShouldSuppressWSResult_FIX29P2RPCs(t *testing.T) {
	wsSession := &SessionContext{Protocol: "ws"}
	notifyOnly := []string{
		"addWorldCupPointByGold",
		"getWorldCupFreePoint",
		"getWorldCupRank",
		"initWorldCupPanelData",
		"updateCharWorldCupData",
		"updateCharWorldCupDataByGold",
	}
	for _, m := range notifyOnly {
		if !shouldSuppressWSResult(wsSession, m) {
			t.Fatalf("expected notify-only %q suppressed on WS", m)
		}
	}

	responders := []string{
		"getManagePlanInfo",
		"buyGroupon",
		"buyTreasureBowl",
		"getConsumeNoticeData",
		"getConsumeAwardList",
	}
	for _, m := range responders {
		if shouldSuppressWSResult(wsSession, m) {
			t.Fatalf("expected Responder %q NOT suppressed on WS", m)
		}
	}
}
