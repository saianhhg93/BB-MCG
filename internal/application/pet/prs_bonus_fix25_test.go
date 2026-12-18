// Unit tests confirming pet.Service.EnrichPet merges PRS tree and divine-form bonuses into combat pet stats.
package pet

import (
	"context"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

type stubPetPRSBonusProvider struct {
	bonuses domainpet.EquipmentStatBonuses
}

func (s *stubPetPRSBonusProvider) AggregatePetPRSBonuses(_ context.Context, _ int64) domainpet.EquipmentStatBonuses {
	return s.bonuses
}

func TestEnrichPet_AppliesPRSBonusesToCombatStats(t *testing.T) {
	p := &domainpet.Pet{
		ID:              10,
		CharacterID:     99,
		TemplateID:      1,
		Name:            "HolyPet",
		Level:           50,
		AptStrength:     1000,
		AptAgility:      1000,
		AptStamina:      1000,
		AptIntelligence: 1000,
		AptEnergy:       1000,
		GrowRate:        1.0,
		Life:            10000,
		Property:        map[string]interface{}{},
	}
	repo := &contractTestPetRepo{
		nextID: 11,
		pets:   map[int64]*domainpet.Pet{10: p},
	}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(gamedata.NewManager(nil, zap.NewNop()))

	svc.EnrichPet(context.Background(), p)
	baseHP := p.MaxHP
	baseAtk := p.Property["finalAttack"].(int)

	prsBonuses := domainpet.NewEquipmentStatBonuses()
	prsBonuses.AddFlat(1, 500)
	prsBonuses.AddFlat(4, 120)
	prsBonuses.AddFlat(15, 80)
	prsBonuses.AddFloat(27, 4.0)
	prsBonuses.AddFloat(30, 80.0)
	svc.SetPRSBonusProvider(&stubPetPRSBonusProvider{bonuses: prsBonuses})

	svc.EnrichPet(context.Background(), p)
	if p.MaxHP != baseHP+500 {
		t.Fatalf("MaxHP with PRS = %d, want %d", p.MaxHP, baseHP+500)
	}
	if p.Property["finalAttack"].(int) != baseAtk+120 {
		t.Fatalf("finalAttack with PRS = %v, want %d", p.Property["finalAttack"], baseAtk+120)
	}
	if p.Property["finalReduceHurt1"].(int) != 80 {
		t.Fatalf("finalReduceHurt1 = %v, want 80", p.Property["finalReduceHurt1"])
	}
	if got := p.Property["finalResiCritical"].(float64); got != 4.0 {
		t.Fatalf("finalResiCritical = %v, want 4.0", got)
	}
	if got := p.Property["finalEnhPhyHurt"].(float64); got != 80.0 {
		t.Fatalf("finalEnhPhyHurt = %v, want 80.0", got)
	}
}
