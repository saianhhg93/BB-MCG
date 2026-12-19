// FIX_35 unit tests for character-scoped pet stat features: pet_talent (/100 + power%), pet_stone_inlay, active_pet, and contract_pet.
package statfeature

import (
	"context"
	"encoding/json"
	"math"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

func TestAggregateCharacterPetBonuses_TalentAndStoneInlay(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	load := func(table string, rows ...string) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raw = append(raw, json.RawMessage(r))
		}
		if err := mgr.GetCache().LoadTable(table, raw); err != nil {
			t.Fatalf("LoadTable(%s): %v", table, err)
		}
	}
	load("TBL_PET_TALENT",
		`{"id":6,"lv":5,"sid":10001,"prop_type":1,"prop_val":360000,"p":0}`,
		`{"id":599,"lv":5,"sid":10010,"prop_type":60,"prop_val":972,"p":300}`,
		`{"id":394,"lv":5,"sid":10011,"prop_type":31,"prop_val":270,"p":30}`,
		`{"id":494,"lv":5,"sid":10012,"prop_type":58,"prop_val":405,"p":80}`,
	)
	load("TBL_PET_STONE",
		`{"id":18,"level":6,"prop_type":4,"prop_num":2500}`,
		`{"id":48,"level":6,"prop_type":31,"prop_num":2.25}`,
	)

	repo := &testRepository{
		characterState: []*domainfeature.CharacterFeatureState{
			{
				CharacterID: 7,
				FeatureKey:  domainfeature.FeaturePetTalent,
				State: map[string]interface{}{
					"tal": map[string]interface{}{"10001": float64(6)},
					"inTal": map[string]interface{}{
						"10010": float64(599),
						"10011": float64(394),
						"10012": float64(494),
					},
				},
			},
			{
				CharacterID: 7,
				FeatureKey:  domainfeature.FeaturePetStoneInlay,
				State: map[string]interface{}{
					"9001": map[string]interface{}{
						"2": float64(18),
						"3": float64(48),
					},
				},
			},
		},
	}

	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)

	p := &domainpet.Pet{
		ID:          50,
		CharacterID: 7,
		Level:       50,
		GrowRate:    1.0,
		Property:    map[string]interface{}{"equ1": int64(9001)},
	}

	bonuses := svc.AggregateCharacterPetBonuses(context.Background(), 7, p)

	wantHP := int(math.Round(3600.0 * 1.06))
	if bonuses.Flat[1] != wantHP {
		t.Fatalf("talent HP = %d, want %d (power 410 -> +6%%)", bonuses.Flat[1], wantHP)
	}
	if bonuses.Flat[4] != 2500 {
		t.Fatalf("stone inlay Attack = %d, want 2500", bonuses.Flat[4])
	}
	wantReduce2 := 9.72 * 1.06
	if math.Abs(bonuses.Float[16]-wantReduce2) > 0.001 {
		t.Fatalf("talent finalReduceHurt2 = %v, want %v", bonuses.Float[16], wantReduce2)
	}
	wantResiCrit := 2.70*1.06 + 2.25
	if math.Abs(bonuses.Float[27]-wantResiCrit) > 0.001 {
		t.Fatalf("combined finalResiCritical = %v, want %v", bonuses.Float[27], wantResiCrit)
	}
	wantDebuffResi := 4.05 * 1.06
	if math.Abs(bonuses.Float[58]-wantDebuffResi) > 0.001 {
		t.Fatalf("talent finalDebuffResiRate = %v, want %v", bonuses.Float[58], wantDebuffResi)
	}

	p.SetEquipmentBonuses(bonuses)
	p.RecalculateStats()
	if got := p.Property["finalDebuffResiRate"].(float64); math.Abs(got-wantDebuffResi) > 0.001 {
		t.Fatalf("pet property finalDebuffResiRate = %v, want %v", got, wantDebuffResi)
	}

	charBonuses := svc.AggregateCharacterStatBonuses(context.Background(), 7)
	if charBonuses.Flat[domainchar.PropMaxHP] != 0 || charBonuses.Flat[domainchar.PropAttack] != 0 {
		t.Fatalf("pet_talent/pet_stone_inlay must not affect character, got %+v", charBonuses)
	}
}
