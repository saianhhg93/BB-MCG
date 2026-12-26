// FIX_77 D1 tests (#19): spending all 360 vitality still allows claiming tier 360,
// GetState omits internal keys ("spent", "item"), concurrent spends never exceed balance,
// and next-day spent resets to 0.
package activity

import (
	"context"
	"sync"
	"testing"
	"time"

	domaindailyact "mcgame-server/internal/domain/dailyact"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type dayKeyDailyActRepo struct {
	mu   sync.Mutex
	recs map[string]*domaindailyact.DailyActRecord
}

func newDayKeyDailyActRepo() *dayKeyDailyActRepo {
	return &dayKeyDailyActRepo{recs: map[string]*domaindailyact.DailyActRecord{}}
}

func (r *dayKeyDailyActRepo) getOrInit(charID int64, day time.Time) *domaindailyact.DailyActRecord {
	k := gametime.DayKey(day)
	rec := r.recs[k]
	if rec == nil {
		rec = &domaindailyact.DailyActRecord{CharacterID: charID, Day: day, TaskCounts: map[string]int{}}
		r.recs[k] = rec
	}
	return rec
}

func (r *dayKeyDailyActRepo) Get(_ context.Context, charID int64, day time.Time) (*domaindailyact.DailyActRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := r.getOrInit(charID, day)
	cp := *rec
	cp.TaskCounts = make(map[string]int, len(rec.TaskCounts))
	for k, v := range rec.TaskCounts {
		cp.TaskCounts[k] = v
	}
	return &cp, nil
}

func (r *dayKeyDailyActRepo) TouchLogin(context.Context, int64, time.Time, time.Time) (bool, time.Time, error) {
	return false, time.Time{}, nil
}

func (r *dayKeyDailyActRepo) IncrementTask(_ context.Context, charID int64, day time.Time, taskID string, countDelta, actDelta int) (int, int, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := r.getOrInit(charID, day)
	rec.TaskCounts[taskID] += countDelta
	rec.VitalityPoints += actDelta
	return rec.TaskCounts[taskID], rec.VitalityPoints, rec.AwardClaimed, nil
}

func (r *dayKeyDailyActRepo) ClaimAward(_ context.Context, charID int64, day time.Time, tier int16) (bool, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := r.getOrInit(charID, day)
	if rec.AwardClaimed || rec.VitalityPoints < 360 {
		return false, rec.VitalityPoints, nil
	}
	rec.AwardClaimed = true
	return true, rec.VitalityPoints, nil
}

func (r *dayKeyDailyActRepo) RevertAward(context.Context, int64, time.Time, int16) (bool, error) {
	return true, nil
}

func (r *dayKeyDailyActRepo) AddOnlineSeconds(context.Context, int64, time.Time, int) (int, error) {
	return 0, nil
}

func (r *dayKeyDailyActRepo) SpendActivity(_ context.Context, charID int64, day time.Time, amount int) (bool, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := r.getOrInit(charID, day)
	spent := rec.TaskCounts["spent"]
	rem := rec.VitalityPoints - spent
	if rem < amount || amount <= 0 {
		return false, max(0, rem), nil
	}
	rec.TaskCounts["spent"] = spent + amount
	return true, rem - amount, nil
}

func (r *dayKeyDailyActRepo) RefundActivity(_ context.Context, charID int64, day time.Time, amount int) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec := r.getOrInit(charID, day)
	spent := max(0, rec.TaskCounts["spent"]-amount)
	rec.TaskCounts["spent"] = spent
	return max(0, rec.VitalityPoints-spent), nil
}

type stubAwardRepo struct{ tiers []*domaindailyact.AwardTier }

func (a stubAwardRepo) List(context.Context) ([]*domaindailyact.AwardTier, error) {
	return a.tiers, nil
}

func TestFIX77D1_SpendVitalityKeepsAwardTierAndOmitsSpent(t *testing.T) {
	ctx := context.Background()
	repo := newDayKeyDailyActRepo()
	awards := stubAwardRepo{tiers: []*domaindailyact.AwardTier{{Tier: 4, Threshold: 360, ItemID: 4837, Quantity: 1}}}
	svc := NewDailyActService(repo, awards, nil, nil, zap.NewNop())
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return now }

	if _, err := svc.AddActivityPoints(ctx, 1, 360); err != nil {
		t.Fatal(err)
	}
	ok, rem, _, err := svc.SpendVitality(ctx, 1, 360)
	if err != nil || !ok || rem != 0 {
		t.Fatalf("spend 360 failed: ok=%v rem=%d err=%v", ok, rem, err)
	}
	claimed, err := svc.ClaimAward(ctx, 1, 4)
	if err != nil || !claimed {
		t.Fatalf("tier 360 must remain claimable after spending 360: claimed=%v err=%v", claimed, err)
	}
	state, err := svc.GetState(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, hasSpent := state["spent"]; hasSpent {
		t.Fatalf("GetState must omit internal spent key: %#v", state)
	}
	if _, hasItem := state["item"]; hasItem {
		t.Fatalf("GetState must omit internal item key: %#v", state)
	}

	now = now.Add(24 * time.Hour)
	if _, err := svc.AddActivityPoints(ctx, 1, 100); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	okCount := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok2, _, _, _ := svc.SpendVitality(ctx, 1, 60); ok2 {
				mu.Lock()
				okCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if okCount != 1 {
		t.Fatalf("concurrent spend of 60 from 100 must succeed once, got %d", okCount)
	}
}
