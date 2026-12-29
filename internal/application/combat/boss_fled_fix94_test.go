// FIX_94: a team that runs away from a scheduled boss has not killed it, whatever winner the battle ends with.
package combat

import (
	"context"
	"testing"
	"time"

	appsb "mcgame-server/internal/application/scheduleboss"
	domcombat "mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

func TestScheduleBossNotKilledByFleeing(t *testing.T) {
	seen := make(chan int, 2)
	sb := appsb.New(&spyScheduleBossStateRepo{}, appsb.NewConfigCache(nil), nil, nil, zap.NewNop())
	sb.SetKillObserver(func(_ context.Context, nid, _ int, _ int64) { seen <- nid })
	svc := &Service{scheduleBoss: sb, logger: zap.NewNop()}
	b := domcombat.NewBattle(domcombat.BattleTypePVE, 23)
	b.BossCtx = &domcombat.BossContext{BossNID: 171, Source: "schedule"}
	svc.dispatchScheduleBossKills(b)
	select {
	case nid := <-seen:
		if nid != 171 {
			t.Fatalf("told about %d", nid)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a real kill was not reported")
	}
	b.SetPlayerFled()
	svc.dispatchScheduleBossKills(b)
	select {
	case <-seen:
		t.Fatal("fleeing counted as a kill")
	case <-time.After(50 * time.Millisecond):
	}
}
