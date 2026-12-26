// FIX_64 Part A test: verifies 15-round totals for Guild Loop 2 (480,000 / 300,000 / 24,000).
package quest

import "testing"

func TestFIX64A_GuildLoopReward15Rounds(t *testing.T) {
	var totalExp, totalFunds, totalContrib int64
	for k := 1; k <= 15; k++ {
		r := LookupGuildLoopReward(k)
		if r.GuildExp != int64(4000*k) || r.GuildFunds != int64(2500*k) || r.PersonalContrib != int64(200*k) {
			t.Fatalf("round %d reward = %+v", k, r)
		}
		totalExp += r.GuildExp
		totalFunds += r.GuildFunds
		totalContrib += r.PersonalContrib
	}
	if totalExp != 480000 || totalFunds != 300000 || totalContrib != 24000 {
		t.Fatalf("totals = (%d, %d, %d), want (480000, 300000, 24000)", totalExp, totalFunds, totalContrib)
	}
	if r := LookupGuildLoopReward(0); r.GuildExp != 0 || r.GuildFunds != 0 || r.PersonalContrib != 0 {
		t.Fatalf("round 0 must be zero: %+v", r)
	}
	if r := LookupGuildLoopReward(16); r.GuildExp != 0 || r.GuildFunds != 0 || r.PersonalContrib != 0 {
		t.Fatalf("round 16 must be zero: %+v", r)
	}
}
