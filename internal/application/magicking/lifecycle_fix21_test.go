// Regression tests for FIX_21.4 Magic King fixed weekly ICT schedule, enroll gating, and Tick settlement.
package magicking

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainpk "mcgame-server/internal/domain/pk"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestMagicKing_WeeklyScheduleAndTickSettlement(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "KingOne", 1, 0)
	c.ID, c.Level = 91, 120
	pets := []*domainpet.Pet{
		{ID: 201, CharacterID: 91, Level: 100, IsFollowing: true},
		{ID: 202, CharacterID: 91, Level: 100},
		{ID: 203, CharacterID: 91, Level: 100},
		{ID: 204, CharacterID: 91, Level: 100},
		{ID: 205, CharacterID: 91, Level: 100},
	}
	repo := &mkTestRepo{entries: map[int64]domainpk.MagicKingEntry{}}
	svc := NewService(repo, &mkCharStore{c: c}, &mkPetStore{pets: pets}, nil, zap.NewNop())

	wed := time.Date(2026, 10, 7, 12, 0, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return wed }
	d1 := svc.GetData(ctx, 91)
	if d1["state"] != 1 {
		t.Fatalf("expected state=1 on Wed ICT, got %v", d1["state"])
	}
	svc.SaveFormation(ctx, 91, []domainpk.MagicKingSeat{
		{Pos: 11, PID: 202}, {Pos: 12, PID: 203}, {Pos: 16, PID: 204}, {Pos: 17, PID: 205},
	}, false)
	if res := svc.Enroll(ctx, 91); res["flag"] != true {
		t.Fatalf("expected enroll success during state=1, got %#v", res)
	}

	sat := time.Date(2026, 10, 10, 20, 0, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return sat }
	d3 := svc.GetData(ctx, 91)
	if d3["state"] != 4 {
		t.Fatalf("expected state=4 at Sat 20:00 ICT, got %v", d3["state"])
	}
	if res := svc.Enroll(ctx, 91); res["flag"] != false {
		t.Fatalf("expected late enroll rejected after Fri 20:00 ICT")
	}

	sunAfterFinal := time.Date(2026, 10, 11, 20, 35, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return sunAfterFinal }
	svc.Tick(ctx, sunAfterFinal)

	entry, err := repo.GetMagicKingEntry(ctx, svc.SeasonKey(), 91)
	if err != nil || entry == nil || entry.AwardTier != 1 || !entry.Locked {
		t.Fatalf("expected champion tier=1 & locked after final Tick, got %+v err=%v", entry, err)
	}
	if !svc.ClaimAward(ctx, 91, 1) {
		t.Fatalf("expected ClaimAward tier 1 to succeed after settlement")
	}
}
