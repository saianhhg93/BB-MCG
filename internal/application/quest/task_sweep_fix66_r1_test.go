package quest

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
)

func TestFIX66R1_N2_InitSweepPanelUsesSavedRoundsAndGold(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "SweepR1", 1, 0)
	c.ID, c.Level, c.Gold, c.MoneyBind = 41, 125, 200, 1000000
	feat := &atFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	svc := NewAutoTaskSweepService(feat, &atCharRepo{c: c}, nil)
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	svc.nowFn = func() time.Time { return now }
	ctx := context.Background()

	res, _ := svc.StartSweep(ctx, c.ID, 101, false, 2, 0)
	if res["taskId"] != 101 {
		t.Fatalf("StartSweep failed: %#v", res)
	}

	panel := svc.InitSweepPanelForChar(ctx, c.ID, 0, 1, 3)
	if panel["battleCount"] != 2 {
		t.Fatalf("expected saved battleCount=2, got %v", panel["battleCount"])
	}
	if panel["gold"] != int64(3) {
		t.Fatalf("expected gold=3 for 2 rounds of type 3, got %v", panel["gold"])
	}
}

func TestFIX66R1_N3_InitSweepPanelClampsStForOfflineCompletion(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "SweepClamp", 1, 0)
	c.ID, c.Level, c.Gold, c.MoneyBind = 42, 125, 200, 1000000
	feat := &atFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	svc := NewAutoTaskSweepService(feat, &atCharRepo{c: c}, nil)
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	svc.nowFn = func() time.Time { return now }
	ctx := context.Background()

	res, _ := svc.StartSweep(ctx, c.ID, 101, false, 2, 0)
	if res["taskId"] != 101 {
		t.Fatalf("StartSweep failed: %#v", res)
	}

	now = now.Add(1 * time.Hour)
	panel := svc.InitSweepPanelForChar(ctx, c.ID, 0, 1, 3)
	totalMs := float64(180000 * 2)
	gotSt := panel["st"].(float64)
	if gotSt > totalMs-1000 {
		t.Fatalf("expected st <= %v (clamped below totalMs), got %v", totalMs-1000, gotSt)
	}
	if finRes, _, ok := svc.FinishSweep(ctx, c.ID, 101, false); !ok || finRes["flag"] != true {
		t.Fatalf("FinishSweep after offline expiry must succeed: ok=%v res=%#v", ok, finRes)
	}
}
