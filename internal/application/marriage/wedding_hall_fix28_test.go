// Regression tests for FIX_28 marriage CoupleRank maleName/femaleName, ring upgrade cost, and two-partner ceremony.
package marriage

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainmarriage "mcgame-server/internal/domain/marriage"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

func TestMarriage_CoupleRankGenderNamesAndCeremonyConsent(t *testing.T) {
	ctx := context.Background()
	marriedAt := time.Date(2026, 12, 18, 10, 0, 0, 0, gametime.ICT)
	charRepo := &wedTestCharRepo{
		chars: map[int64]*domainchar.Character{
			10: {ID: 10, Name: "Bride", Gender: 0, MoneyBind: 600000},
			20: {ID: 20, Name: "Groom", Gender: 1, MoneyBind: 100000},
		},
	}
	repo := &rankMarriageRepo{
		wedTestMarriageRepo: wedTestMarriageRepo{
			rec: &domainmarriage.MarriageRecord{ID: 5, Partner1ID: 10, Partner2ID: 20, RingType: 1, MarriedAt: marriedAt},
		},
		ranks: []*domainmarriage.CoupleRank{
			{ID: 5, Partner1ID: 10, Partner1Name: "Bride", Partner2ID: 20, Partner2Name: "Groom", RingType: 1, MarriedAt: marriedAt},
		},
	}
	svc := NewService(charRepo, repo, nil, zap.NewNop())

	res, err := svc.GetCoupleRank(ctx, 0)
	if err != nil {
		t.Fatalf("GetCoupleRank error: %v", err)
	}
	rows := res["data"].([]map[string]interface{})
	if rows[0]["maleName"] != "Groom" || rows[0]["femaleName"] != "Bride" {
		t.Fatalf("expected maleName=Groom femaleName=Bride, got %#v", rows[0])
	}

	newTier, updatedChar, err := svc.UpgradeRingWithCost(ctx, 10)
	if err != nil || newTier != 2 || updatedChar.MoneyBind != 100000 {
		t.Fatalf("UpgradeRingWithCost got tier=%d char=%+v err=%v", newTier, updatedChar, err)
	}

	partnerID, isMale, ringTier, err := svc.StartRingCeremony(ctx, 20)
	if err != nil || partnerID != 10 || !isMale || ringTier != 2 {
		t.Fatalf("StartRingCeremony unexpected: partner=%d isMale=%v tier=%d err=%v", partnerID, isMale, ringTier, err)
	}

	both, _, _, err := svc.ConfirmChangeRing(ctx, 20)
	if err != nil || both {
		t.Fatalf("expected waiting on partner after 1st confirm, got both=%v err=%v", both, err)
	}
	both, _, ringOut, err := svc.ConfirmChangeRing(ctx, 10)
	if err != nil || !both || ringOut != 2 {
		t.Fatalf("expected ceremony completion after 2nd confirm, got both=%v ring=%d err=%v", both, ringOut, err)
	}
}
