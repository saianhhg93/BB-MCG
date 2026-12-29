package quest

import (
	"context"
	"sync"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
)

type countingItemConsumer struct {
	mu    sync.Mutex
	calls int
	ok    bool
}

func (c *countingItemConsumer) ConsumeBagTemplate(context.Context, int64, int, int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls++
	return c.ok
}

func TestFIX66D2_TaskSweepQuotaGoldAndTiming(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "SweepHero", 1, 0)
	c.ID, c.Level, c.Gold, c.MoneyBind = 20, 125, 200, 1000000
	feat := &atFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	svc := NewAutoTaskSweepService(feat, &atCharRepo{c: c}, nil)
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	svc.nowFn = func() time.Time { return now }
	ctx := context.Background()

	if res, _ := svc.StartSweep(ctx, c.ID, 999, false, 1, 0); res["taskId"] != 0 {
		t.Fatalf("unknown taskId must be rejected: %#v", res)
	}

	if res, _ := svc.StartSweep(ctx, c.ID, 1, false, 6, 0); res["taskId"] != 1 {
		t.Fatalf("type 1 start failed: %#v", res)
	}
	panel := svc.InitSweepPanelForChar(ctx, c.ID, 0, 1, 1)
	if panel["snum"] != 1 || panel["smax"] != 5 || panel["st"].(float64) <= 0 {
		t.Fatalf("active panel must report snum=1 smax=5 st>0: %#v", panel)
	}
	left := svc.TaskSweepLeftTimeCheck(ctx, c.ID)
	if left["gold"] != 9 {
		t.Fatalf("initial remaining gold = %v, want 9", left["gold"])
	}
	now = now.Add(6 * time.Minute)
	if _, _, earlyOK := svc.FinishSweep(ctx, c.ID, 1, false); earlyOK {
		t.Fatalf("early FinishSweep must be rejected")
	}
	svc.CancelSweep(ctx, c.ID, 1)
	afterCancel := svc.InitSweepPanelForChar(ctx, c.ID, 0, 1, 1)
	if afterCancel["snum"] != 1 {
		t.Fatalf("CancelSweep must not refund quota, snum=%v", afterCancel["snum"])
	}

	beforeSilver := c.MoneyBind
	beforeExp := c.Experience
	resMode2, _, okMode2 := svc.TaskFinishByGold(ctx, c.ID, 101, 2, 4, 0, false)
	if !okMode2 || c.MoneyBind != beforeSilver+16000 || c.Experience != beforeExp+96000 {
		t.Fatalf("mode 2 type 3 buyout failed: ok=%v res=%#v silver=%d->%d exp=%d->%d", okMode2, resMode2, beforeSilver, c.MoneyBind, beforeExp, c.Experience)
	}
	if resMode2["goldCost"] != 6 {
		t.Fatalf("type 3 4 rounds goldCost = %v, want 6", resMode2["goldCost"])
	}
	if res, _ := svc.StartSweep(ctx, c.ID, 102, false, 1, 0); res["taskId"] != 0 {
		t.Fatalf("quota exhausted (1+4=5) must block extra sweep: %#v", res)
	}

	c2 := domainchar.NewCharacter(uuid.New(), "NoBookHero", 1, 0)
	c2.ID, c2.Level, c2.Gold, c2.MoneyBind = 21, 125, 200, 1000000
	svc2 := NewAutoTaskSweepService(&atFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}, &atCharRepo{c: c2}, &countingItemConsumer{ok: false})
	svc2.nowFn = func() time.Time { return now }
	if res, _ := svc2.StartSweep(ctx, c2.ID, 1, true, 6, 0); res["taskId"] != 0 || c2.MoneyBind != 1000000 {
		t.Fatalf("StartSweep with useBook=true and missing book must reject without charging silver: res=%#v silver=%d", res, c2.MoneyBind)
	}
	if res, _, ok := svc2.TaskFinishByGold(ctx, c2.ID, 1, 2, 6, 0, true); ok || res["flag"] != false || c2.Gold != 200 {
		t.Fatalf("TaskFinishByGold mode 2 with useBook=true and missing book must reject without charging gold: ok=%v gold=%d", ok, c2.Gold)
	}
}
