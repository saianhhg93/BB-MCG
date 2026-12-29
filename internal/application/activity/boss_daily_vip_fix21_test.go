// Regression tests for FIX_21.3 / FIX_88 BossDaily 10-cap/card reset and year-qualified VIP monthly cycle keys.
package activity

import (
	"context"
	"testing"
	"time"

	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

func TestBossDaily_Cap10AndCardResetAcrossICTDay(t *testing.T) {
	char := newTestChar(99)
	day1 := time.Date(2026, 8, 10, 23, 50, 0, 0, gametime.ICT)
	day2 := time.Date(2026, 8, 11, 0, 5, 0, 0, gametime.ICT)
	char.BossDaily = map[string]interface{}{
		"d": bossDailyCycleDay(day1),
		"n": 9,
		"dfd": map[string]interface{}{
			"2204": 2204,
		},
		"data": map[string]interface{}{},
	}
	repo := newPremiumTestCharacterRepo(char)
	svc := NewBossDailyService(repo, zap.NewNop())
	svc.SetNowFunc(fixedTime(day1))

	if err := svc.BossDailyFinishByCard(context.Background(), 99, 2204); err != nil {
		t.Fatalf("expected 10th attempt via card to succeed, got %v", err)
	}
	if _, err := svc.ValidateBossDailyBattle(context.Background(), 99, 2204); err == nil {
		t.Fatalf("expected 11th attempt blocked by 10 cap")
	}

	svc.SetNowFunc(fixedTime(day2))
	if err := svc.BossDailyFinishByCard(context.Background(), 99, 2204); err == nil {
		t.Fatalf("expected yesterday DoneForDay cleared after ICT midnight")
	}
}

func TestPMOperation_MonthlyAndDailyKeysDoNotCollideAcrossYears(t *testing.T) {
	mar2025 := time.Date(2025, 3, 5, 10, 0, 0, 0, gametime.ICT)
	mar2026 := time.Date(2026, 3, 5, 10, 0, 0, 0, gametime.ICT)

	mCfg := pmOperationCountConfig{CycleType: 2, Window: 30, MaxCount: 1}
	if pmCurrentCycleDay(mar2025, mCfg) == pmCurrentCycleDay(mar2026, mCfg) {
		t.Fatalf("expected year-qualified monthly key to differ across years")
	}

	dCfg := pmOperationCountConfig{CycleType: 1, Window: 1, MaxCount: 1}
	prev := pmOperationProgress{Day: pmCurrentCycleDay(mar2025, dCfg), Year: 2025, Type: 1, Time: 1}
	if pmIsSameCycle(prev, mar2026, dCfg, pmCurrentCycleDay(mar2026, dCfg)) {
		t.Fatalf("expected daily cycle progress from 2025 not to match 2026")
	}
}
