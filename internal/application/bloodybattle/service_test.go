// Unit tests for Bloody Battle service ensuring scalar personal score and valid info payload.
package bloodybattle

import (
	"context"
	"testing"

	"go.uber.org/zap"
)

func TestBloodyBattleScoreAndInfo(t *testing.T) {
	svc := NewService(nil, nil, zap.NewNop())
	total := svc.AddScore(context.Background(), 42, "Crimson", 350, 2, 1, 9000)
	if total != 350 {
		t.Fatalf("expected score 350, got %d", total)
	}
	if sc := svc.GetPersonalScore(context.Background(), 42); sc != 350 {
		t.Fatalf("expected personal score 350, got %d", sc)
	}
	info := svc.GetInfo(context.Background())
	if info["lastCreNum"] != BloodyBattleTotalCreep {
		t.Fatalf("expected lastCreNum=%d, got %v", BloodyBattleTotalCreep, info["lastCreNum"])
	}
}
