// AdvanceOne counts up to the number the achievement asks for, completes once, and treats a missing number as one.
package achievement

import (
	"context"
	"testing"
	"time"

	domainachievement "mcgame-server/internal/domain/achievement"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type oneRepo struct {
	domainachievement.Repository
	rows map[int64]*domainachievement.Progress
	done int
}

func (r *oneRepo) GetProgressByCharacter(context.Context, int64) ([]*domainachievement.Progress, error) {
	var out []*domainachievement.Progress
	for _, row := range r.rows {
		out = append(out, row)
	}
	return out, nil
}

func (r *oneRepo) UpsertProgress(_ context.Context, p *domainachievement.Progress) (*domainachievement.Progress, error) {
	r.rows[p.AchievementID] = p
	return p, nil
}

func (r *oneRepo) MarkCompleted(context.Context, int64, int64, time.Time) (*domainachievement.Progress, error) {
	r.done++
	return nil, nil
}

func TestAdvanceOne(t *testing.T) {
	repo := &oneRepo{rows: map[int64]*domainachievement.Progress{}}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(memrepo.GameData(t, map[string][]string{
		"TBL_ACHIEVEMENT_REQUIRE": {`{"id":1,"aid":6056,"type":7,"num":3}`, `{"id":2,"aid":6054,"type":12,"num":0}`},
	}))
	for i := 0; i < 5; i++ {
		if err := svc.AdvanceOne(context.Background(), 1, 6056, 1); err != nil {
			t.Fatal(err)
		}
		if i == 1 && (repo.done != 0 || repo.rows[6056].Progress != 2) {
			t.Fatalf("after two: %+v", repo.rows[6056])
		}
	}
	if repo.done != 1 || !repo.rows[6056].IsCompleted || repo.rows[6056].Progress != 3 {
		t.Fatalf("after five: %+v done=%d", repo.rows[6056], repo.done)
	}
	if err := svc.AdvanceOne(context.Background(), 1, 6054, 1); err != nil || repo.done != 2 {
		t.Fatalf("single: %v done=%d", err, repo.done)
	}
}
