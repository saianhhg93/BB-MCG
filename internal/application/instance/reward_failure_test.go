// Cultivation rooms, Đông Huyền Đạo and trial awards when the database fails or the bag is full.
package instance

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/testsupport/rewardfake"
	"mcgame-server/pkg/gametime"
)

func TestCultivationFailuresKeepTheReward(t *testing.T) {
	ctx := context.Background()
	chars := rewardfake.NewChars(15, func(c *domainchar.Character) { c.ExpBattle, c.MoneyBind = 1000, 500000 })
	feats := rewardfake.NewFeatures()
	svc := NewService(feats, chars, nil, nil)
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return now }
	enter := func() { svc.EnterHMTAdvRoom(ctx, 15, 2) }
	register := func() bool { _, ok, _ := svc.RegisterDXD(ctx, 15, true); return ok }

	for name, set := range map[string]*bool{"save": &feats.FailSave, "load": &feats.FailLoad, "char": &chars.FailSave} {
		*set = true
		enter()
		if register() {
			t.Fatalf("registered while %s is down", name)
		}
		*set = false
		if c := chars.Now(); c.ExpBattle != 1000 || c.MoneyBind != 500000 || len(svc.hmtSeats) != 0 {
			t.Fatalf("%s down: merit=%d silver=%d seats=%v", name, c.ExpBattle, c.MoneyBind, svc.hmtSeats)
		}
	}
	enter()
	if chars.Now().ExpBattle != 800 || len(svc.hmtSeats) != 1 {
		t.Fatalf("seat not taken: merit=%d", chars.Now().ExpBattle)
	}
	now = now.Add(time.Hour)
	feats.FailSave = true
	svc.EndHMTRoom(ctx, chars.Now(), 2)
	if len(svc.hmtSeats) != 1 {
		t.Fatal("seat given up although the session is still open")
	}
	feats.FailSave = false
	svc.EndHMTRoom(ctx, chars.Now(), 2)
	for name, set := range map[string]*bool{"save": &feats.FailSave, "load": &feats.FailLoad, "char": &chars.FailSave} {
		*set = true
		_, _, ok := svc.ClaimHMTAward(ctx, 15)
		*set = false
		if ok || chars.Now().MoneyBind != 500000 {
			t.Fatalf("reward paid while %s is down", name)
		}
	}
	if _, _, ok := svc.ClaimHMTAward(ctx, 15); !ok || chars.Now().MoneyBind <= 500000 {
		t.Fatal("the reward was lost")
	}
	if _, _, ok := svc.ClaimHMTAward(ctx, 15); ok {
		t.Fatal("claimed twice")
	}
}

func TestTrialAwardsWithoutDelivery(t *testing.T) {
	ctx := context.Background()
	chars, feats := rewardfake.NewChars(15, nil), rewardfake.NewFeatures()
	items, bag, mails := rewardfake.Delivery()
	svc := NewService(feats, chars, items, nil)
	week := svc.TrialsWeekKey()
	if err := svc.stateStore.Save(ctx, 15, domainfeature.FeatureTrials, map[string]interface{}{
		"v": trialsStateVersion, "day": gametime.DayKey(svc.nowFn()), trialsWeekKeyUT: week, "kt": map[string]interface{}{"1": week}}); err != nil {
		t.Fatal(err)
	}
	weekly := func() bool { _, ok := svc.TrialsAwardTake(ctx, 15); return ok }
	first := func() bool { _, ok := svc.TrialsFirstKillAwardTake(ctx, 15, 1); return ok }
	for name, set := range map[string]*bool{"bag": &bag.Broken, "save": &feats.FailSave, "load": &feats.FailLoad} {
		*set = true
		if weekly() || first() || len(bag.Items) != 0 {
			t.Fatalf("paid while %s is down: %v", name, bag.Items)
		}
		*set = false
	}
	bag.Full = true
	if !weekly() || !first() || mails.Count(4730) != 1 || mails.Count(4725) != 1 {
		t.Fatalf("full bag: mail=%v", mails.Sent)
	}
	if weekly() || first() {
		t.Fatal("claimed twice")
	}
}
