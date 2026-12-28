// FIX_82: attempts are taken from everybody or nobody, wins give Tinh Toái, a full bag sends them by mail.
package starinstance

import (
	"context"
	"errors"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainmail "mcgame-server/internal/domain/mail"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
)

type brokenFeatureRepo struct {
	*fakeFeatureRepo
	broken int64
}

func (r *brokenFeatureRepo) UpsertCharacterFeatureState(ctx context.Context, st *domainfeature.CharacterFeatureState) error {
	if st.CharacterID == r.broken {
		return errors.New("not saved")
	}
	return r.fakeFeatureRepo.UpsertCharacterFeatureState(ctx, st)
}

type shardBag struct {
	full   bool
	noMail bool
	bag    map[int]int
	mailed []domainmail.Attachment
}

func (b *shardBag) GrantItem(_ context.Context, _ int64, templateID, qty int) error {
	if b.full {
		return errors.New("bag full")
	}
	b.bag[templateID] += qty
	return nil
}

func (b *shardBag) SendSystemMail(_ context.Context, _ int64, _, _ string, _ int64, _ int, items []domainmail.Attachment) (*domainmail.Mail, error) {
	if b.noMail {
		return nil, errors.New("no mail")
	}
	b.mailed = append(b.mailed, items...)
	return &domainmail.Mail{}, nil
}

func hero(id int64, hp int) *domainchar.Character {
	return &domainchar.Character{ID: id, Name: "Hero", CurrentHP: hp, MaxHP: 100}
}

func usedToday(t *testing.T, svc *Service, id int64) int {
	t.Helper()
	st, err := svc.GetWarMap(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return st.DailyUsed
}

func TestFix82_EveryMemberPaysOrNobody(t *testing.T) {
	ctx := context.Background()
	repo := &brokenFeatureRepo{fakeFeatureRepo: newFakeFeatureRepo()}
	svc := NewService(newFakeCharRepo(hero(1, 9), hero(2, 9), hero(3, 9)), repo, nil, nil)
	res, err := svc.ClickWarMap(ctx, 1, []int64{2, 3}, 1, 1)
	if err != nil || res.Code != 1 || res.Used[1] != 1 || res.Used[2] != 1 || res.Used[3] != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	svc.RefundWarMapAttempts(ctx, 1, []int64{2, 3})
	repo.broken = 3
	if _, err := svc.ClickWarMap(ctx, 1, []int64{2, 3}, 1, 1); err == nil {
		t.Fatal("an attempt that could not be saved must refuse the fight")
	}
	repo.broken = 0
	for id := int64(1); id <= 3; id++ {
		if n := usedToday(t, svc, id); n != 0 {
			t.Fatalf("member %d lost %d attempts", id, n)
		}
	}
}

func TestFix82_ShardsForWins(t *testing.T) {
	ctx := context.Background()
	svc := NewService(newFakeCharRepo(hero(1, 9)), newFakeFeatureRepo(), nil, nil)
	b := &shardBag{bag: map[int]int{}}
	svc.SetShardDelivery(b, b)
	for i, step := range []struct {
		sid, level, deaths, want int
		win                      bool
	}{
		{4, 3, 0, 0, false},
		{4, 3, 2, 6, true},
		{4, 3, 2, 9, true},
		{4, 3, 0, 15, true},
	} {
		if _, err := svc.OnBattleEnd(ctx, 1, step.sid, step.level, step.deaths, 0, step.win); err != nil {
			t.Fatal(err)
		}
		if b.bag[3319] != step.want {
			t.Fatalf("step %d: %d shards, want %d", i, b.bag[3319], step.want)
		}
	}
	b.full = true
	if _, err := svc.OnBattleEnd(ctx, 1, 12, 5, 0, 0, true); err != nil {
		t.Fatal(err)
	}
	if len(b.mailed) != 1 || b.mailed[0].TemplateID != 3327 || b.mailed[0].StackCount != 10 {
		t.Fatalf("mailed %+v", b.mailed)
	}
	b.noMail = true
	if _, err := svc.OnBattleEnd(ctx, 1, 12, 5, 0, 0, true); err != nil {
		t.Fatal(err)
	}
}

type looks map[int]*models.CreatureTemplate

func (l looks) GetCreature(id int) *models.CreatureTemplate { return l[id] }

func TestFix82_GuardianLooks(t *testing.T) {
	src := looks{}
	for id := 453; id <= 464; id++ {
		src[id] = &models.CreatureTemplate{ID: int64(id), ResCode: float64(2060100200000 + id)}
	}
	seen := map[int]bool{}
	for sid := 1; sid <= 12; sid++ {
		g := GuardianOf(src, sid, 2)
		if g.ResCode < 2060100200453 || seen[g.ResCode] || g.Life != 9000 || g.Level != 40 {
			t.Fatalf("palace %d: %+v", sid, g)
		}
		seen[g.ResCode] = true
	}
	if g := GuardianOf(src, 8, 1); g.ResCode != 2060100200453 || g.Name != "Thủ Hộ Hổ Cáp (Cấp 1)" {
		t.Fatalf("%+v", g)
	}
	if GuardianOf(nil, 1, 1).ResCode != 2001 {
		t.Fatal("no fallback look")
	}
}
