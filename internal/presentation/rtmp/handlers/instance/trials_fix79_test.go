// Part D handler tests for trialsAwardTakeByGold, restart resume/evict on login, and 30s timeout expiry.
package instance

import (
	"context"
	"testing"
	"time"

	appinstance "mcgame-server/internal/application/instance"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestFIX79D_TrialsAwardTakeByGoldClosed(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "GoldHero", 1, 0)
	c.ID, c.Level, c.Gold = 91, 140, 250
	charRepo := &instHandlerCharRepo{c: c}
	featRepo := &instHandlerFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	svc := appinstance.NewService(featRepo, charRepo, nil, zap.NewNop())
	h := NewHandler(svc, charRepo, rtmp.NewSceneManager(), nil)
	tr := &instHandlerTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetSceneInfo(9, c.ID)
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "91", Connection: conn}

	res, err := h.TrialsAwardTakeByGold(ctx, nil)
	if err != nil || res != false || c.Gold != 250 {
		t.Fatalf("trialsAwardTakeByGold must return false without charging gold: res=%v err=%v gold=%d", res, err, c.Gold)
	}
	cmd, ok := tr.findCmd("onSystemMidMsg")
	if !ok || len(cmd.args) == 0 || cmd.args[0] != appinstance.FeatureNotOpenMessage {
		t.Fatalf("expected closed notice, got %+v", cmd)
	}
}

func TestFIX79D_TrialsRestartResumeAndExpirySkipsActiveBattle(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "ResumeHero", 1, 0)
	c.ID, c.Level, c.MapID = 92, 140, 9
	charRepo := &instHandlerCharRepo{c: c}
	featRepo := &instHandlerFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	svc := appinstance.NewService(featRepo, charRepo, nil, zap.NewNop())
	svc.SetSafePointResolver(func(mapID int) (int, int) { return 1725, 1725 })

	targetMap, _, _, ok := svc.TrialsStart(ctx, c.ID, 1)
	if !ok || targetMap != 561 {
		t.Fatalf("TrialsStart floor 1 expected map 561, got ok=%v map=%d", ok, targetMap)
	}

	restartedSvc := appinstance.NewService(featRepo, charRepo, nil, zap.NewNop())
	restartedSvc.SetSafePointResolver(func(mapID int) (int, int) { return 1725, 1725 })
	loginRes := restartedSvc.ResumeOrEvictTrialsOnLogin(ctx, c.ID, 561)
	if !loginRes.Resume || loginRes.Evict {
		t.Fatalf("expected active run resumed after restart, got %+v", loginRes)
	}

	future := time.Now().Add(30 * time.Minute)
	skipped := restartedSvc.ExpireTimedOutTrialsRuns(ctx, []int64{c.ID}, func(int64) bool { return true }, future)
	if len(skipped) != 0 {
		t.Fatalf("player in active battle must not be evicted mid-battle: %+v", skipped)
	}
	evicted := restartedSvc.ExpireTimedOutTrialsRuns(ctx, []int64{c.ID}, func(int64) bool { return false }, future)
	if len(evicted) != 1 || evicted[0] != c.ID {
		t.Fatalf("idle expired player must be evicted, got %+v", evicted)
	}
	if num := restartedSvc.TrialsTimerAward(ctx, c.ID)["num"]; num != float64(0) {
		t.Fatalf("after eviction timer num must be 0, got %v", num)
	}
}
