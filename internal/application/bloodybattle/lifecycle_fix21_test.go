// Regression tests for FIX_21.4 BloodyBattle ICT lifecycle phases and Map 110 combat recording.
package bloodybattle

import (
	"context"
	"testing"
	"time"

	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type bbMockBroadcaster struct {
	count int
}

func (b *bbMockBroadcaster) BroadcastToAll(_ string, _ interface{}) {
	b.count++
}

func TestBloodyBattle_LifecyclePhasesAndMap110Score(t *testing.T) {
	ctx := context.Background()
	svc := NewService(nil, nil, zap.NewNop())
	b := &bbMockBroadcaster{}
	svc.SetBroadcaster(b)

	preReg := time.Date(2026, 10, 1, 19, 25, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return preReg }
	svc.Tick(ctx, preReg)
	if svc.IsActive() {
		t.Fatalf("expected inactive during pre-register 19:25 ICT")
	}
	if state := svc.GetInfo(ctx)["state"]; state != 2 {
		t.Fatalf("expected state=2 at 19:25 ICT, got %v", state)
	}

	fight := time.Date(2026, 10, 1, 19, 30, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return fight }
	svc.Tick(ctx, fight)
	if !svc.IsActive() {
		t.Fatalf("expected active at 19:30 ICT")
	}
	if state := svc.GetInfo(ctx)["state"]; state != 3 {
		t.Fatalf("expected state=3 at 19:30 ICT, got %v", state)
	}

	svc.OnMap110BattleEnd(ctx, []int64{42}, true)
	if sc := svc.GetPersonalScore(ctx, 42); sc != 30 {
		t.Fatalf("expected score=30 after PVP win on Map 110, got %d", sc)
	}

	endAt := time.Date(2026, 10, 1, 20, 0, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return endAt }
	svc.Tick(ctx, endAt)
	if svc.IsActive() {
		t.Fatalf("expected inactive at 20:00 ICT")
	}
	if b.count != 2 {
		t.Fatalf("expected 2 broadcasts (start+end), got %d", b.count)
	}
}
