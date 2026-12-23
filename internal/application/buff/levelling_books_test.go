// FIX_44 tests of the timed book buffs: exact hour, stacking, experience multiplier, no stat leak.
package buff

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	domainbuff "mcgame-server/internal/domain/buff"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type bookRepo struct {
	domainbuff.Repository
	rows map[int]*domainbuff.Buff
}

func (r *bookRepo) ListByCharacter(context.Context, int64) ([]*domainbuff.Buff, error) {
	var out []*domainbuff.Buff
	for _, b := range r.rows {
		out = append(out, b)
	}
	return out, nil
}

func (r *bookRepo) Upsert(_ context.Context, b *domainbuff.Buff) (*domainbuff.Buff, error) {
	r.rows[b.BuffID] = b
	return b, nil
}

func (r *bookRepo) DeleteExpired(context.Context, int64, time.Time) (int64, error) { return 0, nil }

func newBookService(t *testing.T) (*Service, *bookRepo) {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	for _, tpl := range []models.BuffTemplate{
		{ID: 762, Name: "X3 Exp", PercentFlag: 1, Prop1: 24, Prop2: 25, PropNum1: 300, PropNum2: 300},
		{ID: 314, Name: "Gặp Địch", Prop1: 28, PropNum1: 10000},
		{ID: 1365, Name: "Mãn Quái", PercentFlag: 1},
	} {
		raw, err := json.Marshal(tpl)
		if err != nil {
			t.Fatal(err)
		}
		if err := gd.GetCache().LoadTable(models.TableBuff, []json.RawMessage{raw}); err != nil {
			t.Fatal(err)
		}
	}
	repo := &bookRepo{rows: map[int]*domainbuff.Buff{}}
	return NewService(repo, gd, zap.NewNop()), repo
}

func TestExtendTimed_OneHourAndStacks(t *testing.T) {
	svc, repo := newBookService(t)
	for reads := 1; reads <= 3; reads++ {
		if _, err := svc.ExtendTimed(context.Background(), 7, 762, time.Hour, "test"); err != nil {
			t.Fatal(err)
		}
		left := time.Until(*repo.rows[762].ExpiresAt)
		if off := left - time.Duration(reads)*time.Hour; off < -2*time.Second || off > 2*time.Second {
			t.Fatalf("after %d reads %s left", reads, left)
		}
	}
}

func TestBattleExpMultipliers(t *testing.T) {
	svc, repo := newBookService(t)
	if c, p := svc.BattleExpMultipliers(context.Background(), 7); c != 1 || p != 1 {
		t.Fatalf("without book %v/%v", c, p)
	}
	if _, err := svc.ExtendTimed(context.Background(), 7, 762, time.Hour, "test"); err != nil {
		t.Fatal(err)
	}
	if c, p := svc.BattleExpMultipliers(context.Background(), 7); c != 3 || p != 3 {
		t.Fatalf("with book %v/%v, want 3/3", c, p)
	}
	past := time.Now().Add(-time.Second)
	repo.rows[762].ExpiresAt = &past
	if c, p := svc.BattleExpMultipliers(context.Background(), 7); c != 1 || p != 1 {
		t.Fatalf("expired book %v/%v", c, p)
	}
}

func TestBookBuffsNeverBecomeStats(t *testing.T) {
	svc, _ := newBookService(t)
	for _, id := range []int{762, 314, 1365} {
		if _, err := svc.ExtendTimed(context.Background(), 7, id, time.Hour, "test"); err != nil {
			t.Fatal(err)
		}
	}
	got := svc.AggregateCharacterStatBonuses(context.Background(), 7)
	if len(got.Flat) != 0 || len(got.Percent) != 0 {
		t.Fatalf("stats leaked: %+v", got)
	}
}
