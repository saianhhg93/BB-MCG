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

func TestFIX66D1_AutoTaskLocksTimeAndRollover(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "LockHero", 1, 0)
	c.ID, c.Level, c.Gold, c.MoneyBind = 10, 125, 100, 150000
	feat := &atFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	consumer := &countingItemConsumer{ok: true}
	svc := NewAutoTaskSweepService(feat, &atCharRepo{c: c}, consumer)
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	svc.nowFn = func() time.Time { return now }
	ctx := context.Background()

	_, _, ok := svc.StartAutoTask(ctx, c.ID, 1)
	if !ok || c.MoneyBind != 50000 {
		t.Fatalf("first start failed: ok=%v moneyBind=%d", ok, c.MoneyBind)
	}
	if _, _, dup := svc.StartAutoTask(ctx, c.ID, 1); dup || consumer.calls != 0 || c.MoneyBind != 50000 {
		t.Fatalf("duplicate active start must fail without consuming voucher/silver: dup=%v calls=%d moneyBind=%d", dup, consumer.calls, c.MoneyBind)
	}
	if _, _, poor := svc.StartAutoTask(ctx, c.ID, 2); poor || consumer.calls != 0 || c.MoneyBind != 50000 {
		t.Fatalf("insufficient silver must fail without consuming voucher: poor=%v calls=%d", poor, consumer.calls)
	}

	if _, _, _, badGold := svc.CompleteByGold(ctx, c.ID, 2, false); badGold || c.Gold != 100 {
		t.Fatalf("CompleteByGold on non-running task must not deduct gold: badGold=%v gold=%d", badGold, c.Gold)
	}

	now = now.Add(100 * time.Second)
	wire := svc.CompleteAutoTask(ctx, c.ID, 1)
	fin := wire["data"].(map[string]interface{})["finish"].(map[string]interface{})
	if fin["1"] != nil {
		t.Fatalf("early CompleteAutoTask must not finish: %#v", wire)
	}

	now = now.Add(77 * time.Second)
	wire = svc.CompleteAutoTask(ctx, c.ID, 1)
	fin = wire["data"].(map[string]interface{})["finish"].(map[string]interface{})
	if fin["1"] == nil {
		t.Fatalf("CompleteAutoTask within 3s tolerance must finish: %#v", wire)
	}

	now = now.Add(24 * time.Hour)
	rollover := svc.BuildAutoTaskWire(ctx, c.ID)
	if rollover["useNum"] != 0 {
		t.Fatalf("next day must reset useNum to 0, got %v", rollover["useNum"])
	}
	rFin := rollover["data"].(map[string]interface{})["finish"].(map[string]interface{})
	if rFin["1"] == nil {
		t.Fatalf("next day must preserve unclaimed finished task: %#v", rollover)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	grantedCount := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, g := svc.GetAutoTaskAward(ctx, c.ID, 1); g {
				mu.Lock()
				grantedCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if grantedCount != 1 {
		t.Fatalf("concurrent GetAutoTaskAward granted %d times, want 1", grantedCount)
	}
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
