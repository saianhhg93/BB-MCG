// Unit tests for FIX_22 DailyAct session-only online time and EventBus task progression.
package activity

import (
	"context"
	"testing"
	"time"

	domaindailyact "mcgame-server/internal/domain/dailyact"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type stubDailyActRepo struct {
	rec *domaindailyact.DailyActRecord
}

func (r *stubDailyActRepo) Get(_ context.Context, charID int64, day time.Time) (*domaindailyact.DailyActRecord, error) {
	if r.rec == nil {
		return &domaindailyact.DailyActRecord{CharacterID: charID, Day: day, TaskCounts: map[string]int{}}, nil
	}
	cp := *r.rec
	cp.TaskCounts = make(map[string]int, len(r.rec.TaskCounts))
	for k, v := range r.rec.TaskCounts {
		cp.TaskCounts[k] = v
	}
	return &cp, nil
}

func (r *stubDailyActRepo) TouchLogin(_ context.Context, charID int64, day, now time.Time) (bool, time.Time, error) {
	first := r.rec == nil
	if r.rec == nil {
		r.rec = &domaindailyact.DailyActRecord{
			CharacterID:  charID,
			Day:          day,
			TaskCounts:   map[string]int{},
			FirstLoginAt: &now,
		}
	}
	return first, *r.rec.FirstLoginAt, nil
}

func (r *stubDailyActRepo) IncrementTask(_ context.Context, _ int64, _ time.Time, taskID string, countDelta, actDelta int) (int, int, bool, error) {
	r.rec.TaskCounts[taskID] += countDelta
	r.rec.VitalityPoints += actDelta
	return r.rec.TaskCounts[taskID], r.rec.VitalityPoints, r.rec.AwardClaimed, nil
}

func (r *stubDailyActRepo) ClaimAward(context.Context, int64, time.Time, int16) (bool, int, error) {
	return false, 0, nil
}

func (r *stubDailyActRepo) RevertAward(context.Context, int64, time.Time, int16) (bool, error) {
	return true, nil
}

func (r *stubDailyActRepo) AddOnlineSeconds(_ context.Context, _ int64, _ time.Time, delta int) (int, error) {
	r.rec.OnlineSecondsOffline += delta
	return r.rec.OnlineSecondsOffline, nil
}

func (r *stubDailyActRepo) SpendActivity(_ context.Context, _ int64, _ time.Time, amount int) (bool, int, error) {
	if r.rec == nil || amount <= 0 {
		return false, 0, nil
	}
	spent := r.rec.TaskCounts["spent"]
	rem := r.rec.VitalityPoints - spent
	if rem < amount {
		return false, rem, nil
	}
	r.rec.TaskCounts["spent"] = spent + amount
	return true, rem - amount, nil
}

func (r *stubDailyActRepo) RefundActivity(_ context.Context, _ int64, _ time.Time, amount int) (int, error) {
	if r.rec == nil || amount <= 0 {
		return 0, nil
	}
	spent := r.rec.TaskCounts["spent"] - amount
	if spent < 0 {
		spent = 0
	}
	r.rec.TaskCounts["spent"] = spent
	return r.rec.VitalityPoints - spent, nil
}

func TestDailyAct_OnlineSecondsExcludesOfflineHoursAndTracksEvents(t *testing.T) {
	ctx := context.Background()
	repo := &stubDailyActRepo{}
	svc := NewDailyActService(repo, nil, nil, nil, zap.NewNop())

	now := time.Date(2026, 12, 18, 8, 0, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return now }

	if err := svc.OnLogin(ctx, 101); err != nil {
		t.Fatalf("OnLogin failed: %v", err)
	}
	if repo.rec.TaskCounts["29"] != 1 {
		t.Fatalf("expected task 29=1 on first login, got %d", repo.rec.TaskCounts["29"])
	}

	now = now.Add(600 * time.Second)
	_ = svc.OnDisconnect(ctx, 101)
	if repo.rec.OnlineSecondsOffline != 600 {
		t.Fatalf("expected persisted online seconds 600, got %d", repo.rec.OnlineSecondsOffline)
	}

	now = now.Add(8 * time.Hour)
	secs, err := svc.GetTodayOnlineSeconds(ctx, 101)
	if err != nil {
		t.Fatalf("GetTodayOnlineSeconds failed: %v", err)
	}
	if secs != 600 {
		t.Fatalf("expected offline 8h excluded (secs=600), got %d", secs)
	}

	_ = svc.OnMonsterKilled(ctx, 101, 1, 1)
	_ = svc.RecordTask(ctx, 101, "3", 1)
	_ = svc.RecordTask(ctx, 101, "4", 1)
	if repo.rec.TaskCounts["30"] != 0 || repo.rec.TaskCounts["31"] != 0 || repo.rec.TaskCounts["3"] != 1 || repo.rec.TaskCounts["4"] != 1 {
		t.Fatalf("expected monster(30/31)=0 (FIX_77 D3) & tasks 3/4=1, got %+v", repo.rec.TaskCounts)
	}
}
