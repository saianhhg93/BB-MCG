// FIX_63(F) tests: Phuc Phap Thuat catch rate bonus (clamped at 95, gating preserved),
// Kich Tri Thuat pet EXP scaling (after levelling book, owner-only in party), and pet debuff resistance.
package combat

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpassive "mcgame-server/internal/domain/classpassive"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type stubExpBookProvider struct {
	mult map[int64]float64
}

func (p stubExpBookProvider) BattleExpMultipliers(_ context.Context, charID int64) (float64, float64) {
	if m, ok := p.mult[charID]; ok {
		return 1, m
	}
	return 1, 1
}

func TestFIX63F_PhucPhapCatchPointsAll10LevelsAndDifficulty(t *testing.T) {
	cfg := DefaultPetCatchRateConfig()
	ids := [10]int{2175, 2177, 2176, 2178, 2179, 2180, 2181, 2182, 2183, 2184}
	for i, id := range ids {
		spec, ok := domainpassive.Lookup(id)
		if !ok || spec.PetCatchPoints != i+1 {
			t.Fatalf("skill %d PetCatchPoints = %d (ok=%v), want %d", id, spec.PetCatchPoints, ok, i+1)
		}
		got := calculateCatchRateDetailed(150, 100, 500, 1000, cfg, 10, spec.PetCatchPoints, 0, 0)
		want := 83 - (10-(i+1))*2
		if got != want {
			t.Fatalf("skill %d catch rate = %d, want %d", id, got, want)
		}
	}
	if fullCover := calculateCatchRateDetailed(150, 100, 500, 1000, cfg, 10, 10, 0, 0); fullCover != 83 {
		t.Fatalf("lv10 covering difficulty 10 = %d, want 83", fullCover)
	}
	if noPoints := calculateCatchRateDetailed(150, 100, 500, 1000, cfg, 10, 0, 0, 0); noPoints != 63 {
		t.Fatalf("0 points on difficulty 10 = %d, want 63", noPoints)
	}
	if capped := calculateCatchRateDetailed(150, 100, 100, 1000, cfg, 10, 10, 50, 0); capped != 95 {
		t.Fatalf("catch rate cap = %d, want 95", capped)
	}
}

func TestFIX63F_KichTriPetExpAll10LevelsAndOwnerOnly(t *testing.T) {
	ctx := context.Background()
	wantPct := [10]int{5, 6, 7, 9, 11, 14, 17, 21, 25, 29}
	for i, pct := range wantPct {
		id := 2205 + i
		spec, ok := domainpassive.Lookup(id)
		if !ok || spec.PetExpPct != pct || spec.PetDebuffResist != float64((i+1)*5) {
			t.Fatalf("skill %d spec = %+v, want exp=%d res=%d", id, spec, pct, (i+1)*5)
		}

		svc := &Service{}
		svc.SetClassPassiveProvider(stubClassPassiveProvider{byChar: map[int64]domainpassive.CombatEffects{
			1: {PetExpPct: pct},
		}})
		if got := svc.buffedPetExp(ctx, 1, 1000); got != int64(1000+10*pct) {
			t.Fatalf("lv%d pet exp without book = %d, want %d", i+1, got, 1000+10*pct)
		}
		if gotOther := svc.buffedPetExp(ctx, 2, 1000); gotOther != 1000 {
			t.Fatalf("lv%d teammate pet exp must stay 1000, got %d", i+1, gotOther)
		}

		svc.SetExpBuffProvider(stubExpBookProvider{mult: map[int64]float64{1: 2.0}})
		wantWithBook := int64(2000) * int64(100+pct) / 100
		if got := svc.buffedPetExp(ctx, 1, 1000); got != wantWithBook {
			t.Fatalf("lv%d pet exp after 2x book = %d, want %d", i+1, got, wantWithBook)
		}
		if pct == 17 {
			for exp := int64(1); exp <= 200; exp++ {
				want := exp * 2 * 117 / 100
				if got := svc.buffedPetExp(ctx, 1, exp); got != want {
					t.Fatalf("lv7 (+17%%) exp=%d with 2x book got=%d want=%d", exp, got, want)
				}
			}
		}
	}
}

func TestFIX63F_KichTriPetDebuffResistOwnerOnlyAcrossModes(t *testing.T) {
	ctx := context.Background()
	makeChar := func(id int64) *domainchar.Character {
		c := &domainchar.Character{ID: id, Name: "H", ClassID: 5, Level: 50, Strength: 50, Agility: 50, Stamina: 50, Intelligence: 50, Spirit: 50}
		c.RecalculateStats()
		c.CurrentHP = c.MaxHP
		return c
	}
	chars := memrepo.NewCharacters(makeChar(1), makeChar(2))
	pets := mapPetRepo{byOwner: map[int64]*domainpet.Pet{
		1: newTestPet(101, 1),
		2: newTestPet(102, 2),
	}}
	passives := stubClassPassiveProvider{byChar: map[int64]domainpassive.CombatEffects{
		1: {PetDebuffResist: 50},
	}}

	svc := NewService(newTestBattleRepo(), nil, nil, chars, nil, pets, zap.NewNop())
	svc.SetClassPassiveProvider(passives)
	b, err := svc.StartPVEBattleWithRoster(ctx, []int64{1, 2}, 1, 0, []NPCTemplateData{{ID: 99, Name: "Slime", Level: 10, Life: 1000}}, true)
	if err != nil {
		t.Fatalf("party PvE failed: %v", err)
	}
	if p1 := b.GetParticipant("1"); p1.DebuffResistPct != 0 {
		t.Fatalf("owner character must not receive PetDebuffResist, got %v", p1.DebuffResistPct)
	}
	if pet1 := b.GetParticipant("pet_101"); pet1 == nil || pet1.DebuffResistPct != 50 {
		t.Fatalf("owner pet DebuffResistPct = %v, want 50", pet1)
	}
	if pet2 := b.GetParticipant("pet_102"); pet2 == nil || pet2.DebuffResistPct != 0 {
		t.Fatalf("teammate pet must not receive PetDebuffResist, got %v", pet2)
	}

	pvpSvc := NewService(newTestBattleRepo(), nil, nil, chars, nil, pets, zap.NewNop())
	pvpSvc.SetClassPassiveProvider(passives)
	pvp, err := pvpSvc.StartPVPBattle(ctx, 1, 2, 10, 0)
	if err != nil {
		t.Fatalf("PvP failed: %v", err)
	}
	if pet1 := pvp.GetParticipant("pet_101"); pet1 == nil || pet1.DebuffResistPct != 50 {
		t.Fatalf("PvP owner pet DebuffResistPct = %v, want 50", pet1)
	}
	if pet2 := pvp.GetParticipant("pet_102"); pet2 == nil || pet2.DebuffResistPct != 0 {
		t.Fatalf("PvP enemy pet must not receive PetDebuffResist, got %v", pet2)
	}
}
