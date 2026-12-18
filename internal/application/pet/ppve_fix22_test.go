// Unit tests for FIX_22 Pet PVE floor challenge validation, KP grant, and daily gold exchange cap.
package pet

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"go.uber.org/zap"
)

type stubPPVEPetRepo struct {
	pets []*domainpet.Pet
}

func (r *stubPPVEPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return r.pets, nil
}

type ppveCapFeatureRepo struct {
	ppveFeatureRepo
	nextFloor int
}

func (r *ppveCapFeatureRepo) PPVEChallengeNextFloor(_ context.Context, _ int64, _, _ int, today string) (*domainfeature.PPVEChallengeResult, error) {
	r.nextFloor++
	return &domainfeature.PPVEChallengeResult{
		NewFloor:     r.nextFloor,
		TodayFloor:   r.nextFloor,
		FreeTime:     2,
		LastResetDay: today,
	}, nil
}

func TestPPVE_ChallengePowerAndDailyCap(t *testing.T) {
	ctx := context.Background()
	fRepo := &ppveCapFeatureRepo{ppveFeatureRepo: *newPPVEFeatureRepo()}
	chars := &ppveCharRepo{chars: map[int64]*domainchar.Character{1: {ID: 1, Name: "Hero", Gold: 5000}}}
	svc := NewPPVEService(fRepo, chars, zap.NewNop())

	svc.SetPetRepository(&stubPPVEPetRepo{pets: []*domainpet.Pet{{ID: 9, Level: 1, AptStrength: 100}}})
	if _, err := svc.ChallengeNextFloor(ctx, 1); err == nil {
		t.Fatalf("expected error when pet power is below floor requirement")
	}

	svc.SetPetRepository(&stubPPVEPetRepo{pets: []*domainpet.Pet{{ID: 9, Level: 30, AptStrength: 1500}}})
	res, err := svc.ChallengeNextFloor(ctx, 1)
	if err != nil || res.FloorNum != 1 || res.State.KP < 6 {
		t.Fatalf("expected floor 1 clear with KP >= 6, got res=%+v err=%v", res, err)
	}

	for i := 0; i < 20; i++ {
		if _, err := svc.ExchangeKPByGold(ctx, 1); err != nil {
			t.Fatalf("ExchangeKPByGold #%d unexpected err: %v", i+1, err)
		}
	}
	if _, err := svc.ExchangeKPByGold(ctx, 1); err != ErrPPVEChallengeCapReached {
		t.Fatalf("expected ErrPPVEChallengeCapReached on 21st gold exchange, got %v", err)
	}
}
