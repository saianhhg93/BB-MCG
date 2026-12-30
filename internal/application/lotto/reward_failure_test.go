// Paid draws when the database fails: the gold comes back and the prize bag stays as it was.
package lotto

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/testsupport/rewardfake"
)

func TestPaidDrawRefundedWhenPrizeNotSaved(t *testing.T) {
	ctx := context.Background()
	chars := rewardfake.NewChars(21, func(c *domainchar.Character) { c.Gold = 500 })
	feats := rewardfake.NewFeatures()
	svc := NewService(feats, nil)
	svc.SetGameData(&fakePhase6CGD{})
	svc.SetCharRepository(chars)
	draws := map[string]func() bool{
		"free lottery": func() bool { res, _, _ := svc.FLotteryDraw(ctx, 21); return res != nil },
		"lottery":      func() bool { res, _, _ := svc.LotteryDraw(ctx, 21, 0, 1); return res != nil },
		"luck":         func() bool { res, _, _ := svc.LuckDraw(ctx, 21, 1, 1); return res != nil },
	}
	for name, draw := range draws {
		for step, set := range map[string]*bool{"save": &feats.FailSave, "load": &feats.FailLoad, "char": &chars.FailSave} {
			gold := chars.Now().Gold
			lotto, lottery := svc.BagLengths(ctx, 21)
			*set = true
			ok := draw()
			*set = false
			lotto2, lottery2 := svc.BagLengths(ctx, 21)
			if ok || chars.Now().Gold != gold || lotto != lotto2 || lottery != lottery2 {
				t.Fatalf("%s with %s down: ok=%v gold=%d->%d", name, step, ok, gold, chars.Now().Gold)
			}
		}
		gold := chars.Now().Gold
		if !draw() || chars.Now().Gold >= gold {
			t.Fatalf("%s does not work after the failure", name)
		}
	}
}
