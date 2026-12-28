package instance

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestFIX66D3_ClosedInstanceGates(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "GateHero", 1, 0)
	c.ID, c.Level, c.Gold, c.MoneyBind = 55, 150, 500, 500000
	feat := &instFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	items := &instItemGranter{granted: map[int]int{}}
	svc := NewService(feat, &instCharRepo{c: c}, items, zap.NewNop())
	ctx := context.Background()

	if !TrialsOpen() || !NineFloorOpen() {
		t.Fatalf("TrialsOpen and NineFloorOpen must be true in FIX_79")
	}
	if DotaOpen() {
		t.Fatalf("DotaOpen must remain closed")
	}
	if ok, _, _ := svc.DotaGotoMap(ctx, c.ID); ok {
		t.Fatalf("DotaGotoMap must be closed")
	}
	if _, _, ok := svc.DotaAttackNPC(ctx, c.ID, 1); ok {
		t.Fatalf("DotaAttackNPC must be closed")
	}
	if _, ok := svc.ClaimDotaAward(ctx, c.ID, "win"); ok {
		t.Fatalf("ClaimDotaAward must be closed")
	}
	if res, err := svc.ResetHMTProgress(ctx, c.ID); err != nil || res.OK {
		t.Fatalf("ResetHMTProgress without tower records must refuse: %+v %v", res, err)
	}
	if len(items.granted) != 0 || c.Gold != 500 || c.MoneyBind != 500000 {
		t.Fatalf("closed gates must not mutate items/currency: items=%#v gold=%d moneyBind=%d", items.granted, c.Gold, c.MoneyBind)
	}
}
