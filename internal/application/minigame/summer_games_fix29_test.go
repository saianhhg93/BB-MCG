// Smoke tests for FIX_29 SummerGames (ID 46): Duiduipeng, Sudoku, HorseRace, Monopoly, Diabetes, Wasteland.
package minigame

import (
	"context"
	"testing"

	"go.uber.org/zap"
)

func TestSummerGames_FIX29SmokeAllSix(t *testing.T) {
	ctx := context.Background()
	svc := NewService(nil, nil, nil, nil, nil, zap.NewNop())
	if ddp := svc.GetDuiduipengGameInfo(ctx, 1); ddp == nil {
		t.Fatalf("GetDuiduipengGameInfo returned nil")
	}
	if sdk := svc.GetSudokuGameInfo(ctx, 1); sdk == nil {
		t.Fatalf("GetSudokuGameInfo returned nil")
	}
	if hr := svc.HorseRaceGo(ctx, 1, []int{1}); hr == nil {
		t.Fatalf("HorseRaceGo returned nil")
	}
	if mp := svc.MonopolyGo(ctx, 1); mp == nil {
		t.Fatalf("MonopolyGo returned nil")
	}
	if db := svc.SummerGameDiabetes(ctx, 1); db == nil {
		t.Fatalf("SummerGameDiabetes returned nil")
	}
	if wl := svc.SummerGameWasteland(ctx, 1); wl == nil {
		t.Fatalf("SummerGameWasteland returned nil")
	}
}
