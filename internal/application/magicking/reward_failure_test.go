// Magic King rewards when the database fails or the bag is full.
package magicking

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
	"mcgame-server/internal/testsupport/rewardfake"
	"mcgame-server/pkg/gametime"
)

type mkFailRepo struct {
	*mkTestRepo
	fail bool
}

func (r *mkFailRepo) UpsertMagicKingEntry(ctx context.Context, e domainpk.MagicKingEntry, delta int) error {
	if r.fail {
		return rewardfake.ErrDown
	}
	return r.mkTestRepo.UpsertMagicKingEntry(ctx, e, delta)
}

func TestMagicKingRewardFailures(t *testing.T) {
	ctx := context.Background()
	repo := &mkFailRepo{mkTestRepo: &mkTestRepo{entries: map[int64]domainpk.MagicKingEntry{88: {CharacterID: 88, AwardTier: 2}}}}
	chars := rewardfake.NewChars(88, func(c *domainchar.Character) { c.Gold, c.MoneyBind = 500, 400000 })
	items, bag, mails := rewardfake.Delivery()
	svc := NewService(repo, chars, nil, items, nil)

	bag.Broken = true
	if svc.ClaimAward(ctx, 88, 2) || repo.entries[88].AwardClaimed {
		t.Fatal("the claim was used up without an award")
	}
	for index := 0; index <= 2; index++ {
		if code, _ := svc.Mobai(ctx, 88, index); code != 39 {
			t.Fatalf("worship %d: code=%d", index, code)
		}
	}
	if c := chars.Now(); c.Gold != 500 || c.MoneyBind != 400000 || repo.entries[88].WorshipCount != 0 {
		t.Fatalf("not refunded: gold=%d silver=%d worship=%d", c.Gold, c.MoneyBind, repo.entries[88].WorshipCount)
	}
	bag.Broken, repo.fail = false, true
	if svc.ClaimAward(ctx, 88, 2) || len(bag.Items) != 0 {
		t.Fatal("paid without saving the claim")
	}
	repo.fail, bag.Full = false, true
	if !svc.ClaimAward(ctx, 88, 2) || mails.Count(MKWorshipAwardTIDs[2]) != 1 {
		t.Fatalf("full bag: mail=%v", mails.Sent)
	}
	if svc.ClaimAward(ctx, 88, 2) {
		t.Fatal("claimed twice")
	}
	if code, _ := svc.Mobai(ctx, 88, 1); code != MKPracticeFreeMsg || mails.Count(MKWorshipAwardTIDs[1]) != 1 || repo.entries[88].WorshipCount != 1 {
		t.Fatalf("worship with a full bag: code=%d mail=%v", code, mails.Sent)
	}
}

func TestSettlementRetriesUntilSaved(t *testing.T) {
	ctx := context.Background()
	repo := &mkFailRepo{fail: true, mkTestRepo: &mkTestRepo{entries: map[int64]domainpk.MagicKingEntry{88: {CharacterID: 88, Enrolled: true}}}}
	svc := NewService(repo, nil, nil, nil, nil)
	after := time.Date(2026, 10, 11, 21, 0, 0, 0, gametime.ICT)
	svc.Tick(ctx, after)
	repo.fail = false
	svc.Tick(ctx, after)
	if repo.entries[88].AwardTier != 1 {
		t.Fatalf("tier lost after a failed save: %+v", repo.entries[88])
	}
}
