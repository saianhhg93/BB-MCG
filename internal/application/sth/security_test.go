// Exploit regression tests for Secret Treasure Hunt stop resolution.
package sth

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestSTH_ResolveStopRequiresPendingRoll(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "TreasureTester", 1, 0)
	c.ID = 22
	feat := &sthFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	ranks := &sthRankRepo{}
	svc := NewService(ranks, feat, &sthCharRepo{c: c}, nil, nil, zap.NewNop())
	svc.rngFn = func(int) int { return 4 }
	ctx := context.Background()

	resUnrolled := svc.ResolveStop(ctx, 22)
	if resUnrolled.EventType != 0 || ranks.score != 0 {
		t.Fatalf("ResolveStop without roll should be no-op, got %+v score=%d", resUnrolled, ranks.score)
	}

	_, errCode := svc.RollNormal(ctx, 22)
	if errCode != 0 {
		t.Fatalf("RollNormal failed: %d", errCode)
	}
	res1 := svc.ResolveStop(ctx, 22)
	if res1.TrapType != 14 {
		t.Fatalf("expected trap 14 on first resolve, got %+v", res1)
	}
	prevScore := ranks.score
	res2 := svc.ResolveStop(ctx, 22)
	if res2.EventType != 0 || ranks.score != prevScore {
		t.Fatalf("repeat ResolveStop granted duplicate outcome: %+v score=%d", res2, ranks.score)
	}
}
