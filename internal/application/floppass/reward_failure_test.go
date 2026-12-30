// Flop Pass when the database fails or the bag is full: gold, stage and rank award stay consistent.
package floppass

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/testsupport/rewardfake"
)

type claimRepo struct{ claimed bool }

func (r *claimRepo) UpsertFlopPassRanking(context.Context, string, int64, string, int) error {
	return nil
}
func (r *claimRepo) ClaimFlopPassRankAward(context.Context, string, int64) (bool, int, error) {
	if r.claimed {
		return false, 0, nil
	}
	r.claimed = true
	return true, 1, nil
}
func (r *claimRepo) ReleaseFlopPassRankAward(context.Context, string, int64) error {
	r.claimed = false
	return nil
}

func TestFlopPassFailures(t *testing.T) {
	ctx := context.Background()
	chars := rewardfake.NewChars(7, func(c *domainchar.Character) { c.Gold = 500 })
	feats, ranks := rewardfake.NewFeatures(), &claimRepo{}
	items, bag, mails := rewardfake.Delivery()
	svc := NewService(feats, chars, ranks, items, nil)
	svc.GetConf(ctx, 7)
	start := feats.Raw(domainfeature.FeatureFlopPass)
	flop := func() bool { _, _, _, _, ok := svc.FlopCard(ctx, 7, 1); return ok }

	for name, set := range map[string]*bool{"save": &feats.FailSave, "load": &feats.FailLoad, "bag": &bag.Broken, "char": &chars.FailSave} {
		*set = true
		ok := flop()
		svc.Reborn(ctx, 7)
		*set = name == "bag"
		if name != "bag" && (ok || chars.Now().Gold != 500 || feats.Raw(domainfeature.FeatureFlopPass) != start) {
			t.Fatalf("%s down: ok=%v gold=%d state=%s", name, ok, chars.Now().Gold, feats.Raw(domainfeature.FeatureFlopPass))
		}
		if name == "bag" {
			if ok || chars.Now().Gold != 480 {
				t.Fatalf("only the 20 gold rebirth may be charged: ok=%v gold=%d", ok, chars.Now().Gold)
			}
			if _, got := svc.TakeRankAward(ctx, 7); got || ranks.claimed {
				t.Fatal("rank award used up without its items")
			}
			bag.Broken = false
			chars.Update(ctx, func() *domainchar.Character { c := chars.Now(); c.Gold = 500; return c }())
			start = feats.Raw(domainfeature.FeatureFlopPass)
		}
	}
	bag.Full = true
	if !flop() || chars.Now().Gold != 490 || mails.Count(4725) != 1 {
		t.Fatalf("full bag: gold=%d mail=%v", chars.Now().Gold, mails.Sent)
	}
	if _, got := svc.TakeRankAward(ctx, 7); !got || mails.Count(4753) != 10 {
		t.Fatalf("rank award with a full bag: mail=%v", mails.Sent)
	}
	mails.Fail = true
	stage := feats.Raw(domainfeature.FeatureFlopPass)
	for pos := 1; pos <= 9; pos++ {
		gold := chars.Now().Gold
		if _, _, _, _, ok := svc.FlopCard(ctx, 7, pos); ok {
			stage = feats.Raw(domainfeature.FeatureFlopPass)
			continue
		}
		if chars.Now().Gold != gold || feats.Raw(domainfeature.FeatureFlopPass) != stage {
			t.Fatal("undeliverable card reward was charged")
		}
	}
	feats.FailSave = true
	gold := chars.Now().Gold
	if _, _, _, ok := svc.DelBoss(ctx, 7); ok || chars.Now().Gold != gold {
		t.Fatal("boss removal charged but not saved")
	}
	svc.FreshMilestoneItems(ctx, 7)
	if chars.Now().Gold != gold {
		t.Fatal("milestone refresh charged but not saved")
	}
}
