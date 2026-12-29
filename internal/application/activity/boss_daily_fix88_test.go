// FIX_88 Part C tests: BossDaily daily limit of 10 turns across battle and card paths,
// plus legacy over-cap state (n=13) blocked until ICT midnight reset.
package activity

import (
	"context"
	"testing"
	"time"

	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

func TestFix88C_BattlePath_10thAllowed11thBlocked(t *testing.T) {
	now := time.Date(2026, 8, 10, 12, 0, 0, 0, gametime.ICT)
	char := newTestChar(101)
	char.BossDaily = map[string]interface{}{
		"d":    bossDailyCycleDay(now),
		"n":    9,
		"now":  now.UnixMilli(),
		"dfd":  map[string]interface{}{},
		"data": map[string]interface{}{},
	}
	repo := newPremiumTestCharacterRepo(char)
	svc := NewBossDailyService(repo, zap.NewNop())
	svc.SetNowFunc(fixedTime(now))

	val, err := svc.ValidateBossDailyBattle(context.Background(), 101, 2204)
	if err != nil {
		t.Fatalf("expected 10th battle attempt allowed, got %v", err)
	}
	if val.State.UsedCount != 10 {
		t.Fatalf("used count after 10th battle = %d, want 10", val.State.UsedCount)
	}
	if err := svc.CommitBossDailyState(context.Background(), 101, val.State); err != nil {
		t.Fatalf("commit state: %v", err)
	}

	if _, err := svc.ValidateBossDailyBattle(context.Background(), 101, 2265); err == nil {
		t.Fatal("expected 11th battle attempt blocked by 10-turn daily cap")
	} else if err.Error() != "daily boss limit reached" {
		t.Fatalf("expected 'daily boss limit reached', got %v", err)
	}
}

func TestFix88C_CardPath_10thAllowed11thBlocked(t *testing.T) {
	now := time.Date(2026, 8, 10, 12, 0, 0, 0, gametime.ICT)
	char := newTestChar(102)
	char.BossDaily = map[string]interface{}{
		"d":    bossDailyCycleDay(now),
		"n":    9,
		"now":  now.UnixMilli(),
		"dfd":  map[string]interface{}{"2204": 2204},
		"data": map[string]interface{}{},
	}
	repo := newPremiumTestCharacterRepo(char)
	svc := NewBossDailyService(repo, zap.NewNop())
	svc.SetNowFunc(fixedTime(now))

	if err := svc.BossDailyFinishByCard(context.Background(), 102, 2204); err != nil {
		t.Fatalf("expected 10th card attempt allowed, got %v", err)
	}
	updated, _ := repo.FindByID(context.Background(), 102)
	if updated.BossDaily["n"] != 10 {
		t.Fatalf("used count after 10th card = %v, want 10", updated.BossDaily["n"])
	}

	if err := svc.BossDailyFinishByCard(context.Background(), 102, 2204); err == nil {
		t.Fatal("expected 11th card attempt blocked by 10-turn daily cap")
	} else if err.Error() != "daily boss limit reached" {
		t.Fatalf("expected 'daily boss limit reached', got %v", err)
	}
}

func TestFix88C_LegacyStateOverCap13BlockedThenResetsNextDay(t *testing.T) {
	day1 := time.Date(2026, 8, 10, 23, 50, 0, 0, gametime.ICT)
	day2 := time.Date(2026, 8, 11, 0, 5, 0, 0, gametime.ICT)
	char := newTestChar(103)
	char.BossDaily = map[string]interface{}{
		"d":    bossDailyCycleDay(day1),
		"n":    13,
		"now":  day1.UnixMilli(),
		"dfd":  map[string]interface{}{"2204": 2204},
		"data": map[string]interface{}{},
	}
	repo := newPremiumTestCharacterRepo(char)
	svc := NewBossDailyService(repo, zap.NewNop())
	svc.SetNowFunc(fixedTime(day1))

	if _, err := svc.ValidateBossDailyBattle(context.Background(), 103, 2204); err == nil {
		t.Fatal("expected legacy n=13 battle blocked")
	}
	if err := svc.BossDailyFinishByCard(context.Background(), 103, 2204); err == nil {
		t.Fatal("expected legacy n=13 card finish blocked")
	}
	sameDay, _ := repo.FindByID(context.Background(), 103)
	if sameDay.BossDaily["n"] != 13 {
		t.Fatalf("expected legacy n=13 untouched when blocked, got %v", sameDay.BossDaily["n"])
	}

	svc.SetNowFunc(fixedTime(day2))
	val, err := svc.ValidateBossDailyBattle(context.Background(), 103, 2204)
	if err != nil {
		t.Fatalf("expected battle allowed after ICT midnight reset, got %v", err)
	}
	if val.State.UsedCount != 1 {
		t.Fatalf("expected used count reset to 1 after midnight, got %d", val.State.UsedCount)
	}
}
