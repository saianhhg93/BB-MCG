// Cross PK rewards when the database fails or the bag is full: no payment without its reward, no lost claim.
package crosspk

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
	"mcgame-server/internal/testsupport/rewardfake"
)

func newFailureService() (*Service, *rewardfake.Chars, *rewardfake.Features, *rewardfake.Bag, *rewardfake.Mailbox, *crossTestRepo) {
	chars := rewardfake.NewChars(30, func(c *domainchar.Character) { c.Gold, c.MoneyBind = 500, 400000 })
	feats := rewardfake.NewFeatures()
	items, bag, mails := rewardfake.Delivery()
	repo := &crossTestRepo{teams: map[int64]domainpk.CrossPKTeamRecord{1: {TeamID: 1}}}
	return NewService(repo, chars, feats, items, nil), chars, feats, bag, mails, repo
}

func TestWorshipRefundsWhenRewardFails(t *testing.T) {
	ctx := context.Background()
	svc, chars, _, bag, mails, repo := newFailureService()
	bag.Items[CrossPKMobaiItemCost] = 1
	bag.Broken = true
	for index := 0; index <= 2; index++ {
		if code, votes, _ := svc.CrossPKMobai(ctx, 30, index, 1); code != 1 || votes != 0 {
			t.Fatalf("worship %d: code=%d votes=%d", index, code, votes)
		}
		if code, _ := svc.TeamCrossPKMobai(ctx, 30, index); code != 39 {
			t.Fatalf("team worship %d: code=%d", index, code)
		}
	}
	if c := chars.Now(); c.Gold != 500 || c.MoneyBind != 400000 || repo.teams[1].Votes != 0 {
		t.Fatalf("not refunded: gold=%d silver=%d votes=%d", c.Gold, c.MoneyBind, repo.teams[1].Votes)
	}
	bag.Broken, bag.Full = false, true
	if code, _, _ := svc.CrossPKMobai(ctx, 30, 1, 1); code != 0 || mails.Count(WorshipAwardItems[1]) != 1 || repo.teams[1].Votes != WorshipVotes[1] {
		t.Fatalf("full bag: code=%d mail=%v votes=%d", code, mails.Sent, repo.teams[1].Votes)
	}
	mails.Fail = true
	gold := chars.Now().Gold
	if code, _, _ := svc.CrossPKMobai(ctx, 30, 2, 1); code != 1 || chars.Now().Gold != gold {
		t.Fatalf("no way to deliver: code=%d gold=%d", code, chars.Now().Gold)
	}
}

func TestTeamClaimsSurviveFailures(t *testing.T) {
	ctx := context.Background()
	svc, chars, feats, bag, mails, _ := newFailureService()
	svc.EnrollTeam(ctx, 30, "Rong")
	if _, res := svc.TeamCrossPKBetOne(ctx, 30, 1, 2, 9); res["flag"] != true || chars.Now().MoneyBind != 380000 {
		t.Fatalf("bet: %v", res)
	}
	claims := map[string]func() map[string]interface{}{
		"team":  func() map[string]interface{} { _, r := svc.ClaimTeamAward(ctx, 30, 6); return r },
		"basic": func() map[string]interface{} { _, r := svc.TeamCrossPKBetClaimBasic(ctx, 30); return r },
		"final": func() map[string]interface{} { _, r := svc.TeamCrossPKBetClaimFinal(ctx, 30); return r },
	}
	for name, claim := range claims {
		before, sent := chars.Now(), len(mails.Sent)
		for step, set := range map[string]*bool{"save": &feats.FailSave, "load": &feats.FailLoad, "bag": &bag.Broken, "char": &chars.FailSave} {
			*set = true
			if res := claim(); res["flag"] != false {
				t.Fatalf("%s paid while %s is down", name, step)
			}
			*set = false
			if c := chars.Now(); c.MoneyBind != before.MoneyBind || c.AchillesMedal != before.AchillesMedal {
				t.Fatalf("%s left money behind while %s is down", name, step)
			}
		}
		bag.Full = true
		if res := claim(); res["flag"] != true || len(mails.Sent) != sent+1 {
			t.Fatalf("%s with a full bag: %v mail=%v", name, res, mails.Sent)
		}
		bag.Full = false
		if res := claim(); res["flag"] != false {
			t.Fatalf("%s claimed twice", name)
		}
	}
}

func TestBetRefundedWhenNotSaved(t *testing.T) {
	ctx := context.Background()
	svc, chars, feats, _, _, _ := newFailureService()
	feats.FailSave = true
	if _, res := svc.TeamCrossPKBetOne(ctx, 30, 1, 3, 9); res["flag"] != false || chars.Now().MoneyBind != 400000 {
		t.Fatalf("unsaved bet: %v silver=%d", res, chars.Now().MoneyBind)
	}
}
