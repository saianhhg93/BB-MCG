// Rate-limit tests verifying spam protection for high-frequency Phase 1-6 RPCs.
package rtmp

import (
	"testing"

	"go.uber.org/zap"
)

func TestPhase1To6RateLimitsEnforced(t *testing.T) {
	d := NewRPCDispatcher(zap.NewNop())
	sensitive := []string{
		"sendMail", "takeMailAttachment", "buyAuction", "bidAuction", "sellAuction",
		"voiceMsgUpload", "sendGiftTo", "proposalToSomeOne", "flopCard", "flopDelBoss",
		"takeFlopRankAward", "fLotteryByClient", "lotteryByClient", "luckDrawByClient",
		"playWaWaGame", "exchangeWaWaItem", "playAnniTurnTable",
		"playManJiuJianTurnTableAll", "playMonthWelfareTurnTableAll",
		"mazeOpenBoxBatch", "diabetesMoveBox", "XCDSMoveBox",
	}
	for _, m := range sensitive {
		d.Register(m, func(_ *RPCContext, _ []interface{}) (interface{}, error) {
			return true, nil
		})
	}

	conn := NewConnection(101, nil, d, zap.NewNop())
	for _, m := range sensitive {
		if _, err := d.Dispatch(conn, m, nil); err != nil {
			t.Fatalf("first Dispatch(%q) unexpected error: %v", m, err)
		}
		if _, err := d.Dispatch(conn, m, nil); err == nil {
			t.Fatalf("rapid second Dispatch(%q) should be rate-limited", m)
		}
	}
}
