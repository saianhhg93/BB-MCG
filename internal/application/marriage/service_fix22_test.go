// Unit tests for FIX_22 marriage intimacy, divorce, ring upgrade, and GetCoupleRank wire format.
package marriage

import (
	"context"
	"testing"
	"time"

	domainmarriage "mcgame-server/internal/domain/marriage"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type rankMarriageRepo struct {
	wedTestMarriageRepo
	ranks []*domainmarriage.CoupleRank
}

func (r *rankMarriageRepo) ListRanks(context.Context, int, int) ([]*domainmarriage.CoupleRank, error) {
	return r.ranks, nil
}

func TestMarriage_CoupleRankFormatIntimacyRingAndDivorce(t *testing.T) {
	ctx := context.Background()
	marriedAt := time.Date(2026, 12, 18, 12, 0, 0, 0, gametime.ICT)
	repo := &rankMarriageRepo{
		wedTestMarriageRepo: wedTestMarriageRepo{
			rec: &domainmarriage.MarriageRecord{ID: 1, Partner1ID: 10, Partner2ID: 20, RingType: 1, Intimacy: 50, MarriedAt: marriedAt},
		},
		ranks: []*domainmarriage.CoupleRank{
			{ID: 1, Partner1ID: 10, Partner1Name: "Alice", Partner2ID: 20, Partner2Name: "Bob", RingType: 2, Intimacy: 200, MarriedAt: marriedAt},
		},
	}
	svc := NewService(nil, repo, nil, zap.NewNop())

	rankRes, err := svc.GetCoupleRank(ctx, 0)
	if err != nil {
		t.Fatalf("GetCoupleRank failed: %v", err)
	}
	rows, _ := rankRes["data"].([]map[string]interface{})
	if len(rows) != 1 || rows[0]["type"] != 2 || rows[0]["time"] != "2026-12-18" || rankRes["num"] != 1 {
		t.Fatalf("unexpected GetCoupleRank payload: %#v", rankRes)
	}

	total, err := svc.AddIntimacy(ctx, 10, 30)
	if err != nil || total != 80 {
		t.Fatalf("expected AddIntimacy=80, got %d err=%v", total, err)
	}
	if ok, err := svc.UpgradeRing(ctx, 10, 3); err != nil || !ok || repo.rec.RingType != 3 {
		t.Fatalf("expected UpgradeRing(3)=true, got ok=%v err=%v", ok, err)
	}
	if ok, err := svc.Divorce(ctx, 10); err != nil || !ok || repo.rec != nil {
		t.Fatalf("expected Divorce=true & cleared record, got ok=%v err=%v", ok, err)
	}
}
