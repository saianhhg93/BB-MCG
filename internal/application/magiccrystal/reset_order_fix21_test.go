// Regression tests for FIX_21.3 MagicCrystal Sunday 24:00 ICT reset and deduct-before-save rollback.
package magiccrystal

import (
	"context"
	"errors"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type failingStateRepo struct {
	*fakeRepo
	failUpsert bool
}

func (f *failingStateRepo) UpsertCharacterFeatureState(ctx context.Context, st *domainfeature.CharacterFeatureState) error {
	if f.failUpsert {
		return errors.New("feature state save error")
	}
	return f.fakeRepo.UpsertCharacterFeatureState(ctx, st)
}

func TestMagicCrystal_PersistRollbackAndSunday24ICTReset(t *testing.T) {
	ctx := context.Background()
	char := &domainchar.Character{
		ID:                11,
		MagicCrystalRec:   50,
		MagicCrystalPre:   100,
		MagicCrystalLimit: 80,
	}
	baseRepo := newFakeRepo()
	repo := &failingStateRepo{fakeRepo: baseRepo}
	chars := &fakeChar{char: char}
	svc := NewService(repo, chars, zap.NewNop())

	now := time.Date(2026, 6, 14, 23, 50, 0, 0, gametime.ICT)
	svc.SetNowFunc(func() time.Time { return now })

	if _, err := svc.Activate(ctx, 11, 0); err != nil {
		t.Fatalf("Activate failed: %v", err)
	}
	if _, err := svc.AddPower(ctx, 11, 0, 25, PointTypeSoul); err != nil {
		t.Fatalf("AddPower soul failed: %v", err)
	}

	repo.failUpsert = true
	if _, err := svc.AddPower(ctx, 11, 0, 10, PointTypePower); err == nil {
		t.Fatalf("expected save error")
	}
	if char.MagicCrystalPre != 100 {
		t.Fatalf("expected MagicCrystalPre rolled back to 100 on state error, got %d", char.MagicCrystalPre)
	}
	repo.failUpsert = false

	now = time.Date(2026, 6, 15, 0, 1, 0, 0, gametime.ICT)
	crystals, err := svc.Load(ctx, 11)
	if err != nil {
		t.Fatalf("Load after Sunday 24:00 ICT failed: %v", err)
	}
	if crystals[0].S != 0 || char.MagicCrystalLimit != 0 {
		t.Fatalf("expected S=0 and MagicCrystalLimit=0 after Sunday 24:00 ICT reset, got S=%d limit=%d",
			crystals[0].S, char.MagicCrystalLimit)
	}
	if cd := svc.ResetTimeCountdown(); cd == "" || cd == "0|0|0" {
		t.Fatalf("expected real countdown to next Monday ICT, got %q", cd)
	}
}
