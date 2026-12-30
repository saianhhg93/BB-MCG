// World boss award when the database fails or the bag is full.
package worldboss

import (
	"context"
	"testing"
	"time"

	domaincombat "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/testsupport/rewardfake"
)

type wbFailRepo struct {
	*wbTestRepo
	fail bool
}

func (r *wbFailRepo) UpsertWorldBossProgress(ctx context.Context, d time.Time, e domaincombat.WorldBossProgress) (*domaincombat.WorldBossProgress, error) {
	if r.fail {
		return nil, rewardfake.ErrDown
	}
	return r.wbTestRepo.UpsertWorldBossProgress(ctx, d, e)
}

func TestAwardFailuresKeepTheClaim(t *testing.T) {
	ctx := context.Background()
	repo := &wbFailRepo{wbTestRepo: &wbTestRepo{rows: map[int64]domaincombat.WorldBossProgress{8: {CharacterID: 8, ClassID: 1, Damage: 1000}}}}
	chars := rewardfake.NewChars(8, nil)
	items, bag, mails := rewardfake.Delivery()
	svc := NewService(repo, chars, nil, nil)
	svc.SetItemGranter(items)
	for name, set := range map[string]*bool{"repo": &repo.fail, "char": &chars.FailSave, "bag": &bag.Broken} {
		*set = true
		_, _, err := svc.TakeAward(ctx, 8)
		*set = false
		if err == nil || repo.rows[8].AwardClaimed || chars.Now().MoneyBind != 0 || len(bag.Items) != 0 {
			t.Fatalf("%s down: err=%v claimed=%v silver=%d", name, err, repo.rows[8].AwardClaimed, chars.Now().MoneyBind)
		}
	}
	bag.Full = true
	if _, res, err := svc.TakeAward(ctx, 8); err != nil || res["money"] == 0 || len(mails.Sent) == 0 || chars.Now().MoneyBind == 0 {
		t.Fatalf("full bag: err=%v res=%v mail=%v", err, res, mails.Sent)
	}
	silver, sent := chars.Now().MoneyBind, len(mails.Sent)
	if _, _, err := svc.TakeAward(ctx, 8); err != nil || chars.Now().MoneyBind != silver || len(mails.Sent) != sent {
		t.Fatal("award paid twice")
	}
}
