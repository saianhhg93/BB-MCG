// Regression tests for FIX_21.2 and FIX_21.4 WorldBoss ICT rollover, hydration, and daily 20:00-20:30 ICT lifecycle.
package worldboss

import (
	"context"
	"sync"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type wbMockBroadcaster struct {
	messages []string
}

func (b *wbMockBroadcaster) BroadcastToAll(method string, data interface{}) {
	if s, ok := data.(string); ok {
		b.messages = append(b.messages, method+":"+s)
	}
}

func TestWorldBoss_HydratesAwardClaimedAfterRestartAndRollsOverDate(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "BossHunter", 2, 0)
	c.ID, c.Level, c.Gold, c.MoneyBind = 88, 90, 100, 500000
	day1 := time.Date(2026, 10, 1, 20, 5, 0, 0, gametime.ICT)
	day2 := time.Date(2026, 10, 2, 20, 5, 0, 0, gametime.ICT)

	repo := &wbTestRepo{
		rows: map[int64]domaincombat.WorldBossProgress{
			88: {
				EventDate:    gametime.StartOfDay(day1),
				CharacterID:  88,
				CharName:     "BossHunter",
				ClassID:      2,
				Damage:       123456,
				StrongLevel:  2,
				AwardClaimed: true,
			},
		},
	}

	restarted := NewService(repo, &wbCharStore{c: c}, nil, zap.NewNop())
	restarted.nowFn = func() time.Time { return day1 }

	_, res, err := restarted.TakeAward(context.Background(), 88)
	if err != nil {
		t.Fatalf("TakeAward after restart failed: %v", err)
	}
	if res["money"] != 0 || res["exp"] != 0 {
		t.Fatalf("expected 0 rewards on post-restart reclaim when DB AwardClaimed=true, got %#v", res)
	}

	restarted.nowFn = func() time.Time { return day2 }
	restarted.bossHP = 1234
	entry := restarted.getLocalEntry(88)
	if entry.AwardClaimed {
		t.Fatalf("expected local progress cleared on ICT date rollover")
	}
	if restarted.bossHP != WorldBossMaxHP {
		t.Fatalf("expected bossHP reset to %d on ICT date rollover, got %d", WorldBossMaxHP, restarted.bossHP)
	}
}

func TestWorldBoss_LifecycleTickWindowsAndHPDefeat(t *testing.T) {
	ctx := context.Background()
	svc := NewService(nil, nil, nil, zap.NewNop())
	b := &wbMockBroadcaster{}
	svc.SetBroadcaster(b)

	beforeWindow := time.Date(2026, 10, 1, 19, 59, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return beforeWindow }
	svc.Tick(ctx, beforeWindow)
	if svc.IsActive() {
		t.Fatalf("expected inactive before 20:00 ICT")
	}

	atStart := time.Date(2026, 10, 1, 20, 0, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return atStart }
	svc.Tick(ctx, atStart)
	if !svc.IsActive() {
		t.Fatalf("expected active at 20:00 ICT")
	}

	atEnd := time.Date(2026, 10, 1, 20, 30, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return atEnd }
	svc.Tick(ctx, atEnd)
	if svc.IsActive() {
		t.Fatalf("expected inactive at 20:30 ICT")
	}
	if len(b.messages) != 2 {
		t.Fatalf("expected 2 broadcast messages (start+end), got %d", len(b.messages))
	}

	day2Start := time.Date(2026, 10, 2, 20, 5, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return day2Start }
	svc.Tick(ctx, day2Start)
	if !svc.IsActive() {
		t.Fatalf("expected day 2 active at 20:05 ICT")
	}
	svc.mu.Lock()
	svc.bossHP = 0
	svc.mu.Unlock()
	svc.Tick(ctx, day2Start.Add(1*time.Minute))
	if svc.IsActive() {
		t.Fatalf("expected early end when bossHP <= 0")
	}
}

func TestStrongBattle_ConcurrentCapNeverPanics(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "Hero", 1, 0)
	c.ID, c.Level, c.Gold = 1, 50, 10000
	charRepo := &wbCharStore{c: c}
	repo := &wbTestRepo{rows: map[int64]domaincombat.WorldBossProgress{}}
	svc := NewService(repo, charRepo, nil, zap.NewNop())

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, _, _, _, _ = svc.StrongBattle(ctx, 1, 1)
		}()
	}
	wg.Wait()

	entry := svc.getEntry(ctx, 1)
	if entry.StrongLevel > WorldBossMaxStrongLv {
		t.Fatalf("StrongLevel exceeded cap: %d > %d", entry.StrongLevel, WorldBossMaxStrongLv)
	}
}
